#!/usr/bin/env bash
# Tests for drill.sh with fake docker, rclone and curl on PATH, fictitious data only. No Docker daemon,
# no Drive, no network. The fake docker records every call; the restore step is a recording stub.
#
#   scripts/backup/test_drill.sh

set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/financeapp-drill-test.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT

passed=0
ok() { passed=$((passed + 1)); printf 'PASS %s\n' "$*"; }
fail() { printf 'FAIL %s\n' "$*"; exit 1; }

export BACKUP_DIR="$tmp/backups"
export BACKUP_RCLONE_REMOTE="gdrive:" BACKUP_RCLONE_FOLDER="financeapp-backups"
export BACKUP_COMPOSE_FILE="$tmp/compose.yaml" BACKUP_ENV_FILE="$tmp/real.env"
export NOTIFY_WINDOWS=0 NOTIFY_LOG_FILE="$tmp/notify.log"
export DRILL_WAIT_INTERVAL=0 DRILL_HEALTH_TIMEOUT=1
unset BACKUP_AGE_RECIPIENT BACKUP_AGE_RECIPIENTS_FILE NOTIFY_NTFY_URL COMPOSE_PROJECT_NAME BACKUP_COMPOSE_PROJECT
: > "$tmp/age-key.txt"
export BACKUP_AGE_IDENTITY="$tmp/age-key.txt"
mkdir -p "$BACKUP_DIR"
: > "$BACKUP_COMPOSE_FILE"
printf 'POSTGRES_PASSWORD=fake\nFINANCEAPP_PORT=8080\nCOMPOSE_PROJECT_NAME=financeapp\n' > "$BACKUP_ENV_FILE"
touch "$BACKUP_DIR/financeapp-backup-20261201T000000Z.tar.gz.age" "$BACKUP_DIR/financeapp-backup-20261210T000000Z.tar.gz.age"

fake="$tmp/fake"; mkdir -p "$fake/bin" "$fake/remote"
touch "$fake/remote/financeapp-backup-20261205T000000Z.tar.gz.age" "$fake/remote/financeapp-backup-20261215T000000Z.tar.gz.age" "$fake/remote/other.txt"
export FAKE_DIR="$fake"
cat > "$fake/bin/docker" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_DIR/docker.log"
case " $* " in
  *" exec "*)
    last="${*: -1}"
    case "$last" in
      user) echo "${FAKE_USERS:-3}" ;;
      account) echo 5 ;;
      transaction) echo 120 ;;
      *) exit 1 ;;
    esac ;;
esac
exit 0
STUB
cat > "$fake/bin/curl" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_DIR/curl.log"
[ "${FAKE_HEALTH:-ok}" = ok ]
STUB
cat > "$fake/bin/rclone" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_DIR/rclone.log"
case "$1" in
  lsf) ls "$FAKE_DIR/remote" ;;
  copyto) cp "$FAKE_DIR/remote/$(basename "$2")" "$3" ;;
  *) exit 2 ;;
