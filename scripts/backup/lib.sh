# shellcheck shell=bash
# Shared settings and helpers for backup.sh and restore.sh. Source it; do not run it.
# Every setting comes from an environment variable with a default. See docs/runbooks/backup.md.

set -euo pipefail
umask 077

BACKUP_SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKUP_REPO_DIR="$(cd "$BACKUP_SCRIPT_DIR/../.." && pwd)"

# Where archives go. Must be outside the repository.
BACKUP_DIR="${BACKUP_DIR:-$HOME/financeapp-backups}"
# How many regular archives to keep (pre-restore copies are not rotated).
BACKUP_KEEP="${BACKUP_KEEP:-14}"
# compose: the Docker Compose stack in deploy/ (PostgreSQL). local: a plain binary run with SQLite.
BACKUP_MODE="${BACKUP_MODE:-compose}"
# Archive name prefix.
BACKUP_PREFIX="${BACKUP_PREFIX:-financeapp-backup}"

# Optional encryption with age. Set one of these to encrypt; restore then needs BACKUP_AGE_IDENTITY.
BACKUP_AGE_RECIPIENT="${BACKUP_AGE_RECIPIENT:-}"
BACKUP_AGE_RECIPIENTS_FILE="${BACKUP_AGE_RECIPIENTS_FILE:-}"
BACKUP_AGE_IDENTITY="${BACKUP_AGE_IDENTITY:-}"

# compose mode
BACKUP_COMPOSE_FILE="${BACKUP_COMPOSE_FILE:-$BACKUP_REPO_DIR/deploy/compose.yaml}"
BACKUP_ENV_FILE="${BACKUP_ENV_FILE:-$BACKUP_REPO_DIR/deploy/.env}"
BACKUP_APP_SERVICE="${BACKUP_APP_SERVICE:-app}"
BACKUP_DB_SERVICE="${BACKUP_DB_SERVICE:-db}"
# Paths inside the app container (see Dockerfile).
BACKUP_CONTAINER_ROOT="${BACKUP_CONTAINER_ROOT:-/ezbookkeeping}"

# local mode: paths relative to BACKUP_APP_DIR unless absolute (defaults of conf/ezbookkeeping.ini).
BACKUP_APP_DIR="${BACKUP_APP_DIR:-$PWD}"
BACKUP_SQLITE_PATH="${BACKUP_SQLITE_PATH:-data/ezbookkeeping.db}"
BACKUP_STORAGE_DIR="${BACKUP_STORAGE_DIR:-storage}"
BACKUP_CONFIG_FILE="${BACKUP_CONFIG_FILE:-conf/ezbookkeeping.ini}"

# shellcheck disable=SC2034  # used by backup.sh and restore.sh
ARCHIVE_FORMAT_VERSION=1

log() { printf '[%s] %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >&2; }
die() { log "ERROR: $*"; exit 1; }

abs_path() {
  case "$1" in
    /*) printf '%s\n' "$1" ;;
    *) printf '%s\n' "$BACKUP_APP_DIR/$1" ;;
  esac
}

require_cmd() {
  local c
  for c in "$@"; do
    command -v "$c" >/dev/null 2>&1 || die "required command not found: $c"
  done
}

# BACKUP_COMPOSE_PROJECT (optional, set by drill.sh) forces the compose project with -p, so a restore
# can never reach the real stack's volumes.
compose() {
  local project=()
  if [ -n "${BACKUP_COMPOSE_PROJECT:-}" ]; then project=(-p "$BACKUP_COMPOSE_PROJECT"); fi
  docker compose "${project[@]}" -f "$BACKUP_COMPOSE_FILE" --env-file "$BACKUP_ENV_FILE" "$@"
}

# Send an alert through scripts/monitor/notify.sh. A no-op when that script is missing, and it never
# changes the exit code of the caller or fails: alerting must not break the job it reports on.
notify_failure() { # <title> <message>
  local n="$BACKUP_REPO_DIR/scripts/monitor/notify.sh"
  if [ -x "$n" ]; then "$n" "$1" "$2" || true; fi
  return 0
}

check_mode() {
  case "$BACKUP_MODE" in
    compose)
      require_cmd docker
      [ -f "$BACKUP_COMPOSE_FILE" ] || die "compose file not found: $BACKUP_COMPOSE_FILE"
      [ -f "$BACKUP_ENV_FILE" ] || die "env file not found: $BACKUP_ENV_FILE"
      ;;
    local) ;;
    *) die "BACKUP_MODE must be 'compose' or 'local', got '$BACKUP_MODE'" ;;
  esac
}

# Refuse a backup folder inside the Git repository: archives hold real data.
check_backup_dir_outside_repo() {
  local dir
  dir="$(realpath -m "$BACKUP_DIR")"
  case "$dir/" in
    "$(realpath "$BACKUP_REPO_DIR")/"*) die "BACKUP_DIR ($dir) is inside the repository; choose a folder outside it" ;;
  esac
  mkdir -p "$BACKUP_DIR"
}

# SQLite helpers: use the sqlite3 CLI when present, else Python's sqlite3 module.
sqlite_snapshot() { # <source db> <destination file>
  if command -v sqlite3 >/dev/null 2>&1; then
    sqlite3 "file:$1?mode=ro" ".timeout 10000" ".backup '$2'"
  else
    require_cmd python3
    python3 -I - "$1" "$2" <<'PY'
import sqlite3, sys
src = sqlite3.connect("file:" + sys.argv[1] + "?mode=ro", uri=True, timeout=10)
dst = sqlite3.connect(sys.argv[2])
with dst:
    src.backup(dst)
dst.close()
src.close()
PY
  fi
}

sqlite_integrity_check() { # <db file>; prints the result, returns non-zero unless "ok"
  local out
  if command -v sqlite3 >/dev/null 2>&1; then
    out="$(sqlite3 "file:$1?mode=ro" "PRAGMA integrity_check;" 2>&1)" || { printf '%s\n' "$out"; return 1; }
  else
    require_cmd python3
    out="$(python3 -I - "$1" <<'PY' 2>&1
import sqlite3, sys
con = sqlite3.connect("file:" + sys.argv[1] + "?mode=ro", uri=True)
print("\n".join(r[0] for r in con.execute("PRAGMA integrity_check")))
PY
)" || { printf '%s\n' "$out"; return 1; }
  fi
  printf '%s\n' "$out"
  [ "$out" = "ok" ]
}

# Is the app server running? compose: the app service is up. local: an ezbookkeeping server process exists.
server_running() {
  if [ "$BACKUP_MODE" = compose ]; then
    [ -n "$(compose ps --status running -q "$BACKUP_APP_SERVICE" 2>/dev/null)" ]
  else
    pgrep -f '(^|/)ezbookkeeping( .*)? server run' >/dev/null 2>&1
  fi
}
