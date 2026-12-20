#!/usr/bin/env bash
# Health checks for the financeapp stack on the notebook. Alerts through notify.sh when something fails.
#
#   scripts/monitor/check.sh [--quiet] [--no-notify]
#
#   --quiet      print only failing checks
#   --no-notify  print and set the exit code, but do not alert or touch the state folder
#
# Checks (one line each: OK, FAIL or SKIP):
#   health    app answers MONITOR_HEALTH_URL (default http://127.0.0.1:8080/healthz.json)
#   backup    newest local archive is at most MONITOR_BACKUP_MAX_AGE_HOURS old (default 36)
#   offsite   newest copy on the rclone remote is at most that old (skip with MONITOR_SKIP_OFFSITE=1)
#   drill     BACKUP_DIR/.last-drill-ok is at most MONITOR_DRILL_MAX_AGE_DAYS old (default 9)
#   disk      free space of BACKUP_DIR's and Docker's filesystems is at least MONITOR_MIN_FREE_PCT (default 10)
#   containers  compose services app and db are running and healthy
# Alert spam control: state in MONITOR_STATE_DIR (default ~/.local/state/financeapp). An alert is sent when
# the set of failing checks changes, or every MONITOR_REPEAT_HOURS (default 12) while it keeps failing; one
# "recovered" message is sent when everything passes again. Exits 1 if any check failed.
# Backup variables (BACKUP_DIR, BACKUP_RCLONE_*, BACKUP_COMPOSE_FILE...) are the same as in
# docs/runbooks/backup.md. See docs/runbooks/monitoring.md.

# shellcheck source=../backup/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/../backup/lib.sh"
MONITOR_SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

MONITOR_HEALTH_URL="${MONITOR_HEALTH_URL:-http://127.0.0.1:8080/healthz.json}"
MONITOR_BACKUP_MAX_AGE_HOURS="${MONITOR_BACKUP_MAX_AGE_HOURS:-36}"
MONITOR_DRILL_MAX_AGE_DAYS="${MONITOR_DRILL_MAX_AGE_DAYS:-9}"
MONITOR_MIN_FREE_PCT="${MONITOR_MIN_FREE_PCT:-10}"
MONITOR_REPEAT_HOURS="${MONITOR_REPEAT_HOURS:-12}"
MONITOR_SKIP_OFFSITE="${MONITOR_SKIP_OFFSITE:-0}"
MONITOR_STATE_DIR="${MONITOR_STATE_DIR:-$HOME/.local/state/financeapp}"
BACKUP_RCLONE_REMOTE="${BACKUP_RCLONE_REMOTE:-gdrive:}"
BACKUP_RCLONE_FOLDER="${BACKUP_RCLONE_FOLDER:-financeapp-backups}"

quiet=0
notify=1
while [ $# -gt 0 ]; do
  case "$1" in
    --quiet) quiet=1 ;;
    --no-notify) notify=0 ;;
    -h|--help) sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'; exit 2 ;;
    *) die "unknown option: $1" ;;
  esac
  shift
done
for v in MONITOR_BACKUP_MAX_AGE_HOURS MONITOR_DRILL_MAX_AGE_DAYS MONITOR_MIN_FREE_PCT MONITOR_REPEAT_HOURS; do
  case "${!v}" in ''|*[!0-9]*) die "$v must be a number" ;; esac
done

failed=()      # names of failing checks
summary=()     # one line per failing check
record() { # <OK|FAIL|SKIP> <check> <detail>
  if [ "$1" != OK ] && [ "$1" != SKIP ]; then failed+=("$2"); summary+=("$2: $3"); fi
  if [ "$quiet" = 0 ] || [ "$1" = FAIL ]; then printf '%-4s %-10s %s\n' "$1" "$2" "$3"; fi
}

now="$(date +%s)"
age_text() { # <seconds> -> "3h" or "2d"
  local s="$1"
  if [ "$s" -ge 172800 ]; then printf '%sd' $((s / 86400)); else printf '%sh' $((s / 3600)); fi
}

