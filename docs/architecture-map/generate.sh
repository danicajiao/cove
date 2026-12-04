#!/usr/bin/env bash
# Regenerates docs/ARCHITECTURE_MAP.html. Needs ruby, and kubectl access to the
# staging cluster (or PSQL set to a local Postgres with PostGIS; see build_db.sh).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
export LC_ALL=${LC_ALL:-en_US.UTF-8}
"$here/build_db.sh" "$root" "$tmp/schema.json"
ruby -E UTF-8 "$here/generate.rb" "$root" "$tmp/schema.json" "$root/docs/ARCHITECTURE_MAP.html"
