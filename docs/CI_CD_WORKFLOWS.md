# CI/CD Workflows Documentation

This document describes the CI/CD workflows configured for the Cove project. **CI** checks and builds: iOS lint, build and test; backend service tests and image builds pushed to Google Artifact Registry (GAR); OpenAPI spec linting; and migration checks. **CD** ships: iOS builds to TestFlight and the App Store, and service images to staging (automatic) and prod (a homelab PR). An on-demand Claude Code assistant rounds it out.

[CI_CD_WORKFLOWS.html](CI_CD_WORKFLOWS.html) is an interactive version: step through each scenario on a diagram (a PR, a merge, a promotion, a failed migration, the iOS releases) and paste changed paths to see which checks run. Open it in a browser, since GitHub shows HTML files as source.

## Architecture

```mermaid
flowchart TD
    subgraph repo["GitHub Repository"]
        direction LR
        PR([PR Created])
        PUSH([Push to main / integration])
        MANUAL([Manual dispatch])
    end

    PR --> IOS_PR["CI · iOS<br/>lint-and-validate"]
    PR --> SVCS_PR["CI · Services<br/>build only"]
    PR --> OPENAPI["CI · OpenAPI lint"]
    PR --> MIGRATIONS["CI · Migrations<br/>versions, empty DB, squawk"]

    PUSH --> IOS_MAIN["CI · iOS<br/>build-and-test"]
    PUSH --> SVCS_MAIN["CI · Services<br/>build + push to GAR"]

    MANUAL --> CD_TF["CD · TestFlight"]
    MANUAL --> CD_AS["CD · App Store"]
    MANUAL --> CD_PROMOTE["CD · Services<br/>promote"]

    IOS_PR & SVCS_PR & OPENAPI & MIGRATIONS --> STATUS(["PR status checks"])

    SVCS_MAIN --> GAR(["GAR images<br/>sha-commit tags"])
    SVCS_MAIN -- "on success" --> CD_STAGING["CD · Services<br/>staging deploy"]
    CD_STAGING --> HOMELAB_MAIN(["homelab main<br/>staging overlay"])
    CD_PROMOTE --> HOMELAB_PR(["homelab PR<br/>prod overlay"])
    HOMELAB_MAIN & HOMELAB_PR --> ARGO(["Argo CD sync"])

    CD_TF --> TF(["TestFlight"])
    CD_AS --> AS(["App Store Connect"])
```

## Overview

The Cove project uses GitHub Actions for continuous integration and deployment:

- **Manual TestFlight deployments** via workflow dispatch
- **Manual App Store submissions** via workflow dispatch
- **Automated iOS quality checks** on pull requests (linting only)
- **Automated iOS build and test** on main branch pushes
- **Automated backend service builds** on path-filtered PRs, with images pushed to GAR from `main` and `integration/**`
- **Automated migration checks** on PRs that touch migrations: version numbering and a squawk lint
- **Automated staging deploys** of every successful push build, with migrations run by an Argo CD PreSync Job and demo data by a PostSync Job, and **manual prod promotion** through a homelab PR
- **Auto-incrementing build numbers** for each iOS deployment
- **Manual marketing version bumps** on `main` before the TestFlight build that becomes an App Store release

## Workflows

### Pull requests: CI (`ci.yml`) and CI Gate

**Trigger:** every pull request. It's the only workflow that runs on `pull_request`.

