#!/usr/bin/env bash
# Tests for offsite.sh and daily.sh with a fake rclone on PATH, fictitious data only.
# The fake keeps the "remote" in a local folder, records every call and can simulate failures.
#
#   scripts/backup/test_offsite.sh

set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/financeapp-offsite-test.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT

if ! command -v age >/dev/null || ! command -v age-keygen >/dev/null; then echo "SKIP age not installed"; exit 0; fi

passed=0
ok() { passed=$((passed + 1)); printf 'PASS %s\n' "$*"; }
fail() { printf 'FAIL %s\n' "$*"; exit 1; }

export BACKUP_DIR="$tmp/backups"
export BACKUP_RCLONE_REMOTE="gdrive:"
export BACKUP_RCLONE_FOLDER="financeapp-backups"
unset BACKUP_AGE_RECIPIENT BACKUP_AGE_RECIPIENTS_FILE BACKUP_AGE_IDENTITY BACKUP_OFFSITE_KEEP
mkdir -p "$BACKUP_DIR"

# --- fake rclone ---------------------------------------------------------------------------
# remote "gdrive:<path>" maps to "$FAKE_RCLONE_DIR/gdrive/<path>".
# FAKE_RCLONE_FAIL=<subcommand> makes that subcommand fail; FAKE_RCLONE_CORRUPT=1 damages uploads.
export FAKE_RCLONE_DIR="$tmp/fake"
mkdir -p "$FAKE_RCLONE_DIR/bin" "$FAKE_RCLONE_DIR/gdrive"
cat > "$FAKE_RCLONE_DIR/bin/rclone" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
f="$FAKE_RCLONE_DIR"
printf '%s\n' "$*" >> "$f/calls.log"
map() { case "$1" in gdrive:*) printf '%s/gdrive/%s\n' "$f" "${1#gdrive:}" ;; *) echo "fake rclone: unknown remote $1" >&2; exit 3 ;; esac; }
sub="$1"; shift
if [ "${FAKE_RCLONE_FAIL:-}" = "$sub" ]; then echo "fake rclone: simulated $sub failure" >&2; exit 1; fi
case "$sub" in
  copy)
    dst="$(map "$2")"; mkdir -p "$dst"; cp "$1" "$dst/"
    if [ "${FAKE_RCLONE_CORRUPT:-0}" = 1 ]; then printf 'x' >> "$dst/$(basename "$1")"; fi ;;
  md5sum)
    p="$(map "$1")"
    if [ -f "$p" ]; then printf '%s  %s\n' "$(md5sum "$p" | cut -d' ' -f1)" "$(basename "$p")"; fi ;;
  lsf)
    [ "$1" = --files-only ] || exit 2
    d="$(map "$2")"; find "$d" -maxdepth 1 -type f -printf '%f\n' | sort ;;
  deletefile)
    p="$(map "$1")"; [ -f "$p" ] || exit 4; rm -f "$p" ;;
  *) echo "fake rclone: unexpected subcommand $sub" >&2; exit 2 ;;
esac
STUB
chmod +x "$FAKE_RCLONE_DIR/bin/rclone"
export PATH="$FAKE_RCLONE_DIR/bin:$PATH"
remote="$FAKE_RCLONE_DIR/gdrive/financeapp-backups"
calls="$FAKE_RCLONE_DIR/calls.log"

age-keygen -o "$tmp/key.txt" 2>/dev/null
recipient="$(age-keygen -y "$tmp/key.txt")"

# An encrypted fictitious archive with a given timestamp.
make_enc() { # <timestamp>
  local plain="$tmp/plain-$1.tar.gz" out="$BACKUP_DIR/financeapp-backup-$1.tar.gz.age"
  printf 'fictitious backup %s\n' "$1" | gzip > "$plain"
  age -r "$recipient" -o "$out" "$plain"
  printf '%s\n' "$out"
}

# --- refuses unencrypted archives ----------------------------------------------------------
plain="$BACKUP_DIR/financeapp-backup-20261201T213000Z.tar.gz"
printf 'fictitious plain archive' | gzip > "$plain"
if "$here/offsite.sh" "$plain" 2>"$tmp/err.log"; then fail "an unencrypted .tar.gz was uploaded"; fi
grep -q 'refusing to upload' "$tmp/err.log" || fail "unexpected message: $(cat "$tmp/err.log")"
ok "refuses an unencrypted .tar.gz"

fake_age="$BACKUP_DIR/financeapp-backup-20261202T213000Z.tar.gz.age"
cp "$plain" "$fake_age"
if "$here/offsite.sh" "$fake_age" 2>"$tmp/err.log"; then fail "a plain archive renamed to .age was uploaded"; fi
grep -q 'not encrypted' "$tmp/err.log" || fail "unexpected message: $(cat "$tmp/err.log")"
ok "refuses a plain archive renamed to .age"
[ ! -s "$calls" ] || fail "rclone was called for a refused archive: $(cat "$calls")"
ok "rclone never called for refused archives"
rm -f "$plain" "$fake_age"

# --- uploads and verifies ------------------------------------------------------------------
a1="$(make_enc 20261203T213000Z)"
out="$("$here/offsite.sh" "$a1" 2>"$tmp/log.txt")"
[ "$out" = "gdrive:financeapp-backups/$(basename "$a1")" ] || fail "unexpected output: $out"
cmp -s "$a1" "$remote/$(basename "$a1")" || fail "remote copy differs from the local archive"
ok "uploads the encrypted archive with rclone copy"
grep -qx "copy $a1 gdrive:financeapp-backups" "$calls" || fail "rclone copy not called as expected: $(cat "$calls")"
grep -qx "md5sum gdrive:financeapp-backups/$(basename "$a1")" "$calls" || fail "upload not verified"
grep -q 'verified' "$tmp/log.txt" || fail "no verification log line"
ok "verifies the upload by MD5 and logs it"

