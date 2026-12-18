# Database Migrations

How schema migrations are written, deployed and fixed on the `cove-db` CNPG cluster.

## Contents

- [Overview](#overview)
- [Prerequisites](#prerequisites)
- [Connecting to the cluster](#connecting-to-the-cluster)
- [Writing a migration](#writing-a-migration)
- [How migrations deploy](#how-migrations-deploy)
- [Running migrations by hand](#running-migrations-by-hand)
- [History: deploys paired by hand](#history-deploys-paired-by-hand)
- [Setting up an empty database](#setting-up-an-empty-database)
- [Seed data](#seed-data)
- [Role management](#role-management)
- [Troubleshooting](#troubleshooting)

---

## Overview

Cove uses [golang-migrate](https://github.com/golang-migrate/migrate) for schema migrations. **Deploys run them:** every Argo CD sync of an environment starts the `cove-migrate` PreSync Job, which migrates every service up before the new images roll out. It connects as `cove_migrator` (see [Role management](#role-management)). Nobody runs migrations by hand for a deploy; see [How migrations deploy](#how-migrations-deploy). Staging has the Job now; prod gets it with its first promotion through CD (#553).

Each service owns its own migration directory:

| Service | Migrations path | Schemas owned |
|---|---|---|
| `cove-directory` | `services/cove-directory/migrations/` | `directory` |
| `cove-catalog` | `services/cove-catalog/migrations/` | `catalog` |
| `cove-user` | `services/cove-user/migrations/` | `profile` |

Migrations are plain SQL files in numbered pairs (`000001_name.up.sql` / `000001_name.down.sql`). golang-migrate tracks the current version in a per-service table in the `public` schema of the `cove` database:

| Service | Tracking table |
|---|---|
| `cove-directory` | `public.schema_migrations_cove_directory` |
| `cove-catalog` | `public.schema_migrations_cove_catalog` |
| `cove-user` | `public.schema_migrations_cove_user` |

All services share the same `cove` database, so a separate table per service is required — a single shared `schema_migrations` table would conflict when services are at different migration versions. The table name is passed to golang-migrate via `x-migrations-table` in the connection string (see [Running migrations by hand](#running-migrations-by-hand)).

**Run order: cove-directory, then cove-catalog, then cove-user.** Roll back in the reverse order. The exceptions are steps in [`scripts/migration-order`](../scripts/migration-order), each with its reason in the file's comments. The deploy Job and `scripts/migrate-fresh.sh` both run that file.

- `catalog` has foreign keys into `directory` (items, availability, signals and media reference businesses and places), and cove-catalog `000008` reads `directory.places.operated_by` from cove-directory `000005`.
- `profile` has foreign keys into `catalog` and `directory` (favorites, follows, interests, activity).
- `directory` has no foreign keys into other schemas. `directory.place_categories.category_id` is a plain ID, checked against `catalog.categories` by a trigger when a tag is written.

An empty database needs a few cross-service steps on top of this order. `scripts/migrate-fresh.sh` runs them; see [Setting up an empty database](#setting-up-an-empty-database).

---

## Prerequisites

**Install the migrate CLI:**
```bash
brew install golang-migrate
```

**Verify kubectl is connected:**
```bash
kubectl get nodes
```

---

## Connecting to the cluster

The `cove-db` cluster is not publicly exposed — it only accepts connections from inside the cluster. Use `kubectl port-forward` to tunnel the Postgres port to your local machine.

**Staging:**
```bash
kubectl port-forward -n cove-staging svc/cove-db-rw 5432:5432
```

**Prod (use a different local port to avoid conflict if both are open):**
```bash
kubectl port-forward -n cove-prod svc/cove-db-rw 5433:5432
```

Leave the port-forward running in a separate terminal while you run migrations.

**Getting the app user password:**

Staging:
```bash
kubectl get secret -n cove-staging cove-db-app \
  -o jsonpath='{.data.password}' | base64 -d
```

Prod:
```bash
kubectl get secret -n cove-prod cove-db-app \
  -o jsonpath='{.data.password}' | base64 -d
```

---

## Writing a migration

Add a pair to the owning service's `migrations/` directory with the next version: `NNNNNN_<snake_case>.up.sql` and the matching `.down.sql`. CI checks both files with [CI - Migrations](CI_CD_WORKFLOWS.md#7-ci---migrations-ci-migrationsyml): names, a unique version, and the pair. Run the same check locally:

```bash
scripts/check-migration-versions.sh
```

CI also lints the new up migration with [squawk](https://squawkhq.com/docs/rules). Migrations run unattended in an Argo CD PreSync Job, so squawk asks for timeouts on any DDL. A statement waiting on a lock then fails the deploy instead of hanging it:

```sql
SET lock_timeout = '5s';
SET statement_timeout = '60s';

ALTER TABLE catalog.items ADD COLUMN subtitle text;
```

When a migration breaks a rule on purpose, ignore that rule for that statement and say why:

```sql
-- Old pods stopped reading brand_id in the previous release.
-- squawk-ignore ban-drop-column
ALTER TABLE catalog.items DROP COLUMN brand_id;
```

[`.squawk.toml`](../.squawk.toml) lists the rules that are off for every migration, with reasons. Seed migrations that only insert rows pass as they are.

---

## How migrations deploy

1. A PR adds a migration. [CI - Migrations](CI_CD_WORKFLOWS.md#7-ci---migrations-ci-migrationsyml) checks its version and lints it (see [Writing a migration](#writing-a-migration)).
2. The merge builds a `cove-migrate` image with the services, all tagged `sha-<commit>`, and [CD - Services](CI_CD_WORKFLOWS.md#5-cd---services-cd-servicesyml) points the staging overlay at that tag. The migrations and the images always come from the same commit.
3. Argo CD syncs staging. The PreSync Job runs `scripts/migration-order` against the database. Steps a service is already past are skipped, so with nothing pending the Job changes nothing. Then the new pods roll out, and the staging-only PostSync Job applies [seed data](#seed-data).
4. Promoting to prod runs the same migrations and rollout on `cove-prod` with the same tags, without seeds.

If the Job fails, the sync ends Failed: nothing else is applied and the old pods keep serving. See [Dirty migration state](#dirty-migration-state).

### Drops and renames ship a release later (expand/contract)

The Job runs **before** the rollout, while the old pods still serve, and a prod promotion can land well after staging. So every migration must work with the images already running:

- **Add first.** New tables, columns, indexes and grants can go out with the code that uses them, or ahead of it.
- **Remove later.** A migration that drops or renames something ships **one release after** the code stops using it. A rename is an add (new name, backfill, code reads the new name) followed later by a drop of the old name.
- **Mark the drop.** Squawk flags drops and renames. Add a `-- squawk-ignore <rule>` with the release that stopped using the old shape (see [Writing a migration](#writing-a-migration)).

Before this, migrations were run by hand and paired with their images in one deploy; the history below records how. Don't follow it for new work.

---

## Running migrations by hand

Deploys run migrations for you. Run them by hand only on a local or test database, to check a version, or to recover from a failed deploy. Run from the root of the `cove` repo with the port-forward active.

Each service uses its own tracking table via `x-migrations-table` — all services write to the same `cove` database, so without this flag they would share one `schema_migrations` table and conflict when migration versions don't align.

### Apply all pending migrations

```bash
# 1. cove-directory (directory schema)
migrate \
  -path services/cove-directory/migrations \
  -database "postgres://app:<password>@localhost:5432/cove?sslmode=disable&x-migrations-table=schema_migrations_cove_directory" \
  up

# 2. cove-catalog (catalog schema) — run after cove-directory
migrate \
  -path services/cove-catalog/migrations \
  -database "postgres://app:<password>@localhost:5432/cove?sslmode=disable&x-migrations-table=schema_migrations_cove_catalog" \
  up

# 3. cove-user (profile schema) — run after cove-catalog
migrate \
  -path services/cove-user/migrations \
  -database "postgres://app:<password>@localhost:5432/cove?sslmode=disable&x-migrations-table=schema_migrations_cove_user" \
  up
```

### Roll back one step

```bash
migrate \
  -path services/cove-catalog/migrations \
  -database "postgres://app:<password>@localhost:5432/cove?sslmode=disable&x-migrations-table=schema_migrations_cove_catalog" \
  down 1
```

> **Rolling back cove-user `000002_guest_profiles` deletes data.** `username` can't go back to `NOT NULL` while guest rows exist, so the down migration deletes every `profile.users` row with no username first. Their flags, favorites, follows, interests and activity cascade with them. Rolling back `000003_guest_last_seen` only drops `last_seen_at` and its index.

> **Rolling back cove-directory `000015_confirmations` deletes data.** It drops `directory.confirmations`, `directory.upheld_reports`, the `directory.independent_confirmations` view and `claimed_at` on businesses and places, so every confirmation, upheld report and claim date is lost. cove-directory and cove-catalog images from epic #470 on read those tables, so business, place and item pages fail with a 500 until older images are running. Rolling back cove-user `000005_directory_reads_users` or `000006_catalog_reads_users` only revokes the `profile.users` grants, and rolling back `000007_directory_reads_follows` only revokes `cove_directory`'s `SELECT` on `profile.follows`.

### Check current version

```bash
migrate \
  -path services/cove-catalog/migrations \
  -database "postgres://app:<password>@localhost:5432/cove?sslmode=disable&x-migrations-table=schema_migrations_cove_catalog" \
  version
```

### Verify applied schema (via psql)

```bash
# List schemas
kubectl exec -n cove-staging cove-db-1 -c postgres -- psql -U postgres -d cove -c "\dn"

# List tables in a schema
kubectl exec -n cove-staging cove-db-1 -c postgres -- psql -U postgres -d cove -c "\dt directory.*"
kubectl exec -n cove-staging cove-db-1 -c postgres -- psql -U postgres -d cove -c "\dt catalog.*"
kubectl exec -n cove-staging cove-db-1 -c postgres -- psql -U postgres -d cove -c "\dt profile.*"
```

---

## History: deploys paired by hand

Before the PreSync Job (epic #540), migrations were run by hand before the matching images rolled out, and a rename had to ship in the same deploy as the images that used the new names. These entries record what each of those deploys changed, which still explains the data on staging. New migrations follow [expand/contract](#drops-and-renames-ship-a-release-later-expandcontract) instead.

### Businesses operate places (epic #459)

Run in this order, then roll out the new `cove-directory`, `cove-catalog` and `cove-user` images straight away. Roll out the new `cove-api` with them: it routes `/businesses/*`, which the new iOS build calls.

| Order | Service | Migrations | What they do |
|---|---|---|---|
| 1 | `cove-directory` | `000005_businesses` | Renames `directory.producers` → `directory.businesses` and `places.run_by_producer_id` → `operated_by`, gives every place without an operator a business of its own, makes `operated_by` `NOT NULL`, drops `places.trust_score`, and adds the fallback business Other (`f1000001-c0ff-0000-0000-000000000000`, slug `other`) |
| 2 | `cove-directory` | `000006_place_vendors` | Adds `directory.place_vendors` ("sells at") with the triggers that keep a place's operator off its vendor list |
| 3 | `cove-directory` | `000007_seed_south_pearl_market` | Seeds Jarman and Co, Mango Tree Coffee, Bonfire Burritos and South Pearl Street Market with its two vendors |
| 4 | `cove-catalog` | `000008_businesses` | Renames every `producer_id` → `business_id` and `producer_listed` → `business_listed`, moves place signals onto each place's operator, and drops `entity_signals.place_id` |
| 5 | `cove-catalog` | `000009_seed_south_pearl_market` | Seeds the Colorado-grown signal on Jarman and Co and the three vendor items at the market |
| 6 | `cove-user` | `000004_business_follows` | Renames `profile.follows.producer_id` → `business_id` |

The old images query `directory.producers`, `producer_id` and `entity_signals.place_id`, which no longer exist once these run, so they fail until the new images are live. Existing follows and favorites carry over: every change is an `ALTER ... RENAME` or a backfill, and no existing migration was edited.

`000005_businesses` stops with an error if a business other than the fallback already has the slug `other`. Rename that business and rerun.

Rolling back reverses the order (cove-user, then cove-catalog, then cove-directory). The down migrations restore the old names, but moved place signals stay on their operators, businesses created for places without an operator stay, and `places.trust_score` comes back as 0.

### Home screen (epic #499)

Run in this order. cove-directory stops at `000010` until cove-catalog is up, because cove-catalog `000011` deletes the demo items whose businesses cove-directory `000011` then deletes.

| Order | Service | Migrations | What they do |
|---|---|---|---|
| 1 | `cove-directory` | `000008_cities` | Adds `directory.cities` for the Home header photo, with Denver |
| 2 | `cove-directory` | `000009_kinds` | Adds `kind` to businesses and places, the card labels |
| 3 | `cove-directory` | `000010_seed_figma_directory` | Adds Patagonia, Garage Sale and Denver Plant Club and the 11 places from Figma, and updates Onyx, Mango Tree, Bonfire and Jarman and Co to match it |
| 4 | `cove-catalog` | `000010_sale_prices_signal_labels` | Adds `items.sale_price_cents` and `signals.short_name` |
| 5 | `cove-catalog` | `000011_seed_figma_catalog` | Deletes the four demo items, adds six signals, the Figma items and their availability, and puts Mafafas, Mexico and Mango Tree Blend on sale |
| 6 | `cove-directory` | `000011_remove_demo_businesses` | Deletes Ritual Coffee Roasters, iets franz… and HOMESHAKE with their online stores |
| 7 | `cove-directory` | `000012_city_photos` | Adds Atlanta, Miami, Dallas, San Francisco, New York and Seattle, and sets every city's header photo. Upload the `images/cities/` objects to Garage first |

```bash
migrate -path services/cove-directory/migrations -database "<directory url>" goto 10
migrate -path services/cove-catalog/migrations   -database "<catalog url>" up
migrate -path services/cove-directory/migrations -database "<directory url>" up
```

Then roll out the new `cove-directory`, `cove-catalog` and `cove-api` images. Every change is additive, so the old images keep working until then; the new ones need the new columns.

**Data this deletes:** favorites and activity on the four demo items (Colombia Familia Montano, Southern Weather Blend, Balloon Cargo Pant and Under The Weather) and follows of the three demo businesses and their stores. Rolling back restores the items and businesses but not these rows.

If cove-directory `000011` runs before cove-catalog `000011`, it stops with an error and leaves the version dirty at 11 with nothing changed. Run `force 10` on cove-directory, then continue from step 4.

Rolling back reverses the order: cove-directory `down 2` (`000012` and `000011`), cove-catalog `down 2`, then cove-directory `down 3`.

### Every item has a maker (#522)

A brand, a band or an artist is a business, so every item has a maker and `catalog.items.brand` goes away. Dropping the column waits for the new `cove-catalog`, because the one running now selects it.

| Order | Service | Migrations | What they do |
|---|---|---|---|
| 1 | `cove-directory` | `000013_business_types` | Adds `businesses.type` (`organization` or `individual`, every existing row `organization`) and the five brands from Garage Sale as businesses: Levi’s, Free People, Tony Lama, Pink Floyd and Fleetwood Mac |
| 2 | `cove-catalog` | `000012_items_require_maker` | Points brand-only items at the business with the brand's name, the rest with no maker at Other, and makes `items.business_id` `NOT NULL` |
| 3 | | | Roll out the new `cove-directory`, `cove-catalog` and `cove-api` images |
| 4 | `cove-catalog` | `000013_drop_item_brand` | Drops `items.brand` |

```bash
migrate -path services/cove-directory/migrations -database "<directory url>" up
migrate -path services/cove-catalog/migrations   -database "<catalog url>" goto 12
# merge the bump PR and wait for the rollout
migrate -path services/cove-catalog/migrations   -database "<catalog url>" up
```

`000012_items_require_maker` stops with an error, changing nothing, if an item's brand matches no business or differs from its maker's name. Add the brand as a business in cove-directory, then run `force 11` on cove-catalog and rerun.

Rolling back reverses the order: cove-catalog `down 2`, then cove-directory `down 1`. The brands' items go back to brand-only; items moved to Other stay with Other.

### Seeded addresses and place slugs (#524)

Data only: no schema change and no image rollout. Run it any time after `000013_business_types`.

| Order | Service | Migrations | What they do |
|---|---|---|---|
| 1 | `cove-directory` | `000014_seed_addresses_and_slugs` | Corrects the seeded places' and businesses' addresses and map points against Google Maps, moves Garage Sale Bar to East Nashville, and gives every seeded place a slug in the [place slug format](DATA_MODEL.md#place-slugs) |

```bash
migrate -path services/cove-directory/migrations -database "<directory url>" up
```

Rolling back is cove-directory `down 1`, which restores the seeded values.

### Favorites and follows return Summaries (#531)

Grants only: no schema change. cove-user's favorites and follows now return the shared Summaries, so it reads images and signals. Run it any time; services connect as the `app` user today, so nothing depends on it until role separation is enforced.

| Order | Service | Migrations | What they do |
|---|---|---|---|
| 1 | `cove-catalog` | `000014_user_reads_summaries` | Grants `cove_user` `SELECT` on `catalog.media`, `catalog.signals` and `catalog.entity_signals` |

```bash
migrate -path services/cove-catalog/migrations -database "<catalog url>" up
```

Rolling back is cove-catalog `down 1`, which revokes the grants.

---

## Setting up an empty database

Run every service's migrations on a new database with one command, from the repo root:

```bash
scripts/migrate-fresh.sh "postgres://app:<password>@localhost:5432/cove?sslmode=disable"
```

Use it for a new environment, a local setup, or the throwaway databases the `*_db_test.go` tests use. It adds each service's `x-migrations-table` to the URL itself.

The same script is packaged as the **`cove-migrate` image** (`deploy/cove-migrate/Dockerfile`), which CI builds with the services and tags `sha-<commit>`. It holds golang-migrate, every service's migrations and `scripts/migration-order`, and runs the script against `$DATABASE_URL`:

```bash
docker run --rm -e DATABASE_URL="postgres://app:<password>@<host>:5432/cove?sslmode=disable" \
  us-central1-docker.pkg.dev/cove-6a685/services/cove-migrate:sha-<commit>
```

It works on existing databases too: steps a service is already past are skipped, so it does the same as each service's `up`. It exits non-zero when a step fails or a version is dirty. CI runs `deploy/cove-migrate/smoke-test.sh` on every build: the image migrates an empty PostGIS database and a second run must change nothing. The same test checks the image's `seed` command (see [Seed data](#seed-data)).

For demo data on a local or test database, run `scripts/seed.sh` after the migrations:

```bash
COVE_SEED_ENV=local scripts/seed.sh "postgres://app:<password>@localhost:5432/cove?sslmode=disable"
```

**Before running it,** the database needs the `postgis` and `ltree` extensions and the `cove_catalog`, `cove_directory` and `cove_user` roles. Creating them needs a superuser; on the cluster, the CNPG bootstrap does it (see [Role management](#role-management)).

**Why a script:** running each service all the way `up` in turn fails on an empty database. cove-directory `000005_businesses` renames `directory.producers` to `directory.businesses`, but the older cove-catalog `000002_catalog` and cove-user `000001_profile_schema` create foreign keys to `directory.producers`. Existing databases are unaffected: they ran those migrations before the rename, which carried the foreign keys along.

The script runs the steps in [`scripts/migration-order`](../scripts/migration-order) top to bottom. Each line migrates one service to a version, or all the way `up`:

```
cove-directory 4
cove-catalog 7
cove-user 3

cove-directory 10
cove-catalog 11
cove-directory up
cove-catalog up
cove-user up
```

**It never migrates down.** A step a service is already past is skipped, so on an existing database the script does the same as running each service's `up` in order.

**Adding a migration that depends on another service's newer migration:** add a step to `scripts/migration-order` so an empty database still builds in one pass, and note why in its comments. [CI - Migrations](CI_CD_WORKFLOWS.md#7-ci---migrations-ci-migrationsyml) builds an empty database from this file on every pull request that touches migrations or the file, so a wrong order fails the **Empty database** check and CI Gate.

---

## Seed data

Demo data (the businesses, places and items that make staging look real) lives in [`seeds/`](../seeds/README.md), not in migrations. Seeds run on staging and on local or test databases, **never on prod**.

### Migration or seed?

- **Migration:** schema, and reference data that prod needs to work. The categories (cove-catalog `000003_seed_categories`) and signals (`000004_seed_signals`) are the example: the app is broken without them, so they stay migrations.
- **Seed:** demo businesses, places and items. The Figma demo items (cove-catalog `000011_seed_figma_catalog`) are the example: written today, they'd be a seed file.

**The existing seed migrations stay.** They're applied on staging and are the record of how that data got there; removing or rewriting them would break `schema_migrations_cove_*`. They are: cove-catalog `000003`, `000004`, `000005`, `000006`, `000007`, `000009` and `000011`, and cove-directory `000003`, `000004`, `000007`, `000010`, `000011` and `000014`. Only new demo data goes in `seeds/`.

**Known consequence for prod:** those seed migrations haven't run on prod yet. The first prod promotion (#553) applies them, so prod gets the demo businesses, places and items too. Removing demo data from prod is a separate decision.

### Layout

One shared folder, `seeds/` at the repo root. Files are named `NNN_<service>_<name>.sql` (for example `001_directory_demo_bakery.sql`) and run in file-name order, so the number is the run order. It's one folder rather than one per service because demo data crosses schemas (an item belongs to a business in `directory`), and a single numbered sequence orders that without a separate order file.

### Writing a seed file

`scripts/seed.sh` applies **every file on every run**, each in one transaction, and there's no tracking table. A tracking table would make a seed impossible to fix once applied; re-applying every file keeps staging matching the files. So every file must be idempotent:

- Use fixed IDs (literal UUIDs), never `gen_random_uuid()`.
- Write rows with `INSERT ... ON CONFLICT (id) DO UPDATE SET ...` (or `DO NOTHING` for rows that never change).
- Scope any `DELETE` to fixed IDs.
- No DDL: tables, columns and grants belong in migrations.

Seeds run after the migrations, as `app`, against the newest schema. When a migration changes a table a seed writes to, update the seed in the same pull request.

### Running seeds

- **Locally or on a test database:** `COVE_SEED_ENV=local scripts/seed.sh <database-url>`, after `scripts/migrate-fresh.sh`. It needs `psql`.
- **From the image:** `docker run --rm -e DATABASE_URL=... -e COVE_SEED_ENV=staging cove-migrate seed`. The image ships the seeds, `psql` and the runner; with no argument it migrates instead.
- **Staging:** the `cove-seed` PostSync Job runs the image's `seed` command after every sync, once the migrations and the rollout are done (#551). It connects as `cove_migrator` with `COVE_SEED_ENV=staging`. A failing seed file is rolled back and ends the sync Failed, but the new pods are already up.

The runner refuses to start unless `COVE_SEED_ENV` is `staging`, `local` or `test`. Nothing on prod sets it.

**Checks:** CI's smoke test runs the repo's seeds twice on a freshly migrated database, so a seed that breaks against the current schema fails the build. Squawk (#547) doesn't lint seeds: it lints `services/*/migrations/` only, and its rules are about DDL and locking, which seeds don't contain.

---

## Role management

### Why roles are not in migration files

`CREATE ROLE` is an instance-level superuser operation. The `app` user that golang-migrate connects as is a regular database user with no `CREATEROLE` privilege — attempting it produces:

```
error: migration failed: permission denied to create role
```

Roles are managed separately via the CNPG cluster bootstrap (`postInitApplicationSQL` in `apps/cove/base/cove-db/cluster.yaml` in the homelab repo), which runs as superuser at cluster creation time.

**The boundary:**

| Object | Managed by | Privilege required |
|---|---|---|
| Roles (`cove_directory`, `cove_catalog`, `cove_user`) | CNPG `postInitApplicationSQL` | Superuser |
| `cove_migrator` login | CNPG managed roles (`spec.managed.roles` in `cluster.yaml`) | The operator, on every reconcile |
| Extensions (`postgis`, `ltree`) | CNPG `postInitApplicationSQL` | Superuser |
| Schemas, tables, grants | golang-migrate | `app` (directly, or `cove_migrator` acting as `app`) |

### The migration login: `cove_migrator`

The deploy Jobs (migrate and seed) connect as `cove_migrator`, not as the `app` user the services connect as (#548). It's a CNPG managed role, so existing clusters get it too, and it's a member of `app`. Its password comes from GCP Secret Manager (`cove-db-migrator-password-staging` / `-prod`) through the `cove-db-migrator` ExternalSecret, which also builds the Jobs' `DATABASE_URL`.

That URL sets `options=-c role=app`, so the Jobs act as `app` and everything a migration creates is owned by `app`, like everything before it, and the services keep full access. **When you connect as `cove_migrator` by hand, run `SET ROLE app;` first** for the same reason. The homelab repo's `apps/cove/base/cove-db/external-secret-migrator.yaml` has the one-time setup and rotation steps.

### Accessing the superuser

CNPG's `postgres` superuser uses **peer authentication** inside the pod — no password is needed when connecting from within the same process. Use `kubectl exec` to connect:

```bash
kubectl exec -n cove-staging cove-db-1 -c postgres -- psql -U postgres -d cove
```

### Superuser-only operations

Both `CREATE ROLE` and `ALTER ROLE` require superuser privileges. Neither can run in migrations (the `app` user has neither `CREATEROLE` nor `ADMIN` on the service roles). Both live in `postInitApplicationSQL` in the homelab cluster.yaml.

### Manually provisioning roles (existing clusters)

`postInitApplicationSQL` only runs at cluster creation time. For existing clusters, roles and search paths must be created once manually:

```bash
kubectl exec -n <namespace> cove-db-1 -c postgres -- psql -U postgres -d cove -c "
DO \$\$ BEGIN CREATE ROLE cove_directory WITH LOGIN; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
DO \$\$ BEGIN CREATE ROLE cove_catalog WITH LOGIN; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
DO \$\$ BEGIN CREATE ROLE cove_user WITH LOGIN; EXCEPTION WHEN duplicate_object THEN NULL; END \$\$;
ALTER ROLE cove_directory SET search_path = directory, catalog, public;
ALTER ROLE cove_catalog   SET search_path = catalog, directory, public;
ALTER ROLE cove_user      SET search_path = profile, public;
"
```

Verify roles exist and `search_path` defaults are set:
```bash
# Lists roles and attributes (does not show search_path)
kubectl exec -n <namespace> cove-db-1 -c postgres -- psql -U postgres -c "\du"

# Confirms search_path is set — search_path lives in pg_db_role_setting, not \du
kubectl exec -n <namespace> cove-db-1 -c postgres -- psql -U postgres -d cove -c \
  "SELECT rolname, setconfig FROM pg_roles r LEFT JOIN pg_db_role_setting s ON r.oid = s.setrole WHERE rolname IN ('cove_directory', 'cove_catalog', 'cove_user');"
```

Role passwords are managed via ESO → GCP Secret Manager and set with `ALTER ROLE` — they are never stored in migration files.

---

## Troubleshooting

### Dirty migration state

If a migration fails partway through, golang-migrate marks the version as `dirty` and refuses to run until it is resolved:

```
error: Dirty database version 1. Fix and force version.
```

**In a deploy,** the `cove-migrate` PreSync Job fails (it doesn't retry: `backoffLimit: 0`), the sync ends Failed and the old pods keep serving. **Every later sync stops at the same Job** until someone fixes the database by hand: a new commit can't fix it, because the Job fails on the dirty version before it reaches any new migration. Read the Job's log in Argo CD (or `kubectl logs -n <namespace> job/cove-migrate`) to see which migration failed, fix it as below, then sync the app again in Argo CD.

**Check the state** (use the service-specific table name):
```bash
# cove-directory
kubectl exec -n cove-staging cove-db-1 -c postgres -- psql -U postgres -d cove \
  -c "SELECT * FROM schema_migrations_cove_directory;"

# cove-catalog
kubectl exec -n cove-staging cove-db-1 -c postgres -- psql -U postgres -d cove \
  -c "SELECT * FROM schema_migrations_cove_catalog;"

# cove-user
kubectl exec -n cove-staging cove-db-1 -c postgres -- psql -U postgres -d cove \
  -c "SELECT * FROM schema_migrations_cove_user;"
```

**Fix options:**

Each migration file runs as one transaction, so a failed migration usually rolled back completely and the database is still at the previous version. Mark that previous version clean, fix the migration in a PR, and let the next deploy run it:

```bash
# The failed migration was 000015, so the database is still at 14
migrate -path services/cove-catalog/migrations \
  -database "...&x-migrations-table=schema_migrations_cove_catalog" force 14
```

Don't delete the row from `schema_migrations_cove_*`: with no row, golang-migrate thinks nothing has run and starts again from `000001`.

If the migration did apply some changes (a statement that can't run in a transaction, or a file split into several transactions), fix the database by hand first: either finish the migration and `force` its own version, or undo what applied and `force` the previous version.

### Permission denied errors

If migrate errors with `permission denied`, check which operation failed:

- **`permission denied to create role`** — role creation is in a migration file; it must move to the CNPG bootstrap. See [Role management](#role-management).
- **`permission denied for schema`** — the `app` user is missing a `GRANT USAGE` on that schema. Check that the setup migration applied cleanly.
- **`permission denied for table`** — the `app` user is missing table-level grants. Check that the relevant migration applied cleanly.
