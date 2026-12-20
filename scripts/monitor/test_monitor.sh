#!/usr/bin/env bash
# Tests for check.sh and notify.sh with fake curl, rclone, docker, df and powershell.exe on PATH.
# No Docker, no network, no Windows needed; fictitious data only.
#
#   scripts/monitor/test_monitor.sh

set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/financeapp-monitor-test.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT

passed=0
ok() { passed=$((passed + 1)); printf 'PASS %s\n' "$*"; }
fail() { printf 'FAIL %s\n' "$*"; exit 1; }

fake="$tmp/fake"; mkdir -p "$fake/bin"
export FAKE_DIR="$fake"
export BACKUP_DIR="$tmp/backups" MONITOR_STATE_DIR="$tmp/state"
export BACKUP_COMPOSE_FILE="$tmp/compose.yaml" BACKUP_ENV_FILE="$tmp/real.env"
export NOTIFY_LOG_FILE="$tmp/notify.log"
unset NOTIFY_NTFY_URL NOTIFY_NTFY_TOKEN NOTIFY_WINDOWS MONITOR_SKIP_OFFSITE
: > "$BACKUP_COMPOSE_FILE"; : > "$BACKUP_ENV_FILE"
mkdir -p "$BACKUP_DIR"

cat > "$fake/bin/curl" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_DIR/curl.log"
[ "${FAKE_HEALTH:-ok}" = ok ]
STUB
cat > "$fake/bin/rclone" <<'STUB'
#!/usr/bin/env bash
[ "$1" = lsf ] || exit 2
[ "${FAKE_RCLONE:-ok}" = ok ] || exit 1
printf '%s;financeapp-backup-20261219T000000Z.tar.gz.age\n' "${FAKE_OFFSITE_TIME:?}"
printf '2020-01-01 00:00:00;unrelated.txt\n'
STUB
cat > "$fake/bin/docker" <<'STUB'
#!/usr/bin/env bash
case "$1" in
  info) echo "$FAKE_DIR/dockerroot" ;;
  compose) printf 'app|running|%s\ndb|running|healthy\n' "${FAKE_APP_HEALTH:-healthy}" ;;
