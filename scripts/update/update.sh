#!/usr/bin/env bash
# Update the app container to the newest published image, with a backup first and an automatic
# rollback when the new version does not become healthy.
#
#   scripts/update/update.sh            # update if a newer image exists
#   scripts/update/update.sh --check    # only say whether an update exists (exit 0 = up to date, 10 = update available)
#
# Steps:
#   1. pull UPDATE_IMAGE:UPDATE_TAG and resolve it to an immutable digest (repo@sha256:...);
#   2. stop here if deploy/.env already points at that digest;
#   3. verify the GitHub build attestation of that digest (gh attestation verify), unless UPDATE_VERIFY=none;
#   4. take a backup with scripts/backup/backup.sh (abort the update if it fails);
#   5. point FINANCEAPP_IMAGE in deploy/.env at the new digest and recreate only the app container,
#      waiting for its healthcheck; the app applies its additive migrations on start (ADR-0003);
#   6. if it is not healthy in time, put the previous image back and recreate the app again.
#      Migrations are additive, so the previous version keeps working on the newer schema.
#      If even the previous version fails, stop and print the restore command for the backup of step 4.
#
# Exit codes: 0 updated or already up to date; 1 error before anything changed; 2 rolled back to the
# previous version (healthy); 3 rollback failed too (restore by hand); 10 --check found an update.
# Settings are environment variables; see docs/runbooks/update.md.

set -euo pipefail
umask 077

UPDATE_SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Same settings for a manual run as for the systemd unit: load the backup settings (so the pre-update
# backup is encrypted) and the optional update settings. Variables already set in the environment win.
UPDATE_CONFIG_DIR="${UPDATE_CONFIG_DIR:-$HOME/.config/financeapp}"
# update.env is read first so it overrides backup.env, as the systemd unit does (the first value set wins here).
for _cfg in "$UPDATE_CONFIG_DIR/update.env" "$UPDATE_CONFIG_DIR/backup.env"; do
  [ -r "$_cfg" ] || continue
  while IFS= read -r _line || [ -n "$_line" ]; do
    case "$_line" in ''|'#'*) continue ;; esac
    _key="${_line%%=*}"
    case "$_key" in *[!A-Za-z0-9_]*|'') continue ;; esac
    if [ -z "${!_key+x}" ]; then
      _val="${_line#*=}"; _val="${_val%\"}"; _val="${_val#\"}"; _val="${_val%\'}"; _val="${_val#\'}"
      export "$_key=$_val"
    fi
  done < "$_cfg"
done
unset _cfg _line _key _val
UPDATE_REPO_DIR="$(cd "$UPDATE_SCRIPT_DIR/../.." && pwd)"

UPDATE_IMAGE="${UPDATE_IMAGE:-ghcr.io/omatheusgit/financeapp}"
UPDATE_TAG="${UPDATE_TAG:-main}"
# attestation: require a GitHub build provenance attestation from UPDATE_ATTESTATION_REPO. none: skip.
UPDATE_VERIFY="${UPDATE_VERIFY:-attestation}"
UPDATE_ATTESTATION_REPO="${UPDATE_ATTESTATION_REPO:-omatheusgit/financeapp}"
UPDATE_HEALTH_TIMEOUT="${UPDATE_HEALTH_TIMEOUT:-180}"
UPDATE_STATE_DIR="${UPDATE_STATE_DIR:-${XDG_STATE_HOME:-$HOME/.local/state}/financeapp}"
UPDATE_COMPOSE_FILE="${UPDATE_COMPOSE_FILE:-$UPDATE_REPO_DIR/deploy/compose.yaml}"
UPDATE_ENV_FILE="${UPDATE_ENV_FILE:-$UPDATE_REPO_DIR/deploy/.env}"
UPDATE_APP_SERVICE="${UPDATE_APP_SERVICE:-app}"
UPDATE_BACKUP_CMD="${UPDATE_BACKUP_CMD:-$UPDATE_REPO_DIR/scripts/backup/backup.sh}"
# Pre-update backups get their own prefix, so they rotate separately from the daily ones
# (backup.sh keeps the newest BACKUP_KEEP of each prefix).
export BACKUP_PREFIX="${UPDATE_BACKUP_PREFIX:-financeapp-preupdate}"
export BACKUP_COMPOSE_FILE="$UPDATE_COMPOSE_FILE" BACKUP_ENV_FILE="$UPDATE_ENV_FILE"

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >&2; }
die() { log "ERROR: $*"; exit 1; }

check_only=0
case "${1:-}" in
  "") ;;
  --check) check_only=1 ;;
  -h|--help) sed -n '2,24p' "$0"; exit 0 ;;
  *) die "unknown argument: $1 (use --check or no argument)" ;;
esac

case "$UPDATE_HEALTH_TIMEOUT" in ''|*[!0-9]*) die "UPDATE_HEALTH_TIMEOUT must be a number of seconds" ;; esac
case "$UPDATE_VERIFY" in attestation|none) ;; *) die "UPDATE_VERIFY must be 'attestation' or 'none'" ;; esac
command -v docker >/dev/null 2>&1 || die "docker not found"
[ -f "$UPDATE_COMPOSE_FILE" ] || die "compose file not found: $UPDATE_COMPOSE_FILE"
[ -f "$UPDATE_ENV_FILE" ] || die "env file not found: $UPDATE_ENV_FILE"

