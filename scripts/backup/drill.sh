#!/usr/bin/env bash
# Restore drill: prove that the newest backup restores into a throwaway stack and the app starts on it.
#
#   scripts/backup/drill.sh [--from-offsite] [ARCHIVE]
#
#   --from-offsite  download the newest financeapp-backup-*.tar.gz.age from the rclone remote
#                   (BACKUP_RCLONE_REMOTE / BACKUP_RCLONE_FOLDER, as in offsite.sh) and use it, which
#                   also proves the Drive copy is readable. The systemd unit uses this.
#   ARCHIVE         a specific archive. Without it and without --from-offsite, the newest archive
#                   in BACKUP_DIR is used.
#
# Steps: start an isolated compose project "financeapp-drill" (always -p, own port DRILL_PORT, default
# 18080, temp env file derived from deploy/.env), restore into it with restore.sh, start the app, wait
# for /healthz.json and check that the user table is not empty. The drill project is always torn down
# with `down -v` (only that project; the real volumes are never named) and temp files are removed.
# Result line goes to BACKUP_DIR/drill.log; BACKUP_DIR/.last-drill-ok is touched on success (the monitor
# reads it). Exits non-zero on any failure and alerts through scripts/monitor/notify.sh.
# See docs/runbooks/backup.md.

# shellcheck source=lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# Fixed on purpose: not configurable, so no setting can point `down -v` at another project.
DRILL_PROJECT="financeapp-drill"
DRILL_PORT="${DRILL_PORT:-18080}"
DRILL_HEALTH_TIMEOUT="${DRILL_HEALTH_TIMEOUT:-180}"
DRILL_WAIT_INTERVAL="${DRILL_WAIT_INTERVAL:-3}"
# Test hook: the script that does the restore.
DRILL_RESTORE_SCRIPT="${DRILL_RESTORE_SCRIPT:-$BACKUP_SCRIPT_DIR/restore.sh}"
BACKUP_RCLONE_REMOTE="${BACKUP_RCLONE_REMOTE:-gdrive:}"
BACKUP_RCLONE_FOLDER="${BACKUP_RCLONE_FOLDER:-financeapp-backups}"

from_offsite=0
archive=""
while [ $# -gt 0 ]; do
  case "$1" in
    --from-offsite) from_offsite=1 ;;
    -h|--help) sed -n '2,19p' "$0" | sed 's/^# \{0,1\}//'; exit 2 ;;
    -*) die "unknown option: $1" ;;
    *) [ -z "$archive" ] || die "only one archive can be tested"; archive="$1" ;;
  esac
  shift
done
[ "$from_offsite" = 0 ] || [ -z "$archive" ] || die "use either --from-offsite or an ARCHIVE, not both"
case "$DRILL_PORT" in ''|*[!0-9]*) die "DRILL_PORT must be a number" ;; esac

BACKUP_MODE=compose
check_mode
require_cmd curl mktemp
check_backup_dir_outside_repo

# The real project name, as compose would compute it for the real stack. The drill must differ.
real_project="$(sed -n 's/^COMPOSE_PROJECT_NAME=//p' "$BACKUP_ENV_FILE" | tail -n 1)"
real_project="${real_project:-financeapp}"
[ "$real_project" != "$DRILL_PROJECT" ] \
  || die "refusing to run: the real compose project is named '$DRILL_PROJECT'; rename it or the drill would destroy real data"

drill_log="$BACKUP_DIR/drill.log"
work="$(mktemp -d "${TMPDIR:-/tmp}/financeapp-drill.XXXXXX")"
drill_env="$work/drill.env"
started=0
archive_name="-"
detail=""

dcompose() { docker compose -p "$DRILL_PROJECT" -f "$BACKUP_COMPOSE_FILE" --env-file "$drill_env" "$@"; }

finish() {
  local rc=$?
  trap - EXIT
  if [ "$started" = 1 ]; then
    log "drill: tearing down project $DRILL_PROJECT"
    dcompose down -v >&2 || log "WARNING: teardown of $DRILL_PROJECT failed; run: docker compose -p $DRILL_PROJECT down -v"
  fi
  rm -rf "$work"
  local status=OK
  if [ "$rc" -ne 0 ]; then status=FAIL; fi
  mkdir -p "$BACKUP_DIR" 2>/dev/null || true
  printf '%s archive=%s %s %s\n' "$(date -u '+%Y-%m-%dT%H:%M:%SZ')" "$archive_name" "$status" "$detail" >> "$drill_log" || true
  if [ "$rc" -eq 0 ]; then
    touch "$BACKUP_DIR/.last-drill-ok"
  else
    notify_failure "financeapp: restore drill failed" "Drill of $archive_name failed ${detail:+($detail)}; see $drill_log"
  fi
  exit "$rc"
}
trap finish EXIT

fail() { detail="$*"; die "drill: $*"; }

