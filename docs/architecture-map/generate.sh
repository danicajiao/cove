#!/usr/bin/env bash
# Builds the architecture map.
#
#   docs/architecture-map/generate.sh [out.html]
#
# Writes docs/ARCHITECTURE_MAP.html (committed; see README.md) unless given a
# path. Needs ruby and psql. By default the throwaway database is built on the staging
# CNPG pod through kubectl; set PSQL=psql and PGHOST/PGPORT/PGUSER to use a
# Postgres with PostGIS instead (see build_db.sh).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
out=${1:-$root/docs/ARCHITECTURE_MAP.html}
mkdir -p "$(dirname "$out")"
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
export LC_ALL=${LC_ALL:-C.UTF-8}
"$here/build_db.sh" "$root" "$tmp/schema.json"
ruby -E UTF-8 "$here/generate.rb" "$root" "$tmp/schema.json" "$out"
