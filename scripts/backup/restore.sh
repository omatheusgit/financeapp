#!/usr/bin/env bash
# Restore a backup archive made by backup.sh.
#
#   scripts/backup/restore.sh [--force] [--with-config] <archive.tar.gz | archive.tar.gz.age>
#
#   --force        restore even if the app server is running. In compose mode the app service is
#                  stopped before the restore and started again after it.
#   --with-config  also restore the config (local: conf/ezbookkeeping.ini; compose: deploy/.env).
#                  By default the current config is kept.
#
# Before anything is overwritten, the current data is saved to BACKUP_DIR/pre-restore/.
# Encrypted archives need BACKUP_AGE_IDENTITY (path to the age key file). See docs/runbooks/backup.md.

# shellcheck source=lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

usage() { sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//'; exit 2; }

force=0
with_config=0
archive=""
while [ $# -gt 0 ]; do
  case "$1" in
    --force) force=1 ;;
    --with-config) with_config=1 ;;
    -h|--help) usage ;;
    -*) die "unknown option: $1" ;;
    *) [ -z "$archive" ] || die "only one archive can be restored"; archive="$1" ;;
  esac
  shift
done
[ -n "$archive" ] || usage
[ -f "$archive" ] || die "archive not found: $archive"

check_mode
require_cmd tar gzip sha256sum

work="$(mktemp -d "${TMPDIR:-/tmp}/financeapp-restore.XXXXXX")"
trap 'rm -rf "$work"' EXIT

# 1. Decrypt and verify the archive before touching anything.
plain="$archive"
case "$archive" in
  *.age)
    require_cmd age
    [ -n "$BACKUP_AGE_IDENTITY" ] || die "encrypted archive: set BACKUP_AGE_IDENTITY to the age key file"
    log "decrypting $archive"
    age -d -i "$BACKUP_AGE_IDENTITY" -o "$work/archive.tar.gz" "$archive" || die "age decryption failed"
    plain="$work/archive.tar.gz"
    ;;
esac

log "verifying $archive"
mkdir -p "$work/x"
tar -C "$work/x" -xzf "$plain" || die "archive is corrupt or not a tar.gz"
mapfile -t tops < <(find "$work/x" -mindepth 1 -maxdepth 1)
[ "${#tops[@]}" -eq 1 ] && [ -d "${tops[0]}" ] || die "unexpected archive layout"
src="${tops[0]}"
[ -f "$src/MANIFEST" ] && [ -f "$src/SHA256SUMS" ] || die "MANIFEST or SHA256SUMS missing: not a financeapp backup"
(cd "$src" && sha256sum --quiet -c SHA256SUMS) || die "checksum mismatch: archive is damaged"

manifest() { sed -n "s/^$1=//p" "$src/MANIFEST"; }
[ "$(manifest format)" = "$ARCHIVE_FORMAT_VERSION" ] || die "unsupported archive format: $(manifest format)"
[ "$(manifest mode)" = "$BACKUP_MODE" ] || die "archive was made in '$(manifest mode)' mode, current BACKUP_MODE is '$BACKUP_MODE'"
db_kind="$(manifest db)"
if [ "$db_kind" = sqlite ]; then
  result="$(sqlite_integrity_check "$src/db/ezbookkeeping.db")" || die "integrity_check failed on the archived database: $result"
  log "archived database integrity_check: $result"
fi
log "archive OK (created $(manifest created), db=$db_kind)"

# 2. Refuse while the server runs, unless --force.
stopped_app=0
if server_running; then
  [ "$force" = 1 ] || die "the app server is running; stop it first or pass --force"
  if [ "$BACKUP_MODE" = compose ]; then
    log "stopping service $BACKUP_APP_SERVICE"
    compose stop "$BACKUP_APP_SERVICE"
    stopped_app=1
  else
    log "WARNING: the server is running (--force); restart it after the restore"
  fi
fi

# 3. Keep a copy of the current data.
log "saving current data to $BACKUP_DIR/pre-restore"
pre="$(BACKUP_DIR="$BACKUP_DIR/pre-restore" BACKUP_PREFIX=financeapp-prerestore BACKUP_KEEP=0 \
  BACKUP_ALLOW_MISSING_DB=1 "$BACKUP_SCRIPT_DIR/backup.sh")" || die "could not save the current data; nothing was restored"
log "current data saved: $pre"

fail() { die "$* -- restore incomplete; the previous data is in $pre"; }