esac
STUB
cat > "$fake/bin/df" <<'STUB'
#!/usr/bin/env bash
printf 'Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/x 100 50 50 %s%% /\n' "${FAKE_DF_USED:-40}"
STUB
cat > "$fake/bin/powershell.exe" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_DIR/ps.args"
printf 'title=%s msg=%s wslenv=%s\n' "$FA_NOTIFY_TITLE" "$FA_NOTIFY_MSG" "$WSLENV" >> "$FAKE_DIR/ps.env"
STUB
chmod +x "$fake"/bin/*
mkdir -p "$fake/dockerroot"
export PATH="$fake/bin:$PATH"

fresh_state() { rm -rf "$MONITOR_STATE_DIR" "$NOTIFY_LOG_FILE" "$fake"/*.log "$fake"/ps.*; unset FAKE_HEALTH FAKE_APP_HEALTH FAKE_DF_USED FAKE_RCLONE; export NOTIFY_WINDOWS=0; }
good_backup() { find "$BACKUP_DIR" -type f -delete; touch "$BACKUP_DIR/financeapp-backup-20261219T000000Z.tar.gz.age" "$BACKUP_DIR/.last-drill-ok"; }
export FAKE_OFFSITE_TIME="$(date -d '-3 hours' '+%Y-%m-%d %H:%M:%S')"
run() { set +e; "$here/check.sh" "$@" > "$tmp/out.txt" 2>&1; rc=$?; set -e; }
notifications() { if [ -f "$NOTIFY_LOG_FILE" ]; then wc -l < "$NOTIFY_LOG_FILE"; else echo 0; fi; }

# 1. all OK
fresh_state; good_backup; run
[ "$rc" = 0 ] || { cat "$tmp/out.txt"; fail "all ok: exit $rc"; }
grep -c '^OK' "$tmp/out.txt" | grep -qx 7 || { cat "$tmp/out.txt"; fail "all ok: expected 7 OK lines"; }
[ "$(notifications)" = 0 ] || fail "all ok: notified"
ok "all checks OK, no notification"

# 2. health down
fresh_state; good_backup; FAKE_HEALTH=fail run
[ "$rc" = 1 ] || fail "health: exit $rc"
grep -q '^FAIL health' "$tmp/out.txt" || fail "health: no FAIL line"
[ "$(notifications)" = 1 ] && grep -q '1 check(s) failing.*health' "$NOTIFY_LOG_FILE" || fail "health: notification missing"
ok "health down: non-zero and one notification"

# 3. stale backup (local and offsite)
fresh_state; good_backup; touch -d '-3 days' "$BACKUP_DIR/financeapp-backup-20261219T000000Z.tar.gz.age"
FAKE_OFFSITE_TIME="$(date -d '-3 days' '+%Y-%m-%d %H:%M:%S')" run
[ "$rc" = 1 ] || fail "stale: exit $rc"
grep -q '^FAIL backup' "$tmp/out.txt" && grep -q '^FAIL offsite' "$tmp/out.txt" || { cat "$tmp/out.txt"; fail "stale: expected backup and offsite FAIL"; }
ok "stale local and offsite backup detected"

# 4. stale drill, low disk, unhealthy container, --quiet, SKIP offsite
fresh_state; good_backup; touch -d '-12 days' "$BACKUP_DIR/.last-drill-ok"
FAKE_DF_USED=95 FAKE_APP_HEALTH=unhealthy MONITOR_SKIP_OFFSITE=1 run --quiet
[ "$rc" = 1 ] || fail "multi: exit $rc"
for c in drill disk-backup disk-docker containers; do grep -q "^FAIL $c" "$tmp/out.txt" || { cat "$tmp/out.txt"; fail "multi: $c not failing"; }; done
grep -q '^OK\|^SKIP' "$tmp/out.txt" && fail "multi: --quiet printed non-failures"
ok "stale drill, low disk and unhealthy container detected; --quiet prints only failures"

# 5. dedupe, repeat after MONITOR_REPEAT_HOURS, recovery
fresh_state; good_backup; FAKE_HEALTH=fail run
[ "$(notifications)" = 1 ] || fail "dedupe: first run should notify"
FAKE_HEALTH=fail run
[ "$rc" = 1 ] && [ "$(notifications)" = 1 ] || fail "dedupe: second identical run notified again"
echo "$(( $(date +%s) - 13 * 3600 ))" > "$MONITOR_STATE_DIR/monitor.notified-at"
FAKE_HEALTH=fail run
[ "$(notifications)" = 2 ] || fail "dedupe: no repeat after 12h"
FAKE_HEALTH=fail FAKE_DF_USED=99 run
[ "$(notifications)" = 3 ] || fail "dedupe: changed set of failures did not notify"
run
[ "$rc" = 0 ] && [ "$(notifications)" = 4 ] && tail -n 1 "$NOTIFY_LOG_FILE" | grep -q 'recovered' || { cat "$NOTIFY_LOG_FILE"; fail "recovery: notification missing"; }
run
[ "$(notifications)" = 4 ] || fail "recovery: notified twice"
ok "dedupe, repeat after 12h, changed set, single recovery notification"

# 6. injection attempts reach PowerShell only through environment variables
fresh_state; export NOTIFY_WINDOWS=1
evil_title="t\$(touch $tmp/pwned1)"
evil_msg="'; calc; ' \$(touch $tmp/pwned2) \`touch $tmp/pwned3\`"
"$here/notify.sh" "$evil_title" "$evil_msg" 2>/dev/null
[ ! -e "$tmp/pwned1" ] && [ ! -e "$tmp/pwned2" ] && [ ! -e "$tmp/pwned3" ] || fail "injection: command executed"
grep -q 'calc' "$fake/ps.args" && fail "injection: text found in the PowerShell command line"
grep -qF "$evil_msg" "$fake/ps.env" || fail "injection: message did not arrive intact through the environment"
grep -q 'wslenv=.*FA_NOTIFY_TITLE:FA_NOTIFY_MSG' "$fake/ps.env" || fail "injection: WSLENV not set"
ok "injection attempts are not executed and never reach the PowerShell command string"

# 7. notify.sh: ntfy channel, token not on the command line, NOTIFY_WINDOWS=0, failing channel ignored
fresh_state
NOTIFY_NTFY_URL=https://ntfy.invalid/topic NOTIFY_NTFY_TOKEN=tk_secret "$here/notify.sh" "Title" "Body" 2>/dev/null
grep -q 'Title: Title' "$fake/curl.log" && grep -q 'ntfy.invalid/topic' "$fake/curl.log" || fail "ntfy: request not sent"
grep -q 'tk_secret' "$fake/curl.log" && fail "ntfy: token visible in the curl arguments"
[ ! -e "$fake/ps.args" ] || fail "NOTIFY_WINDOWS=0 still called powershell"
FAKE_HEALTH=fail NOTIFY_NTFY_URL=https://ntfy.invalid/topic "$here/notify.sh" "T" "M" 2>/dev/null || fail "failing channel changed the exit code"
ok "ntfy channel, token hidden, Windows toast switch, channel failure ignored"

# 8. notify_failure helper: no-op without notify.sh, never changes the exit code
( set +e; source "$here/../backup/lib.sh"; BACKUP_REPO_DIR="$tmp/none"; notify_failure a b; exit $? ) || fail "notify_failure not a no-op when notify.sh is missing"
ok "notify_failure is a no-op without notify.sh"

printf '\n%s checks passed\n' "$passed"