# --- health ------------------------------------------------------------------------------------
if curl -fsS --max-time 10 "$MONITOR_HEALTH_URL" >/dev/null 2>&1; then
  record OK health "$MONITOR_HEALTH_URL answers"
else
  record FAIL health "$MONITOR_HEALTH_URL does not answer"
fi

# --- local backup age --------------------------------------------------------------------------
max_backup=$((MONITOR_BACKUP_MAX_AGE_HOURS * 3600))
newest=""
if [ -d "$BACKUP_DIR" ]; then
  newest="$(find "$BACKUP_DIR" -maxdepth 1 -type f \( -name "$BACKUP_PREFIX-*.tar.gz" -o -name "$BACKUP_PREFIX-*.tar.gz.age" \) -printf '%T@ %f\n' | sort -rn | head -n 1 || true)"
fi
if [ -z "$newest" ]; then
  record FAIL backup "no archive in $BACKUP_DIR"
else
  age=$((now - ${newest%%.*}))
  if [ "$age" -le "$max_backup" ]; then
    record OK backup "newest archive is $(age_text "$age") old"
  else
    record FAIL backup "newest archive is $(age_text "$age") old (limit ${MONITOR_BACKUP_MAX_AGE_HOURS}h)"
  fi
fi

# --- offsite copy age --------------------------------------------------------------------------
if [ "$MONITOR_SKIP_OFFSITE" = 1 ]; then
  record SKIP offsite "MONITOR_SKIP_OFFSITE=1"
elif ! command -v rclone >/dev/null 2>&1; then
  record FAIL offsite "rclone not found"
else
  case "$BACKUP_RCLONE_REMOTE" in
    *:|*/) dest="$BACKUP_RCLONE_REMOTE$BACKUP_RCLONE_FOLDER" ;;
    *) dest="$BACKUP_RCLONE_REMOTE/$BACKUP_RCLONE_FOLDER" ;;
  esac
  if ! listing="$(timeout 120 rclone lsf --files-only --format tp "$dest" 2>/dev/null)"; then
    record FAIL offsite "could not list $dest"
  else
    # Lines are "<time>;<name>". Keep backup names only, newest first.
    name_re="^${BACKUP_PREFIX//./\\.}-[0-9]{8}T[0-9]{6}Z\\.tar\\.gz\\.age\$"
    line="$(while IFS=';' read -r t n; do
      if [[ "$n" =~ $name_re ]]; then printf '%s;%s\n' "$t" "$n"; fi
    done <<< "$listing" | sort -r | head -n 1)"
    if [ -z "$line" ]; then
      record FAIL offsite "no backup found on $dest"
    elif ! ts="$(date -d "${line%%;*}" +%s 2>/dev/null)"; then
      record FAIL offsite "could not read the time of the newest copy"
    else
      age=$((now - ts))
      if [ "$age" -le "$max_backup" ]; then
        record OK offsite "newest Drive copy is $(age_text "$age") old"
      else
        record FAIL offsite "newest Drive copy is $(age_text "$age") old (limit ${MONITOR_BACKUP_MAX_AGE_HOURS}h)"
      fi
    fi
  fi
fi

# --- last successful drill ---------------------------------------------------------------------
if [ -f "$BACKUP_DIR/.last-drill-ok" ]; then
  age=$((now - $(stat -c %Y "$BACKUP_DIR/.last-drill-ok")))
  if [ "$age" -le $((MONITOR_DRILL_MAX_AGE_DAYS * 86400)) ]; then
    record OK drill "last successful drill $(age_text "$age") ago"
  else
    record FAIL drill "last successful drill $(age_text "$age") ago (limit ${MONITOR_DRILL_MAX_AGE_DAYS}d)"
  fi
else
  record FAIL drill "no successful drill recorded yet"
fi

