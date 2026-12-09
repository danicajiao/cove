#!/usr/bin/env bash
# Checks each service's migrations directory (top level only; _archive/ is
# history and skipped):
#   - every .sql file is named NNNNNN_<snake_case>.(up|down).sql
#   - no two migrations share a version number
#   - every .up.sql has a matching .down.sql, and the reverse
#
# golang-migrate keys migrations by version, so a duplicate would make one of
# them silently never run, or fail the PreSync Job on staging.
#
# Usage: scripts/check-migration-versions.sh [repo root]   (default: the repo
# this script is in). Runs in CI (ci-migrations.yml) and locally.
set -euo pipefail

root=${1:-"$(cd "$(dirname "$0")/.." && pwd)"}
name_re='^[0-9]{6}_[a-z0-9_]+\.(up|down)\.sql$'
status=0
fail() { echo "::error file=$1::$2"; status=1; }

shopt -s nullglob
dirs=("$root"/services/*/migrations)
if [ ${#dirs[@]} -eq 0 ]; then
  echo "No services/*/migrations directories under $root" >&2
  exit 1
fi

# Plain bash 3.2 (macOS) compatible: no associative arrays.
for dir in "${dirs[@]}"; do
  rel=${dir#"$root"/}
  names=()
  for path in "$dir"/*.sql; do
    file=$(basename "$path")
    if [[ $file =~ $name_re ]]; then
      names+=("$file")
    else
      fail "$rel/$file" "$rel/$file: name must match NNNNNN_<snake_case>.(up|down).sql"
    fi
  done
  if [ ${#names[@]} -eq 0 ]; then
    echo "$rel: no migrations"
    continue
  fi

  for kind in up down; do
    other=$([ $kind = up ] && echo down || echo up)
    # Versions with more than one .<kind>.sql name.
    for version in $(printf '%s\n' "${names[@]}" | grep "\.$kind\.sql$" | cut -c1-6 | sort | uniq -d); do
      dupes=$(printf '%s\n' "${names[@]}" | grep "^${version}_.*\.$kind\.sql$" | paste -sd ' ' -)
      fail "$rel" "$rel: version $version is used by more than one .$kind.sql: $dupes"
    done
    # Every .<kind>.sql needs the same name with .<other>.sql.
    for file in $(printf '%s\n' "${names[@]}" | grep "\.$kind\.sql$"); do
      partner=${file%.$kind.sql}.$other.sql
      if [ ! -e "$dir/$partner" ]; then
        fail "$rel/$file" "$rel/$file has no matching $partner"
      fi
    done
  done
  echo "$rel: $(printf '%s\n' "${names[@]}" | grep -c '\.up\.sql$') migrations checked"
done

exit $status
