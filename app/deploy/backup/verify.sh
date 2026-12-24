#!/bin/sh
# Prints the fingerprint of a database and fails when the journal doesn't add up.
set -eu
psql -d "${1:-$PGDATABASE}" -v ON_ERROR_STOP=1 -At -f /usr/local/bin/verify.sql