# 1. Pick the archive.
prefix_re="${BACKUP_PREFIX//./\\.}-[0-9]{8}T[0-9]{6}Z\\.tar\\.gz"
if [ "$from_offsite" = 1 ]; then
  require_cmd rclone
  case "$BACKUP_RCLONE_REMOTE" in
    *:|*/) dest="$BACKUP_RCLONE_REMOTE$BACKUP_RCLONE_FOLDER" ;;
    *) dest="$BACKUP_RCLONE_REMOTE/$BACKUP_RCLONE_FOLDER" ;;
  esac
  listing="$(rclone lsf --files-only "$dest")" || fail "could not list $dest"
  latest="$(printf '%s\n' "$listing" | grep -E "^${prefix_re}\\.age\$" | sort -r | head -n 1 || true)"
  [ -n "$latest" ] || fail "no encrypted backup found on $dest"
  archive_name="$latest"
  mkdir -p "$work/download"
  log "drill: downloading $dest/$latest"
  rclone copyto "$dest/$latest" "$work/download/$latest" || fail "download of $latest failed"
  archive="$work/download/$latest"
elif [ -z "$archive" ]; then
  latest="$(find "$BACKUP_DIR" -maxdepth 1 -type f -name "$BACKUP_PREFIX-*.tar.gz*" -printf '%f\n' \
    | grep -E "^${prefix_re}(\\.age)?\$" | sort -r | head -n 1 || true)"
  [ -n "$latest" ] || fail "no archive in $BACKUP_DIR"
  archive="$BACKUP_DIR/$latest"
  archive_name="$latest"
else
  [ -f "$archive" ] || fail "archive not found: $archive"
  archive_name="$(basename "$archive")"
fi
[ -f "$archive" ] || fail "archive not found: $archive"
log "drill: testing $archive_name"
case "$archive_name" in
  *.age)
    [ -n "${BACKUP_AGE_IDENTITY:-}" ] \
      || fail "encrypted archive: set BACKUP_AGE_IDENTITY (absolute path to the age key file) in backup.env"
    [ -r "$BACKUP_AGE_IDENTITY" ] || fail "BACKUP_AGE_IDENTITY is not a readable file: $BACKUP_AGE_IDENTITY"
    ;;
esac

# 2. Temp env file for the drill stack: own port and project name, everything else from the real one.
cp "$BACKUP_ENV_FILE" "$drill_env"
sed -i -e '/^FINANCEAPP_PORT=/d' -e '/^COMPOSE_PROJECT_NAME=/d' "$drill_env"
printf 'FINANCEAPP_PORT=%s\nCOMPOSE_PROJECT_NAME=%s\n' "$DRILL_PORT" "$DRILL_PROJECT" >> "$drill_env"
chmod 600 "$drill_env"

# 3. Start the database of the drill stack, restore into it.
started=1
log "drill: starting database of project $DRILL_PROJECT"
dcompose up -d --wait "$BACKUP_DB_SERVICE" >&2 || fail "could not start the drill database"

log "drill: restoring into project $DRILL_PROJECT"
mkdir -p "$work/backups"
env -u BACKUP_AGE_RECIPIENT -u BACKUP_AGE_RECIPIENTS_FILE \
  BACKUP_ENV_FILE="$drill_env" BACKUP_DIR="$work/backups" \
  BACKUP_COMPOSE_PROJECT="$DRILL_PROJECT" COMPOSE_PROJECT_NAME="$DRILL_PROJECT" \
  "$DRILL_RESTORE_SCRIPT" "$archive" >&2 || fail "restore failed"

# 4. Start the app and wait for health.
log "drill: starting the app on port $DRILL_PORT"
dcompose up -d >&2 || fail "could not start the drill app"
url="http://127.0.0.1:$DRILL_PORT/healthz.json"
deadline=$((SECONDS + DRILL_HEALTH_TIMEOUT))
until curl -fsS --max-time 5 "$url" >/dev/null 2>&1; do
  [ "$SECONDS" -lt "$deadline" ] || fail "healthz did not answer at $url within ${DRILL_HEALTH_TIMEOUT}s"
  sleep "$DRILL_WAIT_INTERVAL"
done
log "drill: healthz OK"

# 5. Data sanity: counts of a few core tables.
count_rows() { # <table>
  local n
  # shellcheck disable=SC2016  # expanded inside the container
  n="$(dcompose exec -T "$BACKUP_DB_SERVICE" sh -c 'psql -X -At -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT count(*) FROM \"$1\""' sh "$1" 2>/dev/null | tr -d '[:space:]')" \
    || return 1
  case "$n" in ''|*[!0-9]*) return 1 ;; esac
  printf '%s\n' "$n"
}
users="$(count_rows user)" || fail "could not count rows of table user"
accounts="$(count_rows account)" || fail "could not count rows of table account"
transactions="$(count_rows transaction)" || fail "could not count rows of table transaction"
detail="users=$users accounts=$accounts transactions=$transactions"
[ "$users" -gt 0 ] || fail "user table is empty ($detail)"
log "drill: OK ($detail)"