stamp="$(date -u '+%Y%m%dT%H%M%SZ')"

restore_local() {
  local db storage config
  db="$(abs_path "$BACKUP_SQLITE_PATH")"
  storage="$(abs_path "$BACKUP_STORAGE_DIR")"
  config="$(abs_path "$BACKUP_CONFIG_FILE")"

  if [ "$db_kind" = sqlite ]; then
    log "restoring database to $db"
    mkdir -p "$(dirname "$db")"
    cp "$src/db/ezbookkeeping.db" "$db.restoring" || fail "copy failed"
    rm -f "$db-wal" "$db-shm" "$db-journal"
    mv "$db.restoring" "$db" || fail "could not replace $db"
    result="$(sqlite_integrity_check "$db")" || fail "integrity_check failed after restore: $result"
  else
    log "archive has no database; keeping the current one"
  fi

  if [ -d "$src/files/storage" ]; then
    log "restoring storage to $storage"
    if [ -e "$storage" ]; then mv "$storage" "$storage.pre-restore-$stamp" || fail "could not move $storage aside"; fi
    mkdir -p "$storage"
    tar -C "$src/files/storage" -cf - . | tar -C "$storage" -xf - || fail "storage copy failed"
    rm -rf "$storage.pre-restore-$stamp"
  fi

  if [ "$with_config" = 1 ] && [ -f "$src/config/ezbookkeeping.ini" ]; then
    log "restoring config to $config"
    mkdir -p "$(dirname "$config")"
    cp "$src/config/ezbookkeeping.ini" "$config" || fail "config copy failed"
  fi
}

restore_compose() {
  local dirs=() d
  if [ "$db_kind" = postgres ]; then
    [ -n "$(compose ps --status running -q "$BACKUP_DB_SERVICE" 2>/dev/null)" ] \
      || fail "service $BACKUP_DB_SERVICE is not running; start it with: docker compose ... up -d $BACKUP_DB_SERVICE"
    log "restoring PostgreSQL database (public schema is recreated, so tables created after the backup are removed)"
    # One psql transaction: drop and recreate the public schema, then replay the dump as SQL.
    # Any error rolls everything back, so a failed restore leaves the current database as it was.
    # shellcheck disable=SC2016  # expanded inside the container
    compose exec -T "$BACKUP_DB_SERVICE" sh -c \
      'set -eo pipefail; { printf "%s\n" "DROP SCHEMA public CASCADE;" "CREATE SCHEMA public;"; pg_restore --no-owner -f -; } | psql -X -q -v ON_ERROR_STOP=1 --single-transaction -U "$POSTGRES_USER" -d "$POSTGRES_DB"' \
      < "$src/db/postgres.dump" || fail "pg_restore failed"
  else
    log "archive has no database; keeping the current one"
  fi

  for d in data storage; do if [ -d "$src/files/$d" ]; then dirs+=("$d"); fi; done
  if [ "${#dirs[@]}" -gt 0 ]; then
    log "restoring ${dirs[*]} into the $BACKUP_APP_SERVICE volumes"
    # shellcheck disable=SC2016  # expanded inside the container
    tar -C "$src/files" -cf - "${dirs[@]}" | compose run --rm --no-deps -T --entrypoint sh "$BACKUP_APP_SERVICE" -c '
      set -e
      cd "$1"; shift
      for d in "$@"; do mkdir -p "$d"; rm -rf "$d"/* "$d"/.[!.]* 2>/dev/null || true; done
      tar -xf -' sh "$BACKUP_CONTAINER_ROOT" "${dirs[@]}" || fail "could not write app volumes"
  fi

  if [ "$with_config" = 1 ] && [ -f "$src/config/deploy.env" ]; then
    log "restoring $BACKUP_ENV_FILE (old copy: $BACKUP_ENV_FILE.pre-restore-$stamp)"
    cp "$BACKUP_ENV_FILE" "$BACKUP_ENV_FILE.pre-restore-$stamp"
    cp "$src/config/deploy.env" "$BACKUP_ENV_FILE" || fail "config copy failed"
  fi

  if [ "$stopped_app" = 1 ]; then
    log "starting service $BACKUP_APP_SERVICE"
    compose up -d "$BACKUP_APP_SERVICE"
  fi
}

# 4. Restore.
if [ "$BACKUP_MODE" = local ]; then restore_local; else restore_compose; fi
log "restore finished from $archive"
