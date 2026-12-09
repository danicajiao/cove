#!/usr/bin/env bash
# Migrates every service on one database in the order in scripts/migration-order.
#
#   scripts/migrate-fresh.sh 'postgres://app:<password>@localhost:5432/cove?sslmode=disable'
#
# Meant for an empty database: a new environment, a local setup or a test
# database. For demo data on a local or test database, run scripts/seed.sh
# after it. It never migrates down: a step a service is already past is
# skipped, so on an existing database it does the same as each service's `up`.
#
# Needs the golang-migrate CLI (`migrate`). The database needs the postgis and
# ltree extensions and the cove_catalog, cove_directory and cove_user roles
# first; see docs/DATABASE_MIGRATIONS.md.
set -euo pipefail

if [ $# -ne 1 ]; then
  echo "usage: $0 <database-url>" >&2
  exit 2
fi
url=$1
root=$(cd "$(dirname "$0")/.." && pwd)
order=$root/scripts/migration-order

# The URL for one service: its own migrations table, cove-api excepted.
service_url() {
  local table=schema_migrations_${1//-/_}
  case $url in
    *\?*) echo "$url&x-migrations-table=$table" ;;
    *)    echo "$url?x-migrations-table=$table" ;;
  esac
}

# The service's current version, or 0 when it has none. Fails on a dirty one.
current_version() {
  local out
  out=$(migrate -path "$1" -database "$2" version 2>&1 </dev/null) || {
    case $out in
      *"no migration"*) echo 0; return ;;
      *) echo "$out" >&2; return 1 ;;
    esac
  }
  case $out in
    *dirty*) echo "$out: fix the dirty version first" >&2; return 1 ;;
    *) echo "${out%% *}" ;;
  esac
}

grep -v -E '^[[:space:]]*(#|$)' "$order" | while read -r service target; do
  path=$root/services/$service/migrations
  [ -d "$path" ] || { echo "no migrations for $service in $path" >&2; exit 1; }
  surl=$(service_url "$service")
  if [ "$target" = up ]; then
    echo "$service: up"
    migrate -path "$path" -database "$surl" up </dev/null
  else
    cur=$(current_version "$path" "$surl")
    if [ "$cur" -ge "$target" ]; then
      echo "$service: at $cur, skipping step to $target"
    else
      echo "$service: $cur -> $target"
      migrate -path "$path" -database "$surl" goto "$target" </dev/null
    fi
  fi
done

echo "done"