# --- free disk ---------------------------------------------------------------------------------
check_disk() { # <label> <path>
  local used free
  if ! used="$(df -P "$2" 2>/dev/null | awk 'NR == 2 { gsub("%", "", $5); print $5 }')" || [ -z "$used" ]; then
    record SKIP "disk-$1" "cannot read $2"
    return
  fi
  free=$((100 - used))
  if [ "$free" -ge "$MONITOR_MIN_FREE_PCT" ]; then
    record OK "disk-$1" "${free}% free on $2"
  else
    record FAIL "disk-$1" "only ${free}% free on $2 (limit ${MONITOR_MIN_FREE_PCT}%)"
  fi
}
if [ -d "$BACKUP_DIR" ]; then check_disk backup "$BACKUP_DIR"; else record SKIP disk-backup "no $BACKUP_DIR"; fi
docker_root=""
if command -v docker >/dev/null 2>&1; then docker_root="$(docker info -f '{{.DockerRootDir}}' 2>/dev/null || true)"; fi
if [ -n "$docker_root" ]; then check_disk docker "$docker_root"; else record SKIP disk-docker "Docker data root unreadable"; fi

# --- containers --------------------------------------------------------------------------------
if [ "$BACKUP_MODE" != compose ]; then
  record SKIP containers "BACKUP_MODE is $BACKUP_MODE"
elif ! command -v docker >/dev/null 2>&1 || [ ! -f "$BACKUP_COMPOSE_FILE" ] || [ ! -f "$BACKUP_ENV_FILE" ]; then
  record FAIL containers "docker, $BACKUP_COMPOSE_FILE or $BACKUP_ENV_FILE not available"
elif ! ps_out="$(compose ps --all --format '{{.Service}}|{{.State}}|{{.Health}}' 2>/dev/null)"; then
  record FAIL containers "docker compose ps failed"
else
  bad=()
  for svc in "$BACKUP_APP_SERVICE" "$BACKUP_DB_SERVICE"; do
    row="$(printf '%s\n' "$ps_out" | awk -F'|' -v s="$svc" '$1 == s { print; exit }')"
    state="$(printf '%s' "$row" | cut -d'|' -f2)"
    health="$(printf '%s' "$row" | cut -d'|' -f3)"
    if [ -z "$row" ]; then bad+=("$svc missing")
    elif [ "$state" != running ]; then bad+=("$svc $state")
    elif [ -n "$health" ] && [ "$health" != healthy ]; then bad+=("$svc $health")
    fi
  done
  if [ "${#bad[@]}" -eq 0 ]; then
    record OK containers "$BACKUP_APP_SERVICE and $BACKUP_DB_SERVICE running"
  else
    record FAIL containers "$(IFS=,; printf '%s' "${bad[*]}")"
  fi
fi

# --- alerts with de-duplication ----------------------------------------------------------------
rc=0
[ "${#failed[@]}" -eq 0 ] || rc=1
[ "$notify" = 1 ] || exit "$rc"

mkdir -p "$MONITOR_STATE_DIR"
key_file="$MONITOR_STATE_DIR/monitor.failing"
time_file="$MONITOR_STATE_DIR/monitor.notified-at"
prev_key=""
[ ! -f "$key_file" ] || prev_key="$(cat "$key_file")"
send() { "$MONITOR_SCRIPT_DIR/notify.sh" "$1" "$2" || true; }

if [ "$rc" = 1 ]; then
  key="$(printf '%s\n' "${failed[@]}" | sort | paste -sd, -)"
  last=0
  [ ! -f "$time_file" ] || last="$(cat "$time_file")"
  case "$last" in ''|*[!0-9]*) last=0 ;; esac
  if [ "$key" != "$prev_key" ] || [ $((now - last)) -ge $((MONITOR_REPEAT_HOURS * 3600)) ]; then
    send "financeapp: ${#failed[@]} check(s) failing" "$(printf '%s\n' "${summary[@]}")"
    printf '%s\n' "$now" > "$time_file"
  fi
  printf '%s\n' "$key" > "$key_file"
elif [ -n "$prev_key" ]; then
  send "financeapp: recovered" "All checks pass again (were failing: $prev_key)"
  rm -f "$key_file" "$time_file"
fi
exit "$rc"
