#!/bin/sh
# usage: restore.sh backup.dump.age identity.txt new_database
# Always restores into a new database and prints its fingerprint. It never touches the current one.
set -eu
file=$1 identity=$2 target=$3
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
age --decrypt --identity "$identity" --output "$work/dump" "$file"
createdb "$target"
pg_restore --exit-on-error --no-owner --dbname="$target" "$work/dump"
if [ "$(psql -Atc "select count(*) from pg_roles where rolname = 'fynance_app'")" = 1 ]; then
    psql -qd "$target" -v ON_ERROR_STOP=1 -c "grant usage on schema public to fynance_app;
        grant select, insert, update, delete on all tables in schema public to fynance_app;
        grant usage, select on all sequences in schema public to fynance_app;
        alter default privileges in schema public grant select, insert, update, delete on tables to fynance_app;
        alter default privileges in schema public grant usage, select on sequences to fynance_app;"
fi
verify.sh "$target"
