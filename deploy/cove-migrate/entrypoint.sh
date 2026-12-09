#!/bin/bash
# cove-migrate's entrypoint. The first argument picks the command:
#
#   migrate (default)  scripts/migrate-fresh.sh: every service's migrations
#   seed               scripts/seed.sh: the demo data in seeds/ (needs
#                      COVE_SEED_ENV; never prod)
#
# Both read the database from $DATABASE_URL.
set -euo pipefail
: "${DATABASE_URL:?DATABASE_URL is not set}"
case ${1:-migrate} in
  migrate) exec /cove/scripts/migrate-fresh.sh "$DATABASE_URL" ;;
  seed) exec /cove/scripts/seed.sh "$DATABASE_URL" ;;
  *) echo "usage: cove-migrate [migrate|seed]" >&2; exit 2 ;;
esac
