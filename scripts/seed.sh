#!/usr/bin/env bash
# Applies the demo data in seeds/ to one database, after its migrations.
#
#   COVE_SEED_ENV=local scripts/seed.sh 'postgres://app:<password>@localhost:5432/cove?sslmode=disable'
#
# Seeds are for staging and local or test databases, never prod. The script
# refuses to run unless COVE_SEED_ENV is staging, local or test.
#
# It runs every seeds/NNN_*.sql file, in file-name order, each in one
# transaction with ON_ERROR_STOP: a failing file changes nothing and stops the
# run. There's no tracking table. Every file is applied on every run, so each
# one must be idempotent; see "Seed data" in docs/DATABASE_MIGRATIONS.md.
#
# Needs psql. Run it as the database's owner role (app), so it can write to
# every schema: connect as app, or as a member with role=app in the URL's
# options, like the staging migrator URL.
set -euo pipefail

if [ $# -ne 1 ]; then
  echo "usage: COVE_SEED_ENV=<staging|local|test> $0 <database-url>" >&2
  exit 2
fi
case ${COVE_SEED_ENV:-} in
  staging|local|test) ;;
  *)
    echo "refusing to seed: set COVE_SEED_ENV to staging, local or test (seeds never run on prod)" >&2
    exit 2
    ;;
esac
url=$1
root=$(cd "$(dirname "$0")/.." && pwd)

shopt -s nullglob
files=("$root"/seeds/[0-9][0-9][0-9]_*.sql)
if [ ${#files[@]} -eq 0 ]; then
  echo "no seed files in $root/seeds"
  exit 0
fi

for f in "${files[@]}"; do
  echo "seed: $(basename "$f")"
  psql -X -q -v ON_ERROR_STOP=1 --single-transaction -d "$url" -f "$f" </dev/null
done
echo "done"
