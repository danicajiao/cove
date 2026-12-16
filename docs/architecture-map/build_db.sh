#!/usr/bin/env bash
# Builds a throwaway database from every service's migrations and the demo data
# in seeds/ (no real data), dumps its schema, foreign keys, row counts and sample rows as JSON, then
# drops it. The JSON is {"started": <database time before the data went in>, "tables": [...]}. Never reads staging or production data.
#
#   ./build_db.sh <repo-root> <out.json>
#
# PSQL is the command that runs psql as a superuser (CREATE DATABASE and the
# postgis/ltree extensions need one). By default it execs into the staging
# CNPG pod; for a local Postgres with PostGIS, set PSQL=psql and the usual
# PGHOST/PGPORT/PGUSER variables.
set -euo pipefail
root=$1 out=$2
DB=${DB:-cove_arch_map_tmp}
PSQL=${PSQL:-kubectl -n cove-staging exec -i cove-db-1 -c postgres -- psql}
here=$(cd "$(dirname "$0")" && pwd)
q() { $PSQL -v ON_ERROR_STOP=1 "$@"; }
trap 'q -q -c "DROP DATABASE IF EXISTS $DB" >/dev/null' EXIT

q -q -c "DROP DATABASE IF EXISTS $DB"
for r in app cove_catalog cove_directory cove_user; do
  q -q -c "DO \$\$BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname='$r') THEN CREATE ROLE $r; END IF; END\$\$"
done
q -q -c "CREATE DATABASE $DB OWNER app"
q -q -d "$DB" -c "CREATE EXTENSION IF NOT EXISTS postgis; CREATE EXTENSION IF NOT EXISTS ltree;"
# The database clock before any data goes in: generate.rb hides timestamps from
# this build (now() defaults) so a rebuild writes the same map.
started=$(q -qAt -d "$DB" -c "SELECT now()")

apply() {
  for f in "$@"; do
    { echo "SET ROLE app;"; cat "$f"; } | q -q -1 -d "$DB" >/dev/null 2>&1 || { echo "migration failed: $f" >&2; exit 1; }
  done
}
# Migrate in the order in scripts/migration-order, the same as
# scripts/migrate-fresh.sh: "<service> <version>" applies that service's files
# up to the version, "<service> up" applies the rest.
# The version each service is at so far, as "service=version" words.
reached=""
at() { local w; for w in $reached; do [ "${w%%=*}" = "$1" ] && { echo "${w#*=}"; return; }; done; echo 0; }
while read -r service target; do
  from=$(at "$service")
  files=()
  for f in "$root/services/$service/migrations"/*.up.sql; do
    v=$((10#$(basename "$f" | cut -d_ -f1)))
    if [ "$v" -le "$from" ]; then continue; fi
    if [ "$target" != up ] && [ "$v" -gt "$target" ]; then continue; fi
    files+=("$f")
  done
  if [ ${#files[@]} -gt 0 ]; then apply "${files[@]}"; fi
  if [ "$target" = up ]; then to=999999; else to=$target; fi
  reached="$service=$to $reached"
done < <(grep -v -E '^[[:space:]]*(#|$)' "$root/scripts/migration-order")

# The demo data in seeds/, after the migrations, like scripts/seed.sh.
shopt -s nullglob
seeds=("$root"/seeds/[0-9][0-9][0-9]_*.sql)
shopt -u nullglob
for f in ${seeds[@]+"${seeds[@]}"}; do
  { echo "SET ROLE app;"; cat "$f"; } | q -q -1 -d "$DB" >/dev/null 2>&1 || { echo "seed failed: $f" >&2; exit 1; }
done

{ printf '{"started":"%s","tables":' "$started"; q -qAt -d "$DB" < "$here/schema.sql"; printf '}\n'; } > "$out"
echo "dumped $(grep -o '"schema"' "$out" | wc -l | tr -d ' ') tables" >&2
