#!/usr/bin/env bash
# Tests for update.sh with fake docker, gh and backup commands. Nothing touches a real Docker daemon.
#
#   scripts/update/test_update.sh

# shellcheck disable=SC2015  # "cond || fail" is intended: fail exits
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/financeapp-update-test.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT

passed=0
ok() { passed=$((passed + 1)); printf 'PASS %s\n' "$*"; }
fail() { printf 'FAIL %s\n' "$*"; exit 1; }

repo="ghcr.io/example/financeapp"
old="$repo@sha256:1111111111111111111111111111111111111111111111111111111111111111"
new="$repo@sha256:2222222222222222222222222222222222222222222222222222222222222222"

mkdir -p "$tmp/bin" "$tmp/deploy"
: > "$tmp/deploy/compose.yaml"

# Fake docker. FAKE_REMOTE is the digest the tag resolves to; FAKE_HEALTHY lists the images that
# become healthy. Every call is appended to calls.log; "up" records the image it would start.
cat > "$tmp/bin/docker" <<'SH'
#!/usr/bin/env bash
echo "docker $*" >> "$FAKE_DIR/calls.log"
case "$1" in
  pull) [ "${FAKE_PULL_FAIL:-0}" = 1 ] && exit 1; exit 0 ;;
  image) printf '%s\n' "$FAKE_REMOTE"; exit 0 ;;
  compose)
    shift
    env_file=""
    while [ $# -gt 0 ]; do
      case "$1" in
        -f) shift 2 ;;
        --env-file) env_file="$2"; shift 2 ;;
        *) break ;;
      esac
    done
    case "$1" in
      up)
        img="$(grep -E '^FINANCEAPP_IMAGE=' "$env_file" | tail -n 1 | cut -d= -f2-)"
        echo "up $img" >> "$FAKE_DIR/ups.log"
        case " $FAKE_HEALTHY " in *" $img "*) exit 0 ;; *) exit 1 ;; esac ;;
      logs) echo "fake app log"; exit 0 ;;
    esac ;;
esac
exit 0
SH
cat > "$tmp/bin/gh" <<'SH'
#!/usr/bin/env bash
echo "gh $*" >> "$FAKE_DIR/calls.log"
[ "${FAKE_ATTEST_FAIL:-0}" = 1 ] && exit 1
exit 0
SH
cat > "$tmp/bin/fake-backup" <<'SH'
#!/usr/bin/env bash
echo "backup prefix=$BACKUP_PREFIX env=$BACKUP_ENV_FILE age=${BACKUP_AGE_RECIPIENT:-}" >> "$FAKE_DIR/calls.log"
[ "${FAKE_BACKUP_FAIL:-0}" = 1 ] && exit 1
echo "/backups/$BACKUP_PREFIX-20261218.tar.gz.age"
SH
chmod +x "$tmp/bin/"*

export PATH="$tmp/bin:$PATH"
export FAKE_DIR="$tmp"
export UPDATE_IMAGE="$repo" UPDATE_STATE_DIR="$tmp/state" UPDATE_HEALTH_TIMEOUT=5
export UPDATE_COMPOSE_FILE="$tmp/deploy/compose.yaml" UPDATE_ENV_FILE="$tmp/deploy/.env"
export UPDATE_BACKUP_CMD="$tmp/bin/fake-backup"
# Never read the real ~/.config/financeapp during tests.
export UPDATE_CONFIG_DIR="$tmp/config"
unset BACKUP_AGE_RECIPIENT

