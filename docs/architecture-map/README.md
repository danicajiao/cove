# Architecture map generator

Builds [`docs/ARCHITECTURE_MAP.html`](../ARCHITECTURE_MAP.html), an interactive map of the iOS app, the cove-api gateway routes, each service's endpoints, and the Postgres tables they read and write. Open the HTML file in a browser.

## Regenerate

From the repo root:

```bash
docs/architecture-map/generate.sh
```

Regenerate and commit the HTML in the same PR whenever a change adds or removes a gateway route, a service endpoint, a migration, or a call in `CoveAPIClient`.

You need `ruby` and `kubectl` access to the staging cluster. The script creates a throwaway database on the staging Postgres pod, applies every service's migrations (seed data only), dumps it and drops it. It never reads staging data. To use a local Postgres with PostGIS and ltree instead, set `PSQL=psql` and the usual `PGHOST`, `PGPORT` and `PGUSER` variables.

## Where each part comes from

| Part of the map | Source |
|---|---|
| Gateway routes | `r.Handle` calls on `uidProxy` handlers in `services/cove-api/cmd/api/main.go` |
| Endpoints | `r.Get`/`Post`/... in each service's `cmd/*/main.go`, matched to its `api/openapi.yaml` |
| "In gateway spec" | the same method and path in `services/cove-api/api/openapi.yaml` |
| "Called by the app" | `client.<operationId>(` calls in `apps/ios/Cove/Networking/CoveAPIClient.swift` |
| Reads and writes | `schema.table` names in the SQL each handler reaches, following calls up to four levels deep. `INSERT INTO`, `UPDATE` and `DELETE FROM` count as writes |
| Tables, keys, triggers, rows | `schema.sql` run against the throwaway database |

Table access is found by text, not by running the code: SQL built from fragments in other packages can be missed. Check a handler before relying on an empty read or write list.

## Files

- `generate.sh`: runs the two steps below.
- `build_db.sh`: builds the throwaway database and dumps it with `schema.sql`. The migration order is stepped until [#494](https://github.com/danicajiao/cove/issues/494) is fixed; keep it in step with [Database Migrations](../DATABASE_MIGRATIONS.md).
- `generate.rb`: reads the code and the dump, writes the HTML from `template.html`.
- `template.html`: the page. Edit layout and descriptions here, not in the generated file.

Sample timestamps and some seed IDs (`gen_random_uuid()`) differ on every run, so a regenerated map always shows a small diff.
