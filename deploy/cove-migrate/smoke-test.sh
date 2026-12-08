#!/usr/bin/env bash
# Runs a cove-migrate image against an empty PostGIS database twice: the first
# run must take every service to its newest migration, the second must change
# nothing.
#
#   deploy/cove-migrate/smoke-test.sh <image>
#
# Needs docker. Starts and removes a postgis/postgis container named
# cove-migrate-smoke on port 5432.
set -euo pipefail
image=$1
root=$(cd "$(dirname "$0")/../.." && pwd)
pg=cove-migrate-smoke
url='postgres://app:app@localhost:5432/cove?sslmode=disable'

docker rm -f "$pg" >/dev/null 2>&1 || true
trap 'docker rm -f "$pg" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$pg" -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgis/postgis:17-3.5 >/dev/null

# The postgis image restarts the server once its init scripts finish.
for _ in $(seq 60); do
  if docker logs "$pg" 2>&1 | grep -q 'PostgreSQL init process complete' &&
     docker exec "$pg" psql -U postgres -c 'select 1' >/dev/null 2>&1; then
    break
  fi
  sleep 2
done

# The setup the services' databases have: app owns the database, the service
# roles exist, and the extensions are installed by a superuser.
docker exec -i "$pg" psql -q -U postgres -v ON_ERROR_STOP=1 <<'SQL'
CREATE ROLE app LOGIN PASSWORD 'app';
CREATE ROLE cove_catalog;
CREATE ROLE cove_directory;
CREATE ROLE cove_user;
CREATE DATABASE cove OWNER app;
\c cove
CREATE EXTENSION postgis;
CREATE EXTENSION ltree;
SQL

versions() {
  for svc in cove-directory cove-catalog cove-user; do
    printf '%s ' "$svc"
    docker exec "$pg" psql -U postgres -d cove -Atc \
      "SELECT version || ' dirty=' || dirty FROM schema_migrations_${svc//-/_}"
  done
}

echo "== first run"
docker run --rm --network host -e DATABASE_URL="$url" "$image"
first=$(versions)
echo "$first"

for svc in cove-directory cove-catalog cove-user; do
  latest=$(ls "$root/services/$svc/migrations/"*.up.sql | sort | tail -1)
  want=$((10#$(basename "$latest" | cut -c1-6)))
  echo "$first" | grep -qx "$svc $want dirty=false" || {
    echo "$svc is not at $want (newest migration)" >&2
    exit 1
  }
done

echo "== second run"
docker run --rm --network host -e DATABASE_URL="$url" "$image"
second=$(versions)
[ "$first" = "$second" ] || { echo "second run changed versions" >&2; echo "$second" >&2; exit 1; }
echo "ok: every service at its newest migration, second run was a no-op"
