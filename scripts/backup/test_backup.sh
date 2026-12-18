#!/usr/bin/env bash
# Round-trip test for backup.sh and restore.sh in local (SQLite) mode, with fictitious data only.
# Everything happens in a temporary folder that is removed at the end.
#
#   scripts/backup/test_backup.sh

set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/financeapp-backup-test.XXXXXX")"
fake_pid=""
cleanup() {
  if [ -n "$fake_pid" ]; then kill "$fake_pid" 2>/dev/null || true; fi
  rm -rf "$tmp"
}
trap cleanup EXIT

export BACKUP_MODE=local
export BACKUP_APP_DIR="$tmp/app"
export BACKUP_DIR="$tmp/backups"
export BACKUP_KEEP=14
unset BACKUP_AGE_RECIPIENT BACKUP_AGE_RECIPIENTS_FILE BACKUP_AGE_IDENTITY

passed=0
ok() { passed=$((passed + 1)); printf 'PASS %s\n' "$*"; }
fail() { printf 'FAIL %s\n' "$*"; exit 1; }

db="$BACKUP_APP_DIR/data/ezbookkeeping.db"

# Deterministic content of the database: schema and every row, in order.
db_dump() {
  python3 -I - "$1" <<'PY'
import sqlite3, sys
con = sqlite3.connect(sys.argv[1])
for line in con.iterdump():
    print(line)
PY
}
storage_sum() { (cd "$BACKUP_APP_DIR/storage" && find . -type f -print0 | sort -z | xargs -0 sha256sum); }

# --- fictitious instance ------------------------------------------------------------------
mkdir -p "$BACKUP_APP_DIR/data" "$BACKUP_APP_DIR/storage/avatar" "$BACKUP_APP_DIR/storage/custom_icon" "$BACKUP_APP_DIR/conf"
python3 -I - "$db" <<'PY'
import sqlite3, sys
con = sqlite3.connect(sys.argv[1])
con.execute("PRAGMA journal_mode=WAL")  # same journal mode a live server leaves behind
con.executescript("""
CREATE TABLE account (account_id INTEGER PRIMARY KEY, name TEXT NOT NULL, balance INTEGER NOT NULL);
CREATE TABLE "transaction" (transaction_id INTEGER PRIMARY KEY, account_id INTEGER NOT NULL,
  amount INTEGER NOT NULL, comment TEXT);
INSERT INTO account VALUES (1, 'Conta Corrente Teste', 243007), (2, 'Cartao Ficticio', -40132);
""")
con.executemany('INSERT INTO "transaction" VALUES (?, ?, ?, ?)',
                [(i, 1 + i % 2, -(i * 137), f"lancamento ficticio {i}") for i in range(1, 501)])
con.commit()
PY
printf 'fake-png-bytes-1' > "$BACKUP_APP_DIR/storage/avatar/1.png"
printf 'fake-icon-bytes-2' > "$BACKUP_APP_DIR/storage/custom_icon/banco.svg"
printf '[database]\ntype = sqlite3\ndb_path = data/ezbookkeeping.db\n' > "$BACKUP_APP_DIR/conf/ezbookkeeping.ini"

before_db="$(db_dump "$db")"
before_storage="$(storage_sum)"
echo "fictitious database: $(printf '%s\n' "$before_db" | grep -c '^INSERT') rows"

# --- backup ---------------------------------------------------------------------------------
archive="$("$here/backup.sh")"
[ -f "$archive" ] || fail "backup archive not created"
ok "backup created $(basename "$archive")"
[ "$(stat -c %a "$archive")" = 600 ] || fail "archive permissions are $(stat -c %a "$archive")"
ok "archive is private (600)"
tar -tzf "$archive" > "$tmp/list.txt"
grep -q '/db/ezbookkeeping.db$' "$tmp/list.txt" || fail "database missing from archive"
grep -q '/files/storage/avatar/1.png$' "$tmp/list.txt" || fail "storage missing from archive"
grep -q '/config/ezbookkeeping.ini$' "$tmp/list.txt" || fail "config missing from archive"
ok "archive holds database, storage and config"

# --- disaster: database deleted, storage damaged -------------------------------------------
rm -f "$db" "$db-wal" "$db-shm"
rm -f "$BACKUP_APP_DIR/storage/avatar/1.png"
printf 'garbage' > "$BACKUP_APP_DIR/storage/custom_icon/banco.svg"