esac
STUB
cat > "$fake/restore.sh" <<'STUB'
#!/usr/bin/env bash
printf 'archive=%s env_file=%s project=%s compose_project=%s dir=%s\n' "$1" "$BACKUP_ENV_FILE" "$BACKUP_COMPOSE_PROJECT" "$COMPOSE_PROJECT_NAME" "$BACKUP_DIR" >> "$FAKE_DIR/restore.log"
[ "${FAKE_RESTORE:-ok}" = ok ]
STUB
chmod +x "$fake"/bin/* "$fake/restore.sh"
export PATH="$fake/bin:$PATH"
export DRILL_RESTORE_SCRIPT="$fake/restore.sh"

reset() { rm -f "$fake"/*.log "$BACKUP_DIR/drill.log" "$BACKUP_DIR/.last-drill-ok" "$NOTIFY_LOG_FILE"; unset FAKE_HEALTH FAKE_USERS FAKE_RESTORE; }
run() { set +e; "$here/drill.sh" "$@" > "$tmp/out.txt" 2>&1; rc=$?; set -e; }
assert_project_only_drill() {
  # every compose call that names a project must name financeapp-drill, and every compose call has -p
  local bad
  bad="$(grep -v '^compose -p financeapp-drill ' "$fake/docker.log" || true)"
  [ -z "$bad" ] || fail "$1: docker call without -p financeapp-drill: $bad"
  ! grep -qE -- '-p (financeapp)( |$)' "$fake/docker.log" || fail "$1: real project named"
}
assert_down() { grep -q '^compose -p financeapp-drill .* down -v$' "$fake/docker.log" || fail "$1: down -v not called"; [ "$(grep -c ' down ' "$fake/docker.log")" = 1 ] || fail "$1: down called not exactly once"; }

# 1. success from the newest local archive
reset; run
[ "$rc" = 0 ] || { cat "$tmp/out.txt"; fail "success: exit $rc"; }
grep -q 'archive=.*financeapp-backup-20261210T000000Z.tar.gz.age ' "$fake/restore.log" || fail "success: newest local archive not used"
grep -q 'project=financeapp-drill compose_project=financeapp-drill' "$fake/restore.log" || fail "success: restore not pointed at the drill project"
grep -q "env_file=$tmp/real.env" "$fake/restore.log" && fail "success: restore used the real env file"
grep -q "dir=$BACKUP_DIR\$" "$fake/restore.log" && fail "success: restore used the real BACKUP_DIR"
assert_project_only_drill success; assert_down success
grep -q 'FINANCEAPP_PORT' "$fake/docker.log" && fail "env leaked into args"
grep -q '127.0.0.1:18080/healthz.json' "$fake/curl.log" || fail "success: wrong health URL"
[ -f "$BACKUP_DIR/.last-drill-ok" ] || fail "success: .last-drill-ok missing"
grep -qE 'financeapp-backup-20261210T000000Z.tar.gz.age OK users=3 accounts=5 transactions=120$' "$BACKUP_DIR/drill.log" || fail "success: log line: $(cat "$BACKUP_DIR/drill.log")"
[ ! -e "$NOTIFY_LOG_FILE" ] || fail "success: unexpected notification"
ls "${TMPDIR:-/tmp}"/financeapp-drill.* >/dev/null 2>&1 && fail "success: temp dir left behind"
ok "success: newest local archive, project financeapp-drill only, down -v, log line, .last-drill-ok"

# 2. DRILL_PORT and explicit archive
reset; touch "$tmp/mine.tar.gz"; DRILL_PORT=19999 run "$tmp/mine.tar.gz"
[ "$rc" = 0 ] || fail "port/arg: exit $rc"
grep -q '127.0.0.1:19999/' "$fake/curl.log" || fail "port: DRILL_PORT ignored"
grep -q "archive=$tmp/mine.tar.gz " "$fake/restore.log" || fail "arg: explicit archive ignored"
ok "DRILL_PORT and explicit archive"

# 3. --from-offsite
reset; run --from-offsite
[ "$rc" = 0 ] || { cat "$tmp/out.txt"; fail "offsite: exit $rc"; }
grep -q 'copyto gdrive:financeapp-backups/financeapp-backup-20261215T000000Z.tar.gz.age ' "$fake/rclone.log" || fail "offsite: newest remote copy not downloaded"
grep -q 'financeapp-backup-20261215T000000Z.tar.gz.age OK' "$BACKUP_DIR/drill.log" || fail "offsite: log"
assert_project_only_drill offsite
ok "--from-offsite downloads the newest Drive copy"

# 4. health failure
reset; FAKE_HEALTH=fail run
[ "$rc" -ne 0 ] || fail "health: exit 0"
assert_project_only_drill health; assert_down health
grep -q ' FAIL ' "$BACKUP_DIR/drill.log" || fail "health: FAIL line missing"
[ ! -e "$BACKUP_DIR/.last-drill-ok" ] || fail "health: .last-drill-ok written"
grep -q 'restore drill failed' "$NOTIFY_LOG_FILE" || fail "health: no notification"
ok "healthz failure: non-zero, down -v, FAIL line, notification"

# 5. empty user table
reset; FAKE_USERS=0 run
[ "$rc" -ne 0 ] || fail "empty: exit 0"
assert_down empty
grep -q 'FAIL user table is empty (users=0' "$BACKUP_DIR/drill.log" || fail "empty: log: $(cat "$BACKUP_DIR/drill.log")"
ok "empty user table: non-zero, down -v"

# 6. restore failure
reset; FAKE_RESTORE=fail run
[ "$rc" -ne 0 ] || fail "restore: exit 0"
assert_down restore
grep -q 'up -d$' "$fake/docker.log" && fail "restore: app started after failed restore"
ok "restore failure: non-zero, down -v, app not started"

# 7. nothing to test: no teardown needed, still non-zero and logged
reset; rm "$BACKUP_DIR"/financeapp-backup-*; run
[ "$rc" -ne 0 ] || fail "no archive: exit 0"
[ ! -e "$fake/docker.log" ] || fail "no archive: docker was called"
grep -q ' FAIL ' "$BACKUP_DIR/drill.log" || fail "no archive: FAIL line missing"
ok "no archive: fails before touching docker"

# 8. refuses when the real project is named like the drill project
reset; touch "$BACKUP_DIR/financeapp-backup-20261210T000000Z.tar.gz.age"
printf 'COMPOSE_PROJECT_NAME=financeapp-drill\n' >> "$BACKUP_ENV_FILE"; run
[ "$rc" -ne 0 ] || fail "same name: exit 0"
[ ! -e "$fake/docker.log" ] || fail "same name: docker was called"
ok "refuses to run when the real project has the drill name"

# 9. encrypted archive without an age identity fails before docker
sed -i '/^COMPOSE_PROJECT_NAME=financeapp-drill$/d' "$BACKUP_ENV_FILE"
reset; touch "$BACKUP_DIR/financeapp-backup-20261210T000000Z.tar.gz.age"
saved_identity="$BACKUP_AGE_IDENTITY"; unset BACKUP_AGE_IDENTITY; run
export BACKUP_AGE_IDENTITY="$saved_identity"
[ "$rc" -ne 0 ] || fail "no identity: exit 0"
[ ! -e "$fake/docker.log" ] || fail "no identity: docker was called"
ok "encrypted archive without BACKUP_AGE_IDENTITY fails before docker"

printf '\n%s checks passed\n' "$passed"
