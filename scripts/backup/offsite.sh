#!/usr/bin/env bash
# Copy one age-encrypted backup archive to an rclone remote (Google Drive by default), verify it and
# rotate the remote copies.
#
#   scripts/backup/offsite.sh [ARCHIVE]
#
# ARCHIVE defaults to the newest encrypted archive in BACKUP_DIR. Only files named
# BACKUP_PREFIX-<timestamp>.tar.gz.age that start with an age header are uploaded: an unencrypted archive
# holds deploy/.env and real data and is refused. After the upload the remote MD5 must match the local
# one. Then only the newest BACKUP_OFFSITE_KEEP remote files that match the backup naming pattern are
# kept; any other file in the remote folder is never touched. Exits non-zero on any failure.
# See docs/runbooks/backup.md, section "Google Drive".

# shellcheck source=lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# rclone remote (as created by `rclone config`) and folder inside it.
BACKUP_RCLONE_REMOTE="${BACKUP_RCLONE_REMOTE:-gdrive:}"
BACKUP_RCLONE_FOLDER="${BACKUP_RCLONE_FOLDER:-financeapp-backups}"
# How many remote copies to keep (0 disables remote rotation).
BACKUP_OFFSITE_KEEP="${BACKUP_OFFSITE_KEEP:-30}"

case "$BACKUP_OFFSITE_KEEP" in ''|*[!0-9]*) die "BACKUP_OFFSITE_KEEP must be a number" ;; esac
[ "$#" -le 1 ] || die "usage: offsite.sh [ARCHIVE]"
require_cmd rclone md5sum

# Names this script uploads and is allowed to delete: <prefix>-YYYYMMDDTHHMMSSZ.tar.gz.age
name_pattern="^${BACKUP_PREFIX//./\\.}-[0-9]{8}T[0-9]{6}Z\\.tar\\.gz\\.age\$"

if [ "$#" -eq 1 ]; then
  archive="$1"
else
  [ -d "$BACKUP_DIR" ] || die "backup folder not found: $BACKUP_DIR"
  latest="$(find "$BACKUP_DIR" -maxdepth 1 -type f -name "$BACKUP_PREFIX-*.tar.gz.age" -printf '%f\n' \
    | grep -E "$name_pattern" | sort -r | head -n 1 || true)"
  [ -n "$latest" ] || die "no encrypted archive ($BACKUP_PREFIX-*.tar.gz.age) in $BACKUP_DIR"
  archive="$BACKUP_DIR/$latest"
fi

[ -f "$archive" ] || die "archive not found: $archive"
name="$(basename "$archive")"
[[ "$name" =~ $name_pattern ]] \
  || die "refusing to upload $name: only encrypted archives named $BACKUP_PREFIX-<timestamp>.tar.gz.age are sent off the machine (set BACKUP_AGE_RECIPIENT)"
header="$(head -c 64 "$archive" | head -n 1 | tr -d '\0')"
case "$header" in
  age-encryption.org/v1|"-----BEGIN AGE ENCRYPTED FILE-----") ;;
  *) die "refusing to upload $name: the file does not start with an age header, so it is not encrypted" ;;
esac

case "$BACKUP_RCLONE_REMOTE" in
  *:|*/) dest="$BACKUP_RCLONE_REMOTE$BACKUP_RCLONE_FOLDER" ;;
  *) dest="$BACKUP_RCLONE_REMOTE/$BACKUP_RCLONE_FOLDER" ;;
esac

log "offsite: uploading $name to $dest"
rclone copy "$archive" "$dest" || die "rclone copy to $dest failed"

local_md5="$(md5sum "$archive" | cut -d' ' -f1)"
remote_md5="$(rclone md5sum "$dest/$name" | awk -v n="$name" '$2 == n { print $1 }')" \
  || die "could not read the MD5 of $dest/$name"
[ -n "$remote_md5" ] || die "verification failed: $dest/$name not found on the remote after the upload"
[ "$remote_md5" = "$local_md5" ] \
  || die "verification failed: remote MD5 $remote_md5 differs from local $local_md5 for $name"
log "offsite: verified $dest/$name (md5 $local_md5)"

# Remote rotation: keep the newest BACKUP_OFFSITE_KEEP files that match the backup naming pattern.
if [ "$BACKUP_OFFSITE_KEEP" -gt 0 ]; then
  listing="$(rclone lsf --files-only "$dest")" || die "could not list $dest for rotation"
  old_files="$(printf '%s\n' "$listing" | grep -E "$name_pattern" | sort -r | tail -n +"$((BACKUP_OFFSITE_KEEP + 1))" || true)"
  if [ -n "$old_files" ]; then
    while read -r old; do
      [ "$old" = "$name" ] && continue  # never delete what was just uploaded
      log "offsite rotation: removing $dest/$old"
      rclone deletefile "$dest/$old" || die "rclone deletefile $dest/$old failed"
    done <<< "$old_files"
  fi
  log "offsite: remote holds $(printf '%s\n' "$listing" | grep -cE "$name_pattern" || true) backup(s) before rotation, keeping at most $BACKUP_OFFSITE_KEEP"
fi

log "offsite: done"
printf '%s\n' "$dest/$name"
