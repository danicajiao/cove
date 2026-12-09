# Services

Backend services live here, using the `cove-<name>` convention (e.g.
`services/cove-api/`). The sibling `apps/` directory is reserved for client
applications (the iOS app today, a web client later).

| Service | Directory | Phase | Status |
|---|---|---|---|
| `cove-api` | [`cove-api/`](cove-api/) | 1 | Deployed |
| `cove-media` | [`cove-media/`](cove-media/) | 2 | Deployed |
| `cove-catalog` | [`cove-catalog/`](cove-catalog/) | 3 | Deployed (split out of `cove-item` in #413) |
| `cove-directory` | [`cove-directory/`](cove-directory/) | 3 | Deployed (split out of `cove-item` in #413) |
| `cove-user` | [`cove-user/`](cove-user/) | 3 | Deployed |

Each service owns its own `Dockerfile`. The `ci-services.yml` GitHub Actions
workflow tests every service and builds all the images, plus the `cove-migrate`
image that runs the database migrations, with one `sha-<commit>` tag. On pushes
to `main` and `integration/**` it pushes them to GAR, and `cd-services.yml`
deploys them to staging. Prod is promoted from staging through a homelab PR. See
[docs/CI_CD_WORKFLOWS.md](../docs/CI_CD_WORKFLOWS.md).

Each data service owns its migrations in `migrations/`; see
[docs/DATABASE_MIGRATIONS.md](../docs/DATABASE_MIGRATIONS.md).

OpenAPI specs are the source of truth for request/response shapes:
- `cove-api`: `services/cove-api/api/openapi.yaml`
- `cove-media`: `services/cove-media/api/openapi.yaml`
- `cove-catalog`: `services/cove-catalog/api/openapi.yaml`
- `cove-directory`: `services/cove-directory/api/openapi.yaml`
- `cove-user`: `services/cove-user/api/openapi.yaml`

See [docs/BACKEND_INFRASTRUCTURE.md](../docs/BACKEND_INFRASTRUCTURE.md) for the
full service map, naming convention, and migration phases.
