#!/usr/bin/env bash
# Create one timestamped backup archive of the financeapp instance.
#
#   scripts/backup/backup.sh
#
# Contents: a consistent database snapshot (pg_dump in compose mode, SQLite online backup in local mode),
# the storage folder (uploaded pictures, custom icons) and the config. The archive is written to
# BACKUP_DIR (default ~/financeapp-backups), optionally encrypted with age, and only the newest
# BACKUP_KEEP archives are kept. Exits non-zero on any failure. See docs/runbooks/backup.md.

# shellcheck source=lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# Internal: restore.sh sets this for the pre-restore copy, where the database may be missing.
BACKUP_ALLOW_MISSING_DB="${BACKUP_ALLOW_MISSING_DB:-0}"

check_mode
case "$BACKUP_KEEP" in ''|*[!0-9]*) die "BACKUP_KEEP must be a number" ;; esac
require_cmd tar gzip sha256sum
if [ -n "$BACKUP_AGE_RECIPIENT$BACKUP_AGE_RECIPIENTS_FILE" ]; then require_cmd age; fi
check_backup_dir_outside_repo

timestamp="$(date -u '+%Y%m%dT%H%M%SZ')"
name="$BACKUP_PREFIX-$timestamp"
work="$(mktemp -d "${TMPDIR:-/tmp}/financeapp-backup.XXXXXX")"
trap 'rm -rf "$work"' EXIT
stage="$work/$name"
mkdir -p "$stage/db" "$stage/files" "$stage/config"

db_kind=none

backup_local() {
  local db storage config result
  db="$(abs_path "$BACKUP_SQLITE_PATH")"
  storage="$(abs_path "$BACKUP_STORAGE_DIR")"
  config="$(abs_path "$BACKUP_CONFIG_FILE")"

  if [ -f "$db" ]; then
    log "SQLite snapshot of $db"
    sqlite_snapshot "$db" "$stage/db/ezbookkeeping.db" || die "SQLite snapshot failed"
    result="$(sqlite_integrity_check "$stage/db/ezbookkeeping.db")" || die "integrity_check failed on the snapshot: $result"
    log "integrity_check: $result"
    db_kind=sqlite
  elif [ "$BACKUP_ALLOW_MISSING_DB" = 1 ]; then
    log "no database at $db, skipping"
  else
    die "database not found: $db (set BACKUP_SQLITE_PATH or BACKUP_APP_DIR)"
  fi

  if [ -d "$storage" ]; then
    log "copying storage $storage"
    mkdir -p "$stage/files/storage"
    tar -C "$storage" -cf - . | tar -C "$stage/files/storage" -xf -
  else
    log "no storage folder at $storage, skipping"
  fi

  if [ -f "$config" ]; then
    cp "$config" "$stage/config/ezbookkeeping.ini"
  else
    log "no config file at $config, skipping"
  fi
}

backup_compose() {
  local running
  running="$(compose ps --status running -q "$BACKUP_DB_SERVICE" 2>/dev/null || true)"
  if [ -n "$running" ]; then
    log "pg_dump of service $BACKUP_DB_SERVICE"
    # shellcheck disable=SC2016  # expanded inside the container
    compose exec -T "$BACKUP_DB_SERVICE" sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' \
      > "$stage/db/postgres.dump" || die "pg_dump failed"
    [ -s "$stage/db/postgres.dump" ] || die "pg_dump produced an empty file"
    # A custom-format dump that pg_restore can list is complete and readable.
    compose exec -T "$BACKUP_DB_SERVICE" pg_restore --list < "$stage/db/postgres.dump" > "$work/toc.txt" \
      || die "pg_restore --list failed: the dump is not readable"
    log "dump verified: $(grep -vc '^;' "$work/toc.txt") TOC entries"
    db_kind=postgres
  elif [ "$BACKUP_ALLOW_MISSING_DB" = 1 ]; then
    log "service $BACKUP_DB_SERVICE is not running, skipping database"
  else
    die "service $BACKUP_DB_SERVICE is not running; start the stack first"
  fi

  # Read the app volumes through a throwaway container: works whether the app runs or not.
  log "copying data and storage from the $BACKUP_APP_SERVICE volumes"
  compose run --rm --no-deps -T --entrypoint tar "$BACKUP_APP_SERVICE" \
    -C "$BACKUP_CONTAINER_ROOT" -cf - data storage > "$work/files.tar" || die "could not read app volumes"
  tar -C "$stage/files" -xf "$work/files.tar"

  cp "$BACKUP_ENV_FILE" "$stage/config/deploy.env"
  cp "$BACKUP_COMPOSE_FILE" "$stage/config/compose.yaml"
}

if [ "$BACKUP_MODE" = local ]; then backup_local; else backup_compose; fi

cat > "$stage/MANIFEST" <<EOF
format=$ARCHIVE_FORMAT_VERSION
created=$timestamp
mode=$BACKUP_MODE
db=$db_kind
host=$(hostname 2>/dev/null || echo unknown)
git_commit=$(git -C "$BACKUP_REPO_DIR" rev-parse --short HEAD 2>/dev/null || echo unknown)
EOF
(cd "$stage" && find . -type f -print0 | sort -z | xargs -0 -r sha256sum) > "$work/SHA256SUMS"
mv "$work/SHA256SUMS" "$stage/SHA256SUMS"

archive="$BACKUP_DIR/$name.tar.gz"
tar -C "$work" -czf "$work/out.tar.gz" "$name"
tar -tzf "$work/out.tar.gz" > /dev/null || die "archive verification failed"

if [ -n "$BACKUP_AGE_RECIPIENT$BACKUP_AGE_RECIPIENTS_FILE" ]; then
  age_args=()
  if [ -n "$BACKUP_AGE_RECIPIENT" ]; then age_args+=(-r "$BACKUP_AGE_RECIPIENT"); fi
  if [ -n "$BACKUP_AGE_RECIPIENTS_FILE" ]; then age_args+=(-R "$BACKUP_AGE_RECIPIENTS_FILE"); fi
  age "${age_args[@]}" -o "$work/out.tar.gz.age" "$work/out.tar.gz" || die "age encryption failed"
  archive="$archive.age"
  mv "$work/out.tar.gz.age" "$archive.partial"
else
  mv "$work/out.tar.gz" "$archive.partial"
fi
chmod 600 "$archive.partial"
mv "$archive.partial" "$archive"
log "backup written: $archive ($(du -h "$archive" | cut -f1))"

# Rotation: keep the newest BACKUP_KEEP archives with this prefix (0 disables rotation).
if [ "$BACKUP_KEEP" -gt 0 ]; then
  find "$BACKUP_DIR" -maxdepth 1 -type f \( -name "$BACKUP_PREFIX-*.tar.gz" -o -name "$BACKUP_PREFIX-*.tar.gz.age" \) \
    -printf '%f\n' | sort -r | tail -n +"$((BACKUP_KEEP + 1))" | while read -r old; do
      log "rotation: removing $old"
      rm -f -- "$BACKUP_DIR/$old"
    done
fi

printf '%s\n' "$archive"