reset() {
  rm -rf "$tmp/state" "$tmp/calls.log" "$tmp/ups.log" "$tmp/config"
  printf 'POSTGRES_PASSWORD=fake\nFINANCEAPP_IMAGE=%s\nEBK_SECURITY_SECRET_KEY=fake\n' "$old" > "$tmp/deploy/.env"
  chmod 600 "$tmp/deploy/.env"
  unset FAKE_PULL_FAIL FAKE_ATTEST_FAIL FAKE_BACKUP_FAIL
  export FAKE_REMOTE="$new" FAKE_HEALTHY="$old $new"
}
run() { set +e; "$here/update.sh" "$@" > "$tmp/out.log" 2>&1; rc=$?; set -e; }
image_now() { grep -E '^FINANCEAPP_IMAGE=' "$tmp/deploy/.env" | cut -d= -f2-; }

# 1. already up to date: no backup, no restart
reset; export FAKE_REMOTE="$old"; run
[ "$rc" = 0 ] && ! grep -q '^backup' "$tmp/calls.log" && [ ! -f "$tmp/ups.log" ] || fail "up to date should do nothing"
ok "already up to date does nothing"

# 2. --check reports an update without changing anything
reset; run --check
[ "$rc" = 10 ] && [ "$(image_now)" = "$old" ] && ! grep -q '^backup' "$tmp/calls.log" || fail "--check"
ok "--check exits 10 and changes nothing"

# 3. happy path: attestation, backup with its own prefix, then the new digest is healthy
reset; run
[ "$rc" = 0 ] || { cat "$tmp/out.log"; fail "update should succeed"; }
[ "$(image_now)" = "$new" ] || fail "env should point at the new digest"
grep -q "gh attestation verify oci://$new --repo omatheusgit/financeapp" "$tmp/calls.log" || fail "attestation not checked"
grep -q 'backup prefix=financeapp-preupdate' "$tmp/calls.log" || fail "backup not taken with preupdate prefix"
grep -q 'POSTGRES_PASSWORD=fake' "$tmp/deploy/.env" && grep -q 'EBK_SECURITY_SECRET_KEY=fake' "$tmp/deploy/.env" || fail "other env lines lost"
[ "$(grep -c '^FINANCEAPP_IMAGE=' "$tmp/deploy/.env")" = 1 ] || fail "FINANCEAPP_IMAGE duplicated"
[ "$(stat -c %a "$tmp/deploy/.env")" = 600 ] || fail "env file mode changed"
grep -q "updated $old -> $new" "$tmp/state/update-history.log" || fail "history not written"
grep -q 'up -d --no-deps --wait --wait-timeout 5 app' "$tmp/calls.log" || fail "only the app should be recreated"
[ ! -e "$tmp/state/env.before-update" ] || fail "no copy of deploy/.env secrets should be left in the state dir"
ok "update verifies, backs up, switches and records history"

# order: attestation before backup before restart
a=$(grep -n '^gh attestation' "$tmp/calls.log" | cut -d: -f1 | head -1)
b=$(grep -n '^backup' "$tmp/calls.log" | cut -d: -f1 | head -1)
u=$(grep -n 'compose.* up ' "$tmp/calls.log" | cut -d: -f1 | head -1)
[ "$a" -lt "$b" ] && [ "$b" -lt "$u" ] || fail "order should be attestation, backup, restart"
ok "attestation, then backup, then restart"

# 4. new version unhealthy: back to the previous digest, exit 2, logs kept
reset; export FAKE_HEALTHY="$old"; run
[ "$rc" = 2 ] || { cat "$tmp/out.log"; fail "expected rollback exit 2, got $rc"; }
[ "$(image_now)" = "$old" ] || fail "env should point back at the old digest"
[ "$(cat "$tmp/ups.log")" = "$(printf 'up %s\nup %s' "$new" "$old")" ] || fail "should start new then old"
grep -q 'fake app log' "$tmp/state/failed-update.log" || fail "failed logs not saved"
grep -q "rolled-back $new -> $old" "$tmp/state/update-history.log" || fail "rollback not recorded"
ok "unhealthy update rolls back to the previous image"

