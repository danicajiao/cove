#!/usr/bin/env bash
# Builds a throwaway database from every service's migrations (seed data only),
# dumps its schema, foreign keys, row counts and sample rows as JSON, then
# drops it. Never reads staging or production data.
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

apply() {
  for f in "$@"; do
    { echo "SET ROLE app;"; cat "$f"; } | q -q -1 -d "$DB" >/dev/null 2>&1 || { echo "migration failed: $f" >&2; exit 1; }
  done
}
# Stepped order: an empty database can't take each service's full chain in
# deploy order yet (danicajiao/cove#494). Keep in step with DATABASE_MIGRATIONS.md.
D=$root/services/cove-directory/migrations C=$root/services/cove-catalog/migrations U=$root/services/cove-user/migrations
apply $D/00000[1-4]_*.up.sql
apply $C/00000[1-7]_*.up.sql
apply $U/00000[1-3]_*.up.sql
apply $(ls $D/*.up.sql | sort | sed '1,4d')
apply $(ls $C/*.up.sql | sort | sed '1,7d')
apply $(ls $U/*.up.sql | sort | sed '1,3d')

q -qAt -d "$DB" < "$here/schema.sql" > "$out"
echo "dumped $(grep -o '"schema"' "$out" | wc -l | tr -d ' ') tables" >&2
