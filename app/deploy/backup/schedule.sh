#!/bin/sh
# Backs up on start and then once a day at BACKUP_HOUR (UTC).
set -u
while true; do
    backup.sh || echo "backup FAILED" >&2
    now=$(date -u +%s)
    next=$(( now / 86400 * 86400 + ${BACKUP_HOUR:-9} * 3600 ))
    [ "$next" -le "$now" ] && next=$(( next + 86400 ))
    sleep $(( next - now ))
done