# --- default archive: newest encrypted one in BACKUP_DIR -----------------------------------
a2="$(make_enc 20261204T213000Z)"
printf 'fictitious plain archive' | gzip > "$BACKUP_DIR/financeapp-backup-20261205T213000Z.tar.gz"
: > "$calls"
"$here/offsite.sh" >/dev/null 2>&1
grep -qx "copy $a2 gdrive:financeapp-backups" "$calls" || fail "without argument it did not pick the newest .age: $(cat "$calls")"
ok "without argument uploads the newest encrypted archive, ignoring plain ones"

# --- verification failure ------------------------------------------------------------------
a3="$(make_enc 20261206T213000Z)"
if FAKE_RCLONE_CORRUPT=1 "$here/offsite.sh" "$a3" 2>"$tmp/err.log"; then fail "a corrupted upload passed"; fi
grep -q 'verification failed' "$tmp/err.log" || fail "unexpected message: $(cat "$tmp/err.log")"
ok "corrupted upload exits non-zero (verification failed)"

# --- rclone failures propagate -------------------------------------------------------------
for sub in copy md5sum lsf deletefile; do
  # deletefile only runs when there is something to rotate
  if FAKE_RCLONE_FAIL="$sub" BACKUP_OFFSITE_KEEP=1 "$here/offsite.sh" "$a3" 2>"$tmp/err.log"; then
    fail "rclone $sub failure did not make offsite.sh fail"
  fi
  grep -q 'ERROR' "$tmp/err.log" || fail "no ERROR line on rclone $sub failure"
done
ok "rclone copy, md5sum, lsf and deletefile failures exit non-zero with an ERROR line"

# --- rotation keeps N and never touches other files ----------------------------------------
rm -rf "$remote"; mkdir -p "$remote"
for d in 01 02 03 04 05 06 07 08; do
  printf 'old fictitious %s' "$d" > "$remote/financeapp-backup-202611${d}T213000Z.tar.gz.age"
done
others=(notes.txt financeapp-backup-20261101T213000Z.tar.gz financeapp-backup-manual.tar.gz.age
  other-backup-20261101T213000Z.tar.gz.age financeapp-backup-20261101T213000Z.tar.gz.age.bak)
for o in "${others[@]}"; do printf 'keep me' > "$remote/$o"; done
a4="$(make_enc 20261210T213000Z)"
BACKUP_OFFSITE_KEEP=3 "$here/offsite.sh" "$a4" >/dev/null 2>&1
kept="$(find "$remote" -maxdepth 1 -name 'financeapp-backup-*T*Z.tar.gz.age' -printf '%f\n' | sort | tr '\n' ' ')"
[ "$kept" = "financeapp-backup-20261107T213000Z.tar.gz.age financeapp-backup-20261108T213000Z.tar.gz.age $(basename "$a4") " ] \
  || fail "rotation kept: $kept"
ok "rotation keeps the newest 3 remote backups"
for o in "${others[@]}"; do [ -f "$remote/$o" ] || fail "rotation deleted $o"; done
ok "rotation never touches files outside the naming pattern"

# --- default keep is 30 --------------------------------------------------------------------
rm -rf "$remote"; mkdir -p "$remote"
for d in $(seq -w 1 31); do printf 'old' > "$remote/financeapp-backup-202610${d}T213000Z.tar.gz.age"; done
"$here/offsite.sh" "$a4" >/dev/null 2>&1
[ "$(find "$remote" -maxdepth 1 -type f | wc -l)" = 30 ] || fail "default rotation did not keep 30"
ok "default rotation keeps 30 remote copies"

# --- daily.sh: backup then offsite ---------------------------------------------------------
app="$tmp/app"
mkdir -p "$app/data" "$app/storage" "$app/conf"
python3 -I -c 'import sqlite3,sys; c=sqlite3.connect(sys.argv[1]); c.execute("CREATE TABLE t (v INTEGER)"); c.execute("INSERT INTO t VALUES (12345)"); c.commit()' "$app/data/ezbookkeeping.db"
export BACKUP_MODE=local BACKUP_APP_DIR="$app"
if "$here/daily.sh" 2>"$tmp/err.log"; then fail "daily.sh ran without an age recipient"; fi
grep -q 'BACKUP_AGE_RECIPIENT' "$tmp/err.log" || fail "unexpected message: $(cat "$tmp/err.log")"
ok "daily.sh refuses to run without encryption"

rm -rf "$remote"; : > "$calls"
BACKUP_AGE_RECIPIENT="$recipient" "$here/daily.sh" 2>/dev/null
uploaded="$(find "$remote" -maxdepth 1 -name 'financeapp-backup-*.tar.gz.age' | wc -l)"
[ "$uploaded" = 1 ] || fail "daily.sh uploaded $uploaded archives"
ok "daily.sh creates an encrypted backup and uploads it"

if FAKE_RCLONE_FAIL=copy BACKUP_AGE_RECIPIENT="$recipient" "$here/daily.sh" 2>/dev/null; then
  fail "daily.sh succeeded although the upload failed"
fi
ok "daily.sh exits non-zero when the upload fails"

echo "all $passed checks passed"
