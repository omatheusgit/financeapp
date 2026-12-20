#!/usr/bin/env bash
# Daily job: create an encrypted backup, then copy it off the machine.
#
#   scripts/backup/daily.sh
#
# Runs backup.sh and passes the archive it printed to offsite.sh. Encryption is required here because
# the archive leaves the notebook: set BACKUP_AGE_RECIPIENT or BACKUP_AGE_RECIPIENTS_FILE. Used by the
# systemd unit in deploy/systemd/. Exits non-zero if either step fails. See docs/runbooks/backup.md.

# shellcheck source=lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# Any failure below alerts through scripts/monitor/notify.sh (no-op if missing) and keeps the exit code.
trap 'rc=$?; if [ "$rc" -ne 0 ]; then notify_failure "financeapp: backup failed" "daily.sh exited with code $rc; see journalctl --user -u financeapp-backup"; fi' EXIT

[ -n "$BACKUP_AGE_RECIPIENT$BACKUP_AGE_RECIPIENTS_FILE" ] \
  || die "set BACKUP_AGE_RECIPIENT (or BACKUP_AGE_RECIPIENTS_FILE): the daily backup is copied off the machine and must be encrypted"

log "daily: backup"
archive="$("$BACKUP_SCRIPT_DIR/backup.sh")" || die "daily: backup failed, nothing uploaded"
log "daily: offsite copy of $archive"
"$BACKUP_SCRIPT_DIR/offsite.sh" "$archive" > /dev/null || die "daily: offsite copy failed (the local backup $archive is kept)"
log "daily: done"