# --- restore is refused while a server runs -------------------------------------------------
bash -c 'exec -a "/opt/financeapp/ezbookkeeping server run" sleep 60' &
fake_pid=$!
sleep 0.5
if "$here/restore.sh" "$archive" 2>"$tmp/refused.log"; then fail "restore ran while a server was running"; fi
grep -q 'server is running' "$tmp/refused.log" || fail "unexpected refusal message: $(cat "$tmp/refused.log")"
ok "restore refused while the server runs"
kill "$fake_pid"; wait "$fake_pid" 2>/dev/null || true; fake_pid=""

# --- restore --------------------------------------------------------------------------------
"$here/restore.sh" "$archive"
[ "$(db_dump "$db")" = "$before_db" ] || fail "restored database differs"
ok "restored database matches the original"
[ "$(storage_sum)" = "$before_storage" ] || fail "restored storage differs"
ok "restored storage matches the original"
ls "$BACKUP_DIR/pre-restore/"financeapp-prerestore-*.tar.gz >/dev/null 2>&1 || fail "no pre-restore copy"
tar -tzf "$BACKUP_DIR/pre-restore/"financeapp-prerestore-*.tar.gz > "$tmp/pre.txt"
grep -q 'custom_icon/banco.svg$' "$tmp/pre.txt" \
  || fail "pre-restore copy misses the current storage"
ok "current data was saved before the restore"

# --- --force restores while a server runs -------------------------------------------------
rm -rf "$BACKUP_DIR/pre-restore"
bash -c 'exec -a "/opt/financeapp/ezbookkeeping server run" sleep 60' &
fake_pid=$!
sleep 0.5
"$here/restore.sh" --force "$archive" 2>/dev/null
kill "$fake_pid"; wait "$fake_pid" 2>/dev/null || true; fake_pid=""
[ "$(db_dump "$db")" = "$before_db" ] || fail "database differs after --force restore"
ok "--force restore works while a server runs"

# --- damaged archive is rejected ------------------------------------------------------------
cp "$archive" "$tmp/damaged.tar.gz"
printf 'xxxxxxxx' | dd of="$tmp/damaged.tar.gz" bs=1 seek=200 conv=notrunc 2>/dev/null
if "$here/restore.sh" "$tmp/damaged.tar.gz" 2>/dev/null; then fail "damaged archive was restored"; fi
[ "$(db_dump "$db")" = "$before_db" ] || fail "damaged archive changed the database"
ok "damaged archive rejected, data untouched"

# --- a database that is not SQLite makes the backup fail ------------------------------------
cp "$db" "$tmp/good.db"
printf 'this is not a database' > "$db"
if BACKUP_DIR="$tmp/bad-backups" "$here/backup.sh" >/dev/null 2>&1; then fail "backup succeeded on a broken database"; fi
ok "backup exits non-zero on a broken database"
cp "$tmp/good.db" "$db"

# --- missing database makes the backup fail ------------------------------------------------
if BACKUP_SQLITE_PATH=data/missing.db "$here/backup.sh" >/dev/null 2>&1; then fail "backup succeeded without a database"; fi
ok "backup exits non-zero when the database is missing"

# --- backup folder inside the repository is refused ---------------------------------------
if BACKUP_DIR="$here/../../backups-test-should-not-exist" "$here/backup.sh" >/dev/null 2>&1; then
  rm -rf "$here/../../backups-test-should-not-exist"
  fail "backup was written inside the repository"
fi
rm -rf "$here/../../backups-test-should-not-exist"
ok "backup folder inside the repository refused"

# --- rotation keeps the newest N ----------------------------------------------------------
rm -f "$BACKUP_DIR"/financeapp-backup-*
for _ in 1 2 3 4; do BACKUP_KEEP=2 "$here/backup.sh" >/dev/null 2>&1; sleep 1.1; done
count="$(find "$BACKUP_DIR" -maxdepth 1 -name 'financeapp-backup-*.tar.gz' | wc -l)"
[ "$count" = 2 ] || fail "rotation kept $count archives instead of 2"
ok "rotation keeps the newest 2 archives"

