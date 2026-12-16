# Architecture map generator

Builds the architecture map, an interactive map of the iOS app, the cove-api gateway routes, each service's endpoints, and the Postgres tables they read and write. The built map is committed at [`docs/ARCHITECTURE_MAP.html`](../ARCHITECTURE_MAP.html): download it, or open it from a checkout, in a browser. CI doesn't build it.

## Build it

From the repo root:

```bash
docs/architecture-map/generate.sh
```

This rewrites `docs/ARCHITECTURE_MAP.html`. You need `ruby` and `psql`. By default the throwaway database is built on the staging Postgres pod through `kubectl`; it's migrated and given the demo data in [`seeds/`](../../seeds/README.md) (no real data), then dropped afterwards, and staging data is never read. To use a local Postgres with PostGIS and ltree instead, set `PSQL=psql` and the usual `PGHOST`, `PGPORT` and `PGUSER` variables.

## How it stays current

The documentation audit rebuilds the map (see the `documentation-maintainer` agent) when a change touches migrations, seeds, a service's routes, handlers or spec, the gateway routes, `CoveAPIClient*.swift` or this folder, and commits it with the doc fixes. Anyone can rebuild it the same way and commit the result.

A rebuild with nothing new writes the same file, so `git diff docs/ARCHITECTURE_MAP.html` after a build shows only real changes. To keep it that way, the map has no build date or commit, and the sample rows hide values the build itself makes: ids from `gen_random_uuid()` show as `(generated id N)`, numbered so the same id has the same number in every table, and timestamps from `now()` show as `(set when built)`. Ids and dates written out in the migrations or seeds are shown as they are.

Between audits the map can lag behind `main`: a PR that changes an endpoint without a docs pass leaves it stale until the next rebuild.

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
- `build_db.sh`: builds the throwaway database and dumps it with `schema.sql`, along with the database time before any data went in. It migrates in the order in [`scripts/migration-order`](../../scripts/migration-order), the same file `scripts/migrate-fresh.sh` uses (see [Database Migrations](../DATABASE_MIGRATIONS.md#setting-up-an-empty-database)).
- `generate.rb`: reads the code and the dump, replaces build-made ids and timestamps, and writes the HTML from `template.html`.
- `template.html`: the page. Edit layout and descriptions here.