mkdir -p "$UPDATE_STATE_DIR"
history="$UPDATE_STATE_DIR/update-history.log"

# One update at a time (the systemd timer and a manual run must not overlap).
exec 9>"$UPDATE_STATE_DIR/update.lock"
if command -v flock >/dev/null 2>&1; then
  flock -n 9 || die "another update is running"
fi

compose() { docker compose -f "$UPDATE_COMPOSE_FILE" --env-file "$UPDATE_ENV_FILE" "$@"; }

# Value of FINANCEAPP_IMAGE in the env file, or the compose default when it is not set.
current_image() {
  local line
  line="$(grep -E '^[[:space:]]*FINANCEAPP_IMAGE=' "$UPDATE_ENV_FILE" | tail -n 1 || true)"
  if [ -n "$line" ]; then
    line="${line#*=}"; line="${line%\"}"; line="${line#\"}"; line="${line%\'}"; line="${line#\'}"
    printf '%s\n' "$line"
  else
    printf '%s\n' "mayswind/ezbookkeeping:2.2.0@sha256:3ffc7b62ac20ccafa6c09c4cd69ba197e257c0dc0adaa0655a0532264c41f982"
  fi
}

# Replace (or add) FINANCEAPP_IMAGE in the env file, keeping every other line and the file mode.
set_image() {
  local tmp
  tmp="$(mktemp "$UPDATE_ENV_FILE.XXXXXX")"
  grep -vE '^[[:space:]]*FINANCEAPP_IMAGE=' "$UPDATE_ENV_FILE" > "$tmp" || true
  printf 'FINANCEAPP_IMAGE=%s\n' "$1" >> "$tmp"
  chmod --reference="$UPDATE_ENV_FILE" "$tmp" 2>/dev/null || chmod 600 "$tmp"
  mv "$tmp" "$UPDATE_ENV_FILE"
}

record() { printf '%s %s\n' "$(date '+%Y-%m-%dT%H:%M:%S%z')" "$*" >> "$history"; }

start_app() {
  compose up -d --no-deps --wait --wait-timeout "$UPDATE_HEALTH_TIMEOUT" "$UPDATE_APP_SERVICE"
}

# --- 1. newest image as a digest -----------------------------------------------------------------
log "update: pulling $UPDATE_IMAGE:$UPDATE_TAG"
docker pull -q "$UPDATE_IMAGE:$UPDATE_TAG" > /dev/null || die "could not pull $UPDATE_IMAGE:$UPDATE_TAG"
target="$(docker image inspect --format '{{range .RepoDigests}}{{println .}}{{end}}' "$UPDATE_IMAGE:$UPDATE_TAG" \
  | grep -F "$UPDATE_IMAGE@sha256:" | head -n 1 || true)"
[ -n "$target" ] || die "could not resolve $UPDATE_IMAGE:$UPDATE_TAG to a digest"

# --- 2. already there? ---------------------------------------------------------------------------
previous="$(current_image)"
if [ "$previous" = "$target" ]; then
  log "update: already on $target"
  exit 0
fi
log "update: current $previous"
log "update: new     $target"
if [ "$check_only" -eq 1 ]; then
  exit 10
fi

# --- 3. provenance ---------------------------------------------------------------------------------
if [ "$UPDATE_VERIFY" = attestation ]; then
  command -v gh >/dev/null 2>&1 || die "gh not found: install it or set UPDATE_VERIFY=none"
  gh attestation verify "oci://$target" --repo "$UPDATE_ATTESTATION_REPO" > /dev/null \
    || die "attestation check failed for $target; nothing changed"
  log "update: attestation ok ($UPDATE_ATTESTATION_REPO)"
fi

# --- 4. backup -------------------------------------------------------------------------------------
log "update: backup before the update"
backup="$("$UPDATE_BACKUP_CMD")" || die "backup failed; nothing changed"
log "update: backup $backup"

# --- 5. switch -------------------------------------------------------------------------------------
set_image "$target"
if start_app; then
  record "updated $previous -> $target backup=$backup"
  log "update: done, app healthy on $target"
  exit 0
fi

# --- 6. rollback -----------------------------------------------------------------------------------
log "update: app not healthy within ${UPDATE_HEALTH_TIMEOUT}s; logs saved, rolling back to $previous"
compose logs --no-color --tail 300 "$UPDATE_APP_SERVICE" > "$UPDATE_STATE_DIR/failed-update.log" 2>&1 || true
set_image "$previous"
if start_app; then
  record "rolled-back $target -> $previous backup=$backup"
  log "update: rolled back; app healthy on $previous. Logs: $UPDATE_STATE_DIR/failed-update.log"
  exit 2
fi

record "rollback-failed $target -> $previous backup=$backup"
log "update: ROLLBACK FAILED: the previous version is not healthy either."
log "update: restore the backup taken before the update with:"
log "update:   $UPDATE_REPO_DIR/scripts/backup/restore.sh $backup"
exit 3
