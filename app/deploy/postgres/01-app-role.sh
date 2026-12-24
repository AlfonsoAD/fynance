#!/bin/sh
# The app reads and writes rows but can't change tables, disable triggers, or truncate the journal.
set -eu
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v password="$APP_DB_PASSWORD" <<'SQL'
create role fynance_app login password :'password';
grant usage on schema public to fynance_app;
alter default privileges in schema public grant select, insert, update, delete on tables to fynance_app;
alter default privileges in schema public grant usage, select on sequences to fynance_app;
SQL
