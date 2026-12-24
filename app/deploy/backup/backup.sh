#!/bin/sh
# Writes an encrypted dump. The server only holds the public key, so a stolen server can't read old backups.
set -eu
: "${BACKUP_RECIPIENT:?age public key}"
name="fynance-$(date -u +%Y%m%dT%H%M%SZ).dump.age"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
pg_dump --format=custom --no-owner --no-privileges --file="$work/dump"
pg_restore --list "$work/dump" >/dev/null
age --encrypt --recipient "$BACKUP_RECIPIENT" --output "/backups/.$name" "$work/dump"
mv "/backups/.$name" "/backups/$name"
if [ -n "${BACKUP_REMOTE:-}" ]; then
    rclone copyto "/backups/$name" "$BACKUP_REMOTE/$name"
fi
find /backups -name 'fynance-*.dump.age' -mtime +"${BACKUP_DAYS:-30}" -delete
echo "backup ok: $name ($(wc -c < "/backups/$name") bytes)"