# 5. both unhealthy: exit 3 and print the restore command
reset; export FAKE_HEALTHY="none"; run
[ "$rc" = 3 ] && grep -q 'restore.sh /backups/financeapp-preupdate-20261218.tar.gz.age' "$tmp/out.log" || fail "expected exit 3 with restore hint"
ok "failed rollback prints the restore command"

# 6. attestation fails: nothing changes, no backup
reset; export FAKE_ATTEST_FAIL=1; run
[ "$rc" = 1 ] && [ "$(image_now)" = "$old" ] && ! grep -q '^backup' "$tmp/calls.log" && [ ! -f "$tmp/ups.log" ] || fail "bad attestation must abort"
ok "failed attestation aborts before any change"

# 7. backup fails: nothing changes
reset; export FAKE_BACKUP_FAIL=1; run
[ "$rc" = 1 ] && [ "$(image_now)" = "$old" ] && [ ! -f "$tmp/ups.log" ] || fail "failed backup must abort"
ok "failed backup aborts before any change"

# 8. pull fails
reset; export FAKE_PULL_FAIL=1; run
[ "$rc" = 1 ] && [ "$(image_now)" = "$old" ] || fail "failed pull must abort"
ok "failed pull aborts"

# 9. no FINANCEAPP_IMAGE line yet: compose default is the previous image, line gets added
reset; sed -i '/^FINANCEAPP_IMAGE=/d' "$tmp/deploy/.env"; export FAKE_HEALTHY="$new"; run
[ "$rc" = 0 ] && [ "$(image_now)" = "$new" ] && grep -q "updated mayswind/ezbookkeeping:2.2.0@sha256:3ffc7b62ac20ccafa6c09c4cd69ba197e257c0dc0adaa0655a0532264c41f982 -> $new" "$tmp/state/update-history.log" || fail "first update from default image"
ok "first update from the upstream default image"

# 10. UPDATE_VERIFY=none skips gh
reset; UPDATE_VERIFY=none run
[ "$rc" = 0 ] && ! grep -q '^gh ' "$tmp/calls.log" || fail "UPDATE_VERIFY=none should skip gh"
ok "UPDATE_VERIFY=none skips the attestation"

# 11. a running update blocks a second one
reset; mkdir -p "$tmp/state"; exec 8>"$tmp/state/update.lock"; flock -n 8; run; exec 8>&-
[ "$rc" = 1 ] && grep -q 'another update is running' "$tmp/out.log" || fail "lock not honoured"
ok "concurrent runs are refused"

# 12. a manual run loads backup.env (encrypted pre-update backup); the environment still wins
reset; mkdir -p "$tmp/config"
printf '# comment\nBACKUP_AGE_RECIPIENT="age1fromfile"\nUPDATE_HEALTH_TIMEOUT=7\n' > "$tmp/config/backup.env"
run
[ "$rc" = 0 ] && grep -q 'age=age1fromfile' "$tmp/calls.log" || fail "backup.env not loaded"
grep -q -- '--wait-timeout 5 ' "$tmp/calls.log" || fail "environment should win over backup.env"
ok "manual run loads backup.env without overriding the environment"

# 13. update.env overrides backup.env (as in the systemd unit) and single quotes are stripped
reset; mkdir -p "$tmp/config"
printf "BACKUP_AGE_RECIPIENT='age1quoted'\nUPDATE_HEALTH_TIMEOUT=7\n" > "$tmp/config/backup.env"
printf 'UPDATE_HEALTH_TIMEOUT=9\n' > "$tmp/config/update.env"
unset UPDATE_HEALTH_TIMEOUT
run
export UPDATE_HEALTH_TIMEOUT=5
[ "$rc" = 0 ] && grep -q 'age=age1quoted' "$tmp/calls.log" || fail "single quotes should be stripped"
grep -q -- '--wait-timeout 9 ' "$tmp/calls.log" || fail "update.env should override backup.env"
ok "update.env wins over backup.env and single quotes are stripped"

printf '%d passed\n' "$passed"