**Detect changes** lists the PR's files with the GitHub API and sets one output per area (`ios`, `swift`, `services`, `openapi`, `migrations`), using the same path rules as each workflow's push filter. A change to `ci.yml` itself sets them all. Each matching workflow then runs as a called workflow: [iOS](#1-ci---ios-ci-iosyml), [Services](#4-ci---services-ci-servicesyml), [OpenAPI](#6-ci---openapi-lint-ci-openapiyml) and [Migrations](#7-ci---migrations-ci-migrationsyml).

**CI Gate** is the single required check on `main`. It waits for all of them and fails only if one failed or was cancelled; a skipped workflow passes. The path filtering lives here, not in the called workflows, because a required check that never reports leaves the PR waiting forever.

**Concurrency:** a new push to the PR cancels its older run.

### 1. CI - iOS (`ci-ios.yml`)

**Triggers:**
- Pull requests touching `apps/ios/**` (excluding `*.md`)
- Pushes to `main` touching `apps/ios/**` (excluding `*.md`)

**Purpose:** Quality gate on PRs; build + test validation after merge to main

Two jobs run depending on the event — only one fires per run:

#### `lint-and-validate` (pull requests only)

**Steps:**
- ✅ Detect whether any Swift files changed (skips lint steps if none changed)
- ✅ Run SwiftFormat in lint-only mode (when Swift files changed)
- ✅ Run SwiftLint with `--strict` (when Swift files changed)
- ✅ Check for merge conflict markers (when Swift files changed)
- ✅ Validate `Info.plist` format (always runs)

**Configuration:**
- Runs on macOS-26
- No build or test execution (fast feedback)
- No code signing required

#### `build-and-test` (pushes to main only)

**Steps:**
- ✅ Build the iOS app using Fastlane
- ✅ Run unit tests (continues on error)

**Configuration:**
- Runs on macOS-26
- Uses Ruby 4.0.1 with bundler cache
- Uses Swift Package Manager (resolved automatically by xcodebuild)
- Runs `bundle exec fastlane build` and `bundle exec fastlane test`

**Note:** Tests continue on error to allow viewing all test results even if some fail.

### 2. CD - Deploy to TestFlight (`cd-ios-testflight.yml`)

**Trigger:** Manual workflow dispatch with optional reason input

**Purpose:** Deploy to TestFlight for beta testing

**Steps:**
1. Checkout code with full git history
2. Set up Ruby 4.0.1 with bundler cache
3. Configure git for version commits
4. Import code signing certificates
5. Download provisioning profiles
6. Set up App Store Connect API key
7. **Run `fastlane beta` lane** which:
   - Auto-increments build number (syncs with TestFlight)
   - Builds and archives the app (SPM packages resolved by xcodebuild)
   - Uploads to TestFlight
   - Commits and pushes version bump
8. Get version and build info from Info.plist
9. Check for duplicate release tags
10. Create GitHub Release with prerelease flag
11. Upload build artifacts on failure

**Versioning:**
- `CFBundleVersion` (Build Number): **Auto-incremented** (1, 2, 3, 4...)
- Build number syncs with latest TestFlight build to avoid conflicts
- `CFBundleShortVersionString` (Marketing Version): **Unchanged** (stays at current version)

**Required Secrets:** All 8 secrets (see Required Secrets section below)

### 3. CD - Release to App Store (`cd-ios-appstore.yml`)

**Trigger:** Manual workflow dispatch, from a TestFlight release tag

**Purpose:** Submit a new version to App Store Connect

**Steps:**
1. Require a version tag: fail unless the run's ref is `refs/tags/v<major>.<minor>.<patch>-<build>`, then take the version and build from it. This runs before checkout, so nothing is signed or built from the wrong ref
2. Checkout code with full git history
3. Set up Ruby 4.0.1 with bundler cache
4. Configure git for version commits
5. Import code signing certificates
6. Download provisioning profiles
7. Set up App Store Connect API key
8. **Run `fastlane release version:X.Y.Z` lane** which:
   - Updates marketing version to specified version
   - Auto-increments build number (syncs with TestFlight)
   - Builds and archives the app (SPM packages resolved by xcodebuild)
   - Submits to App Store Connect
   - Commits and pushes version bump
9. Update GitHub release notes with build information (or create new release)
10. Upload build artifacts on failure

**Versioning:**
- `CFBundleShortVersionString`: **Taken from the tag** (`v1.1.0-5` → `1.1.0`)
- `CFBundleVersion`: **Auto-incremented** and synced with TestFlight

**Usage:**
Actions → **CD - Release to App Store (iOS)** → **Run workflow** → **Use workflow from** → **Tags** → pick the TestFlight release tag (`v<version>-<build>`, created by the TestFlight workflow). Run from a branch, it fails at the first step with an error naming the ref it got. The version to release is the tag's version; to release a new marketing version, bump `MARKETING_VERSION` in the Xcode project on `main` first, then run TestFlight, then release its tag.

**Required Secrets:** All 8 secrets (see Required Secrets section below)

#### iOS releases and the prod API

TestFlight and App Store builds are Release builds, and Release builds call the prod API: `APIEnvironment.current` is `.production` (`https://api.coveapp.dev`) whenever `DEBUG` isn't set. Debug builds call staging. So iOS releases and services prod promotions ([CD - Services](#5-cd---services-cd-servicesyml)) depend on each other. Nothing automates this; follow the rule:

- **An iOS release that needs new or changed endpoints waits for the services prod promotion that adds them.** Promote first, then run TestFlight.
- **A promotion that removes or renames endpoints waits for the iOS release that stops using them**, or ships with it. Builds already in testers' and users' hands keep calling the old endpoints, so keep them until those builds are gone.

The promotion PR's checklist asks for this ("TestFlight / App Store build that matches this API planned").

### 4. CI - Services (`ci-services.yml`)

**Triggers:**
- Pull requests touching `services/cove-api/**`, `services/cove-media/**`, `services/cove-catalog/**`, `services/cove-directory/**`, `services/cove-user/**`, `packages/entity/**` or `packages/imgproxy/**` (called from `ci.yml`)
- Pushes to `main` and `integration/**` touching those paths
- Manual `workflow_dispatch`: builds and pushes images from the chosen branch

**Concurrency:** Cancels in-progress runs for the same workflow + ref on new pushes.

This workflow only tests and builds. Deploying the images is [`cd-services.yml`](#5-cd---services-cd-servicesyml)'s job, which triggers on this workflow by name, so keep the name `CI - Services (Go)`.

**Jobs:** two matrix jobs.

**`services`** runs once per image (`cove-api`, `cove-media`, `cove-catalog`, `cove-directory`, `cove-user`, `cove-migrate`), with `fail-fast: false` so one broken service doesn't hide the others. Each entry sets the Docker context and Dockerfile (`cove-api` builds from its own folder, the others from the repo root so the shared `packages/` modules are in the context) and whether to install libvips (`cove-media`). Each run:

1. Sets up Go (version from `go.mod`)
2. **`cove-catalog`, `cove-directory` and `cove-user` only:** starts a test database (see below)
3. Runs `go test -p 1 ./...` and `go vet ./...`
4. **On pushes and manual runs:** authenticates to GCP via Workload Identity Federation, then builds and pushes the image to Google Artifact Registry (GAR) as `sha-<full-commit-sha>`. If that tag already exists (a re-run of the same commit), it skips the build and push. Pushes set `provenance: false`, so each build is one image manifest rather than an index plus an untagged image and attestation
5. **On PRs:** builds only (no push), to check the Dockerfile and that the service compiles

**Test database.** The jobs with `db: true` in the matrix start a `postgis/postgis:17-3.5` service container on port 5433 (Postgres 17 and PostGIS 3.5, like cove-db; 5433 keeps it clear of the `cove-migrate` smoke test). A step sets it up as the CNPG bootstrap sets up cove-db: the `app` owner, the `cove_catalog`, `cove_directory` and `cove_user` roles, and the `postgis` and `ltree` extensions. It makes two databases:

- `cove`, migrated with `scripts/migrate-fresh.sh`, for tests that add and remove their own rows: `COVE_CATALOG_TEST_DATABASE_URL`, `COVE_DIRECTORY_TEST_DATABASE_URL` and `COVE_USER_MIGRATED_TEST_DATABASE_URL`
- `cove_scratch`, left empty, for cove-user tests that create and drop schemas and roles: `COVE_USER_TEST_DATABASE_URL`, as the `postgres` superuser (creating a role needs it)

Without these variables the database tests skip, so they run only here unless you set them. To run them locally, start the same image (for example `docker run -d -p 5433:5432 -e POSTGRES_PASSWORD=postgres postgis/postgis:17-3.5`), repeat the setup step from `ci-services.yml`, and export the variables. Never point them at a shared database: some tests drop schemas or change the fallback business. `-p 1` runs one package at a time, because tests in different packages create and drop the same schemas on `cove_scratch`.

The matrix also builds **`cove-migrate`** (`deploy/cove-migrate/Dockerfile`): golang-migrate, `psql`, every service's migrations, `scripts/migration-order`, `scripts/migrate-fresh.sh`, `scripts/seed.sh` and `seeds/`. It has no Go tests. Instead, a smoke test (`deploy/cove-migrate/smoke-test.sh`) runs the image twice against an empty PostGIS database: the first run must take every service to its newest migration, the second must change nothing. It then checks the `seed` command: it refuses without `COVE_SEED_ENV`, applies the repo's seeds twice, and with test files mounted it is idempotent and rolls back a failing file. A change to migrations, `seeds/`, `scripts/migration-order`, `scripts/migrate-fresh.sh`, `scripts/seed.sh` or `deploy/cove-migrate/` runs this workflow.

Every image rebuilds on every run, so the five services and `cove-migrate` always share one `sha-` tag.

**`packages`** runs `go test ./...` and `go vet ./...` on the shared `packages/entity` and `packages/imgproxy` modules: `entity` holds the shared item, place and business shapes, and `imgproxy` signs image URLs. No Docker build or GAR push. They are Go modules copied into the images of the services that use them (`entity`: `cove-catalog` and `cove-directory`; `imgproxy`: `cove-media`, `cove-catalog` and `cove-directory`), not deployed services.

**Required variables (not secrets):** `WIF_PROVIDER`, `WIF_SERVICE_ACCOUNT` — see [Backend Infrastructure](BACKEND_INFRASTRUCTURE.md) for the one-time GCP setup.

---

### 5. CD - Services (`cd-services.yml`)

Deploys the images `ci-services.yml` builds. Staging deploys are automatic and go straight to homelab `main`. Prod goes through a homelab PR.

**Triggers:**
- `workflow_run` on `CI - Services (Go)` completing: deploys `head_sha` to staging when that run succeeded and was a push (`main` or `integration/**`). `workflow_run` fires only for the copy of this file on the default branch, so integration branches use the dispatch actions until they merge
- Manual `workflow_dispatch` with an `action`:
  - `redeploy` with `sha` (a full 40-character commit SHA): deploys that commit to staging. It fails if any package has no `sha-<sha>` image in GAR
  - `promote` (from `main` only): opens the prod PR described below

**Packages:** `cove-api`, `cove-media`, `cove-catalog`, `cove-directory`, `cove-user` and `cove-migrate`. Each needs an `images:` entry in both homelab overlays. `cove-migrate` moves with the services, so the PreSync Job runs the migrations that match the images.

**Staging deploy** (`staging` job, `concurrency: cd-services-staging`, one at a time in order):

1. Checks that every package has a `sha-<commit>` image in GAR
2. Gets a homelab token from the `cove-cd` GitHub App, checks out homelab `main`, and fails if `apps/cove/overlays/staging/kustomization.yaml` has no entry for a package
3. Sets every package to `newTag: sha-<commit>` with `.github/scripts/overlay-image.sh`, which also turns a `digest:` pin into a tag. If nothing changed, it stops there
4. Refuses to commit if the change touches any file but the staging overlay, since the App can push past the homelab ruleset
5. Commits "Deploy cove `<short-sha>` to staging", with the source commit, branch, build and run links in the body, and pushes to homelab `main`. A rejected push is rebased onto `main` and retried, up to five times
6. Moves the GAR tag `staging-current` to each package's `sha-<commit>` version, so the cleanup policy keeps what staging runs. This step runs even when there was nothing to push, so re-running a deploy (or redeploying the commit staging already runs) fixes a tag a failed run missed. The version staging ran before loses the tag; the homelab commits are the deploy history

Argo CD then syncs staging: migrate (PreSync), the rollout, then seed (PostSync).

**Promote** (`promote` job, `concurrency: cd-services-prod`):

1. Reads each package's tag from the staging overlay. Every one must be a `sha-` tag, not a digest
2. Writes those tags to `apps/cove/overlays/prod/kustomization.yaml`. If prod already matches, it exits 0 with a message
3. Pushes branch `deploy/cove-prod-sha-<short>` and opens (or updates) a homelab PR. The PR body has an old → new table, the source commit, the run link and a checklist: staging verified on these tags, CNPG backup of `cove-prod` taken, and a TestFlight/App Store build that matches this API planned (iOS release builds call the prod API)
4. Tags each promoted version `prod-<YYYYMMDD-HHMMSS>` (UTC) in GAR. Nothing in cove runs when the homelab PR merges, so the tag is added when the PR opens. A promotion PR that is closed unmerged still leaves its `prod-` tags

Both jobs write a run summary: the environment, commit, tags, and the homelab commit or PR.

**Integration branches and the database:** an integration-branch deploy can put staging's database ahead of `main` with a migration that exists only on that branch. A later `main` deploy then fails in the PreSync Job, because golang-migrate can't find the file for the current version. Merge or revert that branch's migration, then redeploy.

**Required:** the `cove-cd` GitHub App (`CD_APP_ID` variable, `CD_APP_PRIVATE_KEY` secret; see [GitHub](#github)), and the `WIF_PROVIDER` and `WIF_SERVICE_ACCOUNT` variables. The service account needs `roles/artifactregistry.writer` to add tags and the custom role `artifactRegistryTagMover` on the `services` repo to move `staging-current`; see [Backend Infrastructure](BACKEND_INFRASTRUCTURE.md#one-time-gcp-setup).

---

### 6. CI - OpenAPI Lint (`ci-openapi.yml`)

**Trigger:** Pull requests touching `services/cove-api/api/**`, `services/cove-media/api/**`, `services/cove-catalog/api/**`, `services/cove-directory/api/**`, or `services/cove-user/api/**`

**Purpose:** Lint all OpenAPI specs for validity and style using [Redocly CLI](https://redocly.com/docs/cli/).

**Steps:**
1. Install `@redocly/cli` (latest)
2. Lint `services/cove-api/api/openapi.yaml` using `services/cove-api/redocly.yaml`
3. Lint `services/cove-media/api/openapi.yaml` using `services/cove-media/redocly.yaml`
4. Lint `services/cove-catalog/api/openapi.yaml` using `services/cove-catalog/redocly.yaml`
5. Lint `services/cove-directory/api/openapi.yaml` using `services/cove-directory/redocly.yaml`
6. Lint `services/cove-user/api/openapi.yaml` using `services/cove-user/redocly.yaml`

This workflow runs on PRs only — there is no main-push gate for spec linting. All five service specs (`cove-api`, `cove-media`, `cove-catalog`, `cove-directory`, `cove-user`) are in the path filter and linted.

---

### 7. CI - Migrations (`ci-migrations.yml`)

**Trigger:** Called by `ci.yml` when a PR touches `services/*/migrations/`, `scripts/migration-order`, `scripts/check-migration-versions.sh`, `.squawk.toml` or the workflow itself. Reports to CI Gate.

**Purpose:** Catch migration mistakes before they reach staging, where migrations run unattended in an Argo CD PreSync Job.

**Jobs:**
1. **Migration versions** runs `scripts/check-migration-versions.sh` on every service's migrations, top level only (`_archive/` is history). It fails if:
   - a file isn't named `NNNNNN_<snake_case>.(up|down).sql`;
   - two migrations share a version;
   - an `.up.sql` has no `.down.sql` with the same name, or the reverse.

   The script runs locally too: `scripts/check-migration-versions.sh`.
2. **Empty database** migrates a new `postgis/postgis:17-3.5` database with `scripts/migrate-fresh.sh`, in the order in `scripts/migration-order`. It first creates what the CNPG bootstrap provides on `cove-db`: the `app` owner, the `cove_catalog`, `cove_directory` and `cove_user` roles, and the `postgis` and `ltree` extensions. A migration that needs another service's newer migration fails here until `scripts/migration-order` has a step for it. golang-migrate is pinned by version and SHA-256 to the version in `deploy/cove-migrate/Dockerfile`.
3. **Squawk** lints the up migrations the PR adds or changes with [squawk](https://squawkhq.com/), pinned by version and SHA-256. Existing migrations aren't linted, because they're history and never edited. Any warning fails the job.
   - [`.squawk.toml`](../.squawk.toml) sets Postgres 17 and one transaction per file (how golang-migrate runs them), skips `*.down.sql`, and lists the rules that are off and why.
   - A deliberate break, such as a rename or drop in an expand/contract change, gets a `-- squawk-ignore <rule>` comment on that statement, with the reason.
   - DDL migrations should start with `SET lock_timeout` and `SET statement_timeout`; see [Writing a migration](DATABASE_MIGRATIONS.md#writing-a-migration).

---

### 8. Claude Code (`claude.yml`)

**Trigger:** New issue comments and pull-request review comments — the job runs only when the comment body contains `@claude`.

**Purpose:** On-demand AI assistant. Mentioning `@claude` in an issue or PR comment runs [`anthropics/claude-code-action`](https://github.com/anthropics/claude-code-action), which can read the repo and CI results and respond on the thread.

**Configuration:**
- Runs on `ubuntu-latest`
- Read-only repo permissions (`contents`, `pull-requests`, `issues`) plus `actions: read` so Claude can read CI results on PRs
- Authenticates via the `CLAUDE_CODE_OAUTH_TOKEN` secret

This is a developer-assistance workflow — it is not part of the build, test, or deploy path.

---

## Required Secrets

**Total: 12 secrets (10 used, 2 unused: `HOMELAB_PAT` and `APPLE_TEAM_ID`)**

The following secrets must be configured in your GitHub repository settings:

### Code Signing
- `CERTIFICATES_P12`: Base64-encoded .p12 certificate file
- `CERTIFICATES_PASSWORD`: Password for the .p12 certificate
- `PROVISIONING_PROFILE`: Base64-encoded provisioning profile
- `PROVISIONING_PROFILE_SPECIFIER`: Name of the provisioning profile

### App Store Connect API
- `APP_STORE_CONNECT_API_KEY_ID`: API Key ID from App Store Connect
- `APP_STORE_CONNECT_API_ISSUER_ID`: Issuer ID from App Store Connect
- `APP_STORE_CONNECT_API_KEY`: Base64-encoded API Key (.p8 file)

### GitHub
- `GH_PAT`: GitHub Personal Access Token with repo permissions (used by iOS CD workflows for pushing version bump commits)
- `CD_APP_PRIVATE_KEY`: private key (`.pem`) of the `cove-cd` GitHub App, which `cd-services.yml` acts as on `danicajiao/homelab`. The App's ID is the `CD_APP_ID` **variable**. The App is owned by danicajiao, installed only on homelab, and has Contents and Pull requests read & write (Metadata read is automatic). It's the only bypass actor besides the Admin role on homelab's "Default branch protection" ruleset, so staging deploys push straight to `main`; the workflow refuses to write anything but the staging overlay there ([#543](https://github.com/danicajiao/cove/issues/543)). Each job mints a token that expires within an hour
- `HOMELAB_PAT`: a personal access token with write access to `danicajiao/homelab`. The old `ci-services.yml` bump and promote jobs used it to push branches and open homelab PRs; it had no ruleset bypass, so every bump went through a PR. The `cove-cd` App replaced it ([#543](https://github.com/danicajiao/cove/issues/543)) and no workflow uses it now. Delete it once `cd-services.yml` has deployed from `main` with the App

### Claude Code
- `CLAUDE_CODE_OAUTH_TOKEN`: OAuth token for the `@claude` GitHub action (`claude.yml`)

### GCP (services CI only)
These are **variables** (not secrets) — non-sensitive identifiers stored under GitHub → Settings → Secrets and variables → Actions → **Variables** tab:
- `WIF_PROVIDER`: Workload Identity Federation pool/provider path for GCP auth
- `WIF_SERVICE_ACCOUNT`: Service account email that CI impersonates to push images to Google Artifact Registry (GAR)

**Note:** The `APPLE_TEAM_ID` secret mentioned in earlier documentation is not currently used by the workflows.

## Versioning Strategy

### Build Number (`CFBundleVersion`)
- **Purpose:** Unique identifier for each build
- **Format:** Integer (1, 2, 3, 4...)
- **Management:** Auto-incremented by CI/CD on every deployment
- **Usage:** Used for TestFlight builds and App Store submissions

### Marketing Version (`CFBundleShortVersionString`)
- **Purpose:** User-facing version number
- **Format:** Semantic versioning (1.0.0, 1.1.0, 2.0.0)
- **Management:** Manually updated only when creating a release
- **Usage:** Displayed to users in App Store and Settings

### Version Flow Example

1. **Development Phase:**
   - Marketing Version: `1.0.0`
   - Multiple feature developments
   - When ready for beta testing, manually trigger TestFlight deployment
   - Build number increments with each deployment: 1, 2, 3, 4...
   - Each build deploys to TestFlight with version `1.0.0 (1)`, `1.0.0 (2)`, etc.

2. **Release Phase:**
   - Bump the marketing version to `1.1.0` on `main`, then trigger TestFlight: it builds `1.1.0 (5)` and tags `v1.1.0-5`
   - Trigger the App Store release workflow from tag `v1.1.0-5`
   - The build number keeps incrementing (e.g., 6)
   - Submits to App Store as version `1.1.0 (6)`

3. **Post-Release:**
   - Marketing Version stays at `1.1.0`
   - Continue development
   - Manually trigger TestFlight deployments as needed
   - Build numbers keep incrementing: 6, 7, 8...
   - TestFlight receives `1.1.0 (6)`, `1.1.0 (7)`, etc.

## Setup Instructions

### 1. Configure Secrets

Add all required secrets to your GitHub repository:
1. Go to Settings → Secrets and variables → Actions
2. Click "New repository secret"
3. Add each secret listed above

### 2. Set up Code Signing

```bash
# Export certificate to .p12
# In Keychain Access:
# 1. Select your distribution certificate
# 2. File → Export Items
# 3. Save as .p12 with a password

# Base64 encode the certificate
base64 -i YourCertificate.p12 -o certificateb64.txt
# Copy contents of certificateb64.txt to CERTIFICATES_P12 secret

# Base64 encode the provisioning profile
base64 -i YourProfile.mobileprovision -o profileb64.txt
# Copy contents of profileb64.txt to PROVISIONING_PROFILE secret
```

The App Store profile has to be created after every capability the app's entitlements ask for is on the App ID (today: Sign In with Apple). A profile made before a capability was added fails the TestFlight and App Store builds; create a new one and update the secret.

### 3. Create App Store Connect API Key

1. Go to [App Store Connect](https://appstoreconnect.apple.com/)
2. Users and Access → Keys
3. Generate a new API key with App Manager role
4. Download the .p8 file
5. Note the Key ID and Issuer ID
6. Base64 encode the .p8 file and add to secrets

### 4. Install Fastlane (Local Development)

```bash
# Install Ruby dependencies
bundle install

# Run Fastlane lanes locally
bundle exec fastlane build    # Build for testing
bundle exec fastlane test     # Run tests
bundle exec fastlane beta     # Deploy to TestFlight
bundle exec fastlane release  # Deploy to App Store
```

SPM packages are resolved automatically by xcodebuild — no separate dependency install step is needed.

## Tools Used

- **GitHub Actions**: CI/CD orchestration
- **Fastlane**: iOS automation (building, signing, deploying)
- **Swift Package Manager**: Dependency management (built into Xcode)
- **xcodebuild**: Building and archiving iOS apps
- **TestFlight**: Beta testing platform
- **App Store Connect**: App distribution and management
- **Ruby**: 4.0.1 (for Fastlane runtime)
- **macOS Runner**: macOS-26 (GitHub Actions runner)

## Local Development

All commands below must be run from `apps/ios/`:

```bash
cd apps/ios
```

### Building the App
Using Fastlane (recommended):
```bash
bundle exec fastlane build
```

Using xcodebuild directly:
```bash
xcodebuild build \
  -project Cove.xcodeproj \
  -scheme Cove \
  -sdk iphonesimulator
```

### Running Tests
Using Fastlane (recommended):
```bash
bundle exec fastlane test
```

Using xcodebuild directly:
```bash
xcodebuild test \
  -project Cove.xcodeproj \
  -scheme Cove \
  -destination 'platform=iOS Simulator,name=iPhone 17 Pro'
```

### Deploying with Fastlane
```bash
# Deploy to TestFlight (requires all secrets to be configured)
bundle exec fastlane beta

# Submit to App Store (specify version)
bundle exec fastlane release version:1.1.0
```

**Note:** Local deployments require proper configuration of environment variables and code signing certificates. It's recommended to use the GitHub Actions workflows for deployments.

## Troubleshooting

### Build Fails with Code Signing Error
- Verify all code signing secrets are correctly configured
- Check that provisioning profile matches the bundle identifier
- Ensure certificates haven't expired

### TestFlight Upload Fails
- Verify App Store Connect API credentials
- Check that the bundle identifier matches your App Store Connect app
- Ensure you have proper permissions in App Store Connect

### Build Number Already Exists
- TestFlight requires unique build numbers
- The auto-increment script should prevent this
- If it occurs, manually increment the build number

### SPM Package Resolution Fails
- In Xcode: **File → Packages → Resolve Package Versions**
- If that fails: **File → Packages → Reset Package Caches** (re-downloads all packages)
- On CI: clearing `~/Library/Caches/org.swift.swiftpm` and `DerivedData` forces a full re-resolution

## Best Practices

1. **Never commit sensitive data**: Certificates, keys, and profiles should only be in GitHub Secrets
2. **Use pull requests**: All code should go through PR review and linting checks
3. **Manual deployments**: TestFlight and App Store deployments are manually triggered for better control
4. **Test on main**: Main branch automatically builds and tests to catch integration issues early
5. **Test before releasing**: Use TestFlight builds for thorough testing before App Store submission
6. **Follow semantic versioning**: Major.Minor.Patch (e.g., 1.2.3)
7. **Document changes**: Include clear release notes in GitHub releases created by TestFlight workflow
8. **Monitor build numbers**: Ensure they increment correctly to avoid conflicts

## References

- [Fastlane Documentation](https://docs.fastlane.tools/)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [Apple Developer Portal](https://developer.apple.com/)
- [App Store Connect](https://appstoreconnect.apple.com/)
- [Swift Package Manager](https://www.swift.org/documentation/package-manager/)
