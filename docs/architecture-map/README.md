# Architecture map generator

Builds the architecture map, an interactive map of the iOS app, the cove-api gateway routes, each service's endpoints, and the Postgres tables they read and write. It's a local tool: CI doesn't build or publish it.

## Build it

From the repo root:

```bash
docs/architecture-map/generate.sh
```

This writes `docs/ARCHITECTURE_MAP.html` (gitignored); open it in a browser. Rebuild it after pulling to see the current code. You need `ruby` and `psql`. By default the throwaway database is built on the staging Postgres pod through `kubectl`; it's migrated and given the demo data in [`seeds/`](../../seeds/README.md) (no real data), then dropped afterwards, and staging data is never read. To use a local Postgres with PostGIS and ltree instead, set `PSQL=psql` and the usual `PGHOST`, `PGPORT` and `PGUSER` variables.

## Where each part comes from

| Part of the map | Source |
|---|---|
| Gateway routes | `r.Handle` calls on `uidProxy` handlers in `services/cove-api/cmd/api/main.go` |
| Endpoints | `r.Get`/`Post`/... in each service's `cmd/*/main.go`, matched to its `api/openapi.yaml` |
| "In gateway spec" | the same method and path in `services/cove-api/api/openapi.yaml` |
| "Called by the app" | `client.<operationId>(` calls in `apps/ios/Cove/Networking/CoveAPIClient.swift` and its extension files (`CoveAPIClient+*.swift`) |
| Reads and writes | `schema.table` names in the SQL each handler reaches, following calls up to four levels deep. `INSERT INTO`, `UPDATE` and `DELETE FROM` count as writes |
| Tables, keys, triggers, rows | `schema.sql` run against the throwaway database |

Table access is found by text, not by running the code: SQL built from fragments in other packages can be missed. Check a handler before relying on an empty read or write list.

## Files

- `generate.sh`: runs the two steps below. Takes an optional output path.
- `build_db.sh`: builds the throwaway database and dumps it with `schema.sql`. It migrates in the order in [`scripts/migration-order`](../../scripts/migration-order), the same file `scripts/migrate-fresh.sh` uses (see [Database Migrations](../DATABASE_MIGRATIONS.md#setting-up-an-empty-database)).
- `generate.rb`: reads the code and the dump, writes the HTML from `template.html`.
- `template.html`: the page. Edit layout and descriptions here.

Sample timestamps and some seed IDs (`gen_random_uuid()`) differ on every build.