# --- age encryption round trip ------------------------------------------------------------
if command -v age >/dev/null && command -v age-keygen >/dev/null; then
  age-keygen -o "$tmp/key.txt" 2>/dev/null
  recipient="$(age-keygen -y "$tmp/key.txt")"
  enc="$(BACKUP_AGE_RECIPIENT="$recipient" "$here/backup.sh" 2>/dev/null)"
  case "$enc" in *.tar.gz.age) ;; *) fail "encrypted archive has the wrong name: $enc" ;; esac
  if tar -tzf "$enc" >/dev/null 2>&1; then fail "encrypted archive is readable without the key"; fi
  if "$here/restore.sh" "$enc" 2>/dev/null; then fail "encrypted archive restored without a key"; fi
  rm -f "$db"
  BACKUP_AGE_IDENTITY="$tmp/key.txt" "$here/restore.sh" "$enc" 2>/dev/null
  [ "$(db_dump "$db")" = "$before_db" ] || fail "database differs after encrypted round trip"
  ok "age-encrypted backup and restore"
else
  echo "SKIP age not installed"
fi

# --- compose mode plumbing, with a docker stub --------------------------------------------
# No Docker daemon is needed: the stub stands in for "docker compose" and keeps the "volumes" and
# the "PostgreSQL dump" in plain folders. This checks the script logic, not PostgreSQL itself.
stub="$tmp/stub"
mkdir -p "$stub/bin" "$stub/vol/data" "$stub/vol/storage/avatar"
cat > "$stub/bin/docker" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
s="$DOCKER_STUB_DIR"
[ "$1" = compose ] || exit 1
shift 5  # compose -f FILE --env-file FILE
sub="$1"; shift
case "$sub" in
  ps) svc="${*: -1}"; if [ -f "$s/running_$svc" ]; then echo "id-$svc"; fi ;;
  stop) rm -f "$s/running_$1" ;;
  up) touch "$s/running_${*: -1}" ;;
  exec)
    shift 2  # -T SERVICE
    case "$*" in
      *pg_dump*) cat "$s/db.dump" ;;
      "pg_restore --list") cat > /dev/null; echo "; archive"; echo "1; 2 TABLE public account" ;;
      *"DROP SCHEMA public CASCADE"*"pg_restore --no-owner -f -"*"psql"*"ON_ERROR_STOP=1"*"--single-transaction"*) cat > "$s/db.dump" ;;
      *) exit 1 ;;
    esac ;;
  run)
    while [ "$1" != --entrypoint ]; do shift; done
    ep="$2"; shift 3  # --entrypoint EP SERVICE
    args=(); for a in "$@"; do [ "$a" = /ezbookkeeping ] && a="$s/vol"; args+=("$a"); done
    exec "$ep" "${args[@]}" ;;
  *) exit 1 ;;
esac
STUB
chmod +x "$stub/bin/docker"
printf 'POSTGRES_PASSWORD=fake\n' > "$stub/.env"
printf 'services: {}\n' > "$stub/compose.yaml"
printf 'PGDMP-fictitious-dump-v1' > "$stub/db.dump"
printf 'fake-avatar' > "$stub/vol/storage/avatar/7.png"
touch "$stub/running_db" "$stub/running_app"

(
  export PATH="$stub/bin:$PATH" DOCKER_STUB_DIR="$stub" BACKUP_MODE=compose \
    BACKUP_COMPOSE_FILE="$stub/compose.yaml" BACKUP_ENV_FILE="$stub/.env" BACKUP_DIR="$tmp/compose-backups"
  carchive="$("$here/backup.sh" 2>/dev/null)"
  tar -tzf "$carchive" > "$tmp/clist.txt"
  for f in db/postgres.dump files/storage/avatar/7.png config/deploy.env config/compose.yaml; do
    grep -q "/$f\$" "$tmp/clist.txt" || fail "compose archive misses $f"
  done
  ok "compose backup holds dump, storage and config"

  printf 'PGDMP-damaged' > "$stub/db.dump"
  rm -rf "$stub/vol/storage/avatar"
  if "$here/restore.sh" "$carchive" 2>/dev/null; then fail "compose restore ran while the app was running"; fi
  ok "compose restore refused while the app runs"

  "$here/restore.sh" --force "$carchive" 2>/dev/null
  [ "$(cat "$stub/db.dump")" = "PGDMP-fictitious-dump-v1" ] || fail "compose restore did not feed the dump to pg_restore"
  [ "$(cat "$stub/vol/storage/avatar/7.png")" = fake-avatar ] || fail "compose restore did not restore storage"
  [ -f "$stub/running_app" ] || fail "app was not started again after the restore"
  ls "$tmp/compose-backups/pre-restore/"financeapp-prerestore-*.tar.gz >/dev/null || fail "no compose pre-restore copy"
  ok "compose --force restore: dump, storage, pre-restore copy, app restarted"
) || exit 1
passed=$((passed + 3))

echo "all $passed checks passed"
