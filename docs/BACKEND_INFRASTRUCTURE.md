# Backend Infrastructure

> **Status:** Phases 0–3 complete. The cluster is fully bootstrapped and running. `cove-api`, `cove-media`, `cove-catalog`, `cove-directory` and `cove-user` run in `cove-staging` and `cove-prod` behind the Cloudflare Tunnel. Epic #393 renamed `cove-image` to `cove-media` (#414) and split `cove-item` into `cove-catalog` and `cove-directory` (#413), and both environments were cut over in `danicajiao/homelab#73`. Guest browsing (epic #430) adds guest profiles to `cove-user` and the `X-Cove-Guest` header to the gateway; see [Guest identity](#guest-identity). Verification levels (epic #470) add confirmations to `cove-directory` and each page's `verification` to business, place and item detail; see [Data Model: Verification levels](DATA_MODEL.md#verification-levels). Firebase Storage and Firestore have been retired; all structured data is served from Postgres via the cove-api gateway. Deploys are automated (epic #540): every push build deploys to staging, migrations run in an Argo CD PreSync Job, and prod is promoted through a homelab PR; see [CD - Services](CI_CD_WORKFLOWS.md#5-cd---services-cd-servicesyml) and [Database Migrations](DATABASE_MIGRATIONS.md#how-migrations-deploy).

## Contents

- [Architecture](#architecture)
- [Platform layer (installed, Phase 0)](#platform-layer-installed-phase-0)
- [Repo structure](#repo-structure)
- [Service naming](#service-naming)
- [Token validation strategy](#token-validation-strategy)
- [Container images](#container-images)
- [Migration phases](#migration-phases)
- [Manifest conventions](#manifest-conventions)
- [K3s → GKE migration path](#k3s--gke-migration-path)
- [References](#references)

---

## Architecture

> The backend runs on a personal K3s cluster (zero hosting cost), exposed via Cloudflare Tunnel, managed GitOps with Argo CD. Manifests are written to run on GKE unchanged if the cluster needs to move to the cloud.

```mermaid
flowchart TD
    iOS["iOS App"]
    iOS -->|"Firebase ID token<br/>Authorization: Bearer"| CF["api.coveapp.dev<br/>Cloudflare Tunnel — no open ports"]
    CF --> API["cove-api · K3s pod<br/>cove-staging / cove-prod<br/>validates ID token via Firebase Admin SDK,<br/>routes by path prefix"]
    API -->|"/images/*"| IMG["cove-media"]
    API -->|"/i/*"| IMGPROXY["imgproxy<br/>image transforms"]
    API -->|"/discovery · /categories · /items · /items/*"| CATALOG["cove-catalog"]
    API -->|"/businesses · /places · /cities/*<br/>/items/{id}/confirmations<br/>(/producers/* deprecated alias)"| DIRECTORY["cove-directory"]
    API -->|"/users/* · /recommendations/*"| USER["cove-user"]
```

Firebase Auth is the only GCP dependency in the request path. There is no GCP API Gateway, no Cloud Run, no Cloud SQL.

---

## Platform layer (installed, Phase 0)

The cluster runs on a single-node K3s machine (AMD Ryzen 9600X, 64 GB RAM). Every operator is managed by Argo CD watching the [`homelab`](https://github.com/danicajiao/homelab) repo.

| Operator | Purpose | Namespace |
|---|---|---|
| Argo CD | GitOps reconciler — watches `homelab` repo, applies changes | `argocd` |
| External Secrets Operator | Syncs GCP Secret Manager → K8s Secrets | `external-secrets` |
| CloudNativePG (CNPG) | Manages Postgres `Cluster` CRDs | `cnpg-system` |
| Garage | S3-compatible object storage (`cove-media`, `postgres-backups`, `loki` buckets) | `garage` |
| imgproxy | On-the-fly image resizing and re-encoding from Garage S3 sources | `cove-staging` / `cove-prod` |
| kube-prometheus-stack | Prometheus + Grafana + Alertmanager | `monitoring` |
| Loki + Alloy | Log aggregation (Alloy tails pod logs → Loki, 14d retention) | `monitoring` |
| Cloudflare Tunnel | Exposes `api.coveapp.dev` → cluster without open ports | `cloudflare-tunnel` |

### Secrets

All real secret values live in **GCP Secret Manager**, split across two projects:

| Project | Secrets for |
|---|---|
| `cove-6a685` | Cove workloads — Garage `cove-media` credentials, service API keys, the `cove_migrator` database password (`cove-db-migrator-password-staging` / `-prod`) |
| `homelab-495921` | Homelab infra — Grafana admin password, Cloudflare Tunnel credentials, Loki Garage credentials |

**Consumer-owns rule:** a secret lives in the GCP project of whatever workload consumes it. The ESO `ClusterSecretStore` for each project (`gcp-cove`, `gcp-homelab`) bridges GCP SM to K8s Secrets via `ExternalSecret` manifests in the relevant namespace.

---

## Repo structure

All buildable units live in this repo (`danicajiao/cove`). Deployment manifests live in a separate repo (`danicajiao/homelab`) that Argo CD watches.

```
danicajiao/cove                 ← all source code and docs
│
├── apps/
│   ├── ios/                    ← Swift / SwiftUI iOS app
│   └── web/                    ← (planned)
│
├── services/
│   ├── cove-api/               ← cove-api gateway service (Phase 1, deployed)
│   ├── cove-media/             ← cove-media service (Phase 2, deployed)
│   ├── cove-catalog/           ← categories, items and discovery (Phase 3; split out of cove-item in #413)
│   ├── cove-directory/         ← businesses, places, market vendors and cities (split out of cove-item in #413)
│   └── cove-user/              ← user profiles + recommendations service (Phase 3, complete)
│
├── packages/                   ← shared Go modules (entity, imgproxy)
├── deploy/
│   ├── cove-migrate/           ← migration + seed image (Dockerfile, entrypoint, smoke test)
│   └── gar/                    ← GAR cleanup policy
├── scripts/                    ← migration-order, migrate-fresh.sh, seed.sh, check-migration-versions.sh
├── seeds/                      ← demo data for staging and local databases (never prod)
└── docs/

danicajiao/homelab              ← cluster infra (GitOps source for Argo CD)
│
├── infra/                      ← platform operators (one directory per operator)
│   ├── argocd/
│   ├── external-secrets/
│   ├── cnpg/
│   ├── garage/
│   ├── kube-prometheus-stack/
│   ├── loki/
│   ├── alloy/
│   └── cloudflare-tunnel/
│
├── apps/cove/                  ← Cove K8s manifests
│   ├── base/                   ← shared Deployments, Services, etc.
│   ├── components/             ← migrate (PreSync Job) and seed (PostSync Job, staging only)
│   └── overlays/
│       ├── staging/            ← cove-staging namespace, staging image tags
│       └── prod/               ← cove-prod namespace, prod image tags
│
└── argocd/                     ← Argo CD Application manifests (app-of-apps)
```

### Build approach

Each service is built independently — no unified build tool required at this scale. The pattern:

- **Each service has its own `Dockerfile`** at `services/cove-<service>/Dockerfile`; the migration image is `deploy/cove-migrate/Dockerfile`
- **GitHub Actions** runs when any service, shared package or migration input changes, and then rebuilds every image so they all share one `sha-<commit>` tag (see `.github/workflows/ci-services.yml`). `cd-services.yml` deploys that tag
- **iOS** keeps its existing Fastlane CI lane
- **Local development** runs the Go binary directly (`go run ./cmd/...`) — no Docker builds required locally

---

## Service naming

Services drop the `-svc` suffix. The pod, K8s Service, and image name are all the same:

| Service | What it does | Phase |
|---|---|---|
| `cove-api` | BFF gateway — validates Firebase token, routes to backend services | Phase 1 (deployed) |
| `cove-media` | Image upload (`POST /images`), signed-URL serving (`GET /images/{filename}/url`), normalization to WebP, content-addressed storage in Garage | Phase 2 (deployed) |
| `cove-catalog` | Categories, items (with sale prices), signals, `GET /discovery`, `GET /items/{id}` (with the item's `verification`) and `GET /items?business_id=` (a business's items). Owns the `catalog` schema | Phase 3 (split out in #413); item verification in #473 |
| `cove-directory` | Businesses, places, market vendors and cities: `GET /businesses/{id}` (`GET /producers/{id}` is a deprecated alias), `GET /places/{id}` (with the operator's other locations), and for Home `GET /places` (nearby places), `GET /businesses` (businesses with at least one signal) and `GET /cities/nearest` (the header photo). Business and place pages return their `verification`, and `POST /businesses/{id}/confirmations`, `/places/{id}/confirmations` and `/items/{id}/confirmations` record "Confirm details". Owns the `directory` schema | Split out of `cove-item` in #413; businesses in #459; Home lists and cities in #499; confirmations in #472 |
| `cove-user` | User profiles (including guest profiles), interests, `GET /recommendations/categories`, `POST /users/me/activity`. The same binary runs `cove-user cleanup-guests` | Phase 3 (complete) |

In Kubernetes, each service runs as a `Deployment` in `cove-staging` or `cove-prod`, with a matching `Service` of the same name. `cove-user` also has a daily `CronJob` that runs `cleanup-guests` (see [Guest identity](#guest-identity)).

---

## GitHub Actions → GCP authentication (Workload Identity Federation)

GitHub Actions workflows that push container images to Artifact Registry authenticate to GCP using **Workload Identity Federation (WIF)** — no long-lived service account JSON key is stored anywhere.

### How it works

Instead of a key file, GCP trusts GitHub's identity provider directly. When a workflow job starts, GitHub issues it a signed JWT proving "I am a job in repo `danicajiao/cove`, on branch `main`". GCP verifies that signature against GitHub's public OIDC endpoint and exchanges it for a short-lived access token (1 hour). When the job ends the token is already expired — nothing to rotate or leak.

```
GitHub Actions job
    │  OIDC token: "repo:danicajiao/cove, ref:refs/heads/main"
    │  signed by GitHub's identity provider
    ▼
GCP Workload Identity Federation
    │  verifies signature + checks attribute conditions
    │  (only danicajiao/cove on main can impersonate this SA)
    ▼
Short-lived GCP access token (expires in 1 hour)
    │
    ▼
Artifact Registry push (us-central1-docker.pkg.dev/cove-6a685/services/*)
```

### One-time GCP setup

Run these commands once in your terminal (requires `gcloud` CLI authenticated as a project owner):

```bash
PROJECT_ID="cove-6a685"
PROJECT_NUMBER=$(gcloud projects describe $PROJECT_ID --format="value(projectNumber)")
POOL_ID="github-actions"
PROVIDER_ID="github"
SA_NAME="github-actions-ci"
REPO="danicajiao/cove"

# 1. Create the Workload Identity Pool
gcloud iam workload-identity-pools create $POOL_ID \
  --project=$PROJECT_ID \
  --location=global \
  --display-name="GitHub Actions"

# 2. Add GitHub as an OIDC provider inside that pool
gcloud iam workload-identity-pools providers create-oidc $PROVIDER_ID \
  --project=$PROJECT_ID \
  --location=global \
  --workload-identity-pool=$POOL_ID \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
  --attribute-condition="assertion.repository=='${REPO}'"

# 3. Create the service account CI will impersonate
gcloud iam service-accounts create $SA_NAME \
  --project=$PROJECT_ID \
  --display-name="GitHub Actions CI"

# 4. Grant the service account permission to push to Artifact Registry
gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:${SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com" \
  --role="roles/artifactregistry.writer"

# 4b. Let it move tags on the services repo. CD moves staging-current on every
#     staging deploy, and writer can add a tag but not move or delete one.
gcloud iam roles create artifactRegistryTagMover --project=$PROJECT_ID \
  --title="Artifact Registry tag mover" \
  --permissions=artifactregistry.tags.update,artifactregistry.tags.delete --stage=GA
gcloud artifacts repositories add-iam-policy-binding services \
  --project=$PROJECT_ID --location=us-central1 \
  --member="serviceAccount:${SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com" \
  --role="projects/${PROJECT_ID}/roles/artifactRegistryTagMover"

# 5. Allow the GitHub Actions identity to impersonate the service account
gcloud iam service-accounts add-iam-policy-binding \
  "${SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com" \
  --project=$PROJECT_ID \
  --role="roles/iam.workloadIdentityUser" \
  --member="principalSet://iam.googleapis.com/projects/${PROJECT_NUMBER}/locations/global/workloadIdentityPools/${POOL_ID}/attribute.repository/${REPO}"
```

### Get the values for GitHub repository variables

After running the commands above, retrieve the two values needed by the workflow:

```bash
# WIF_PROVIDER — paste this into GitHub → Settings → Variables → WIF_PROVIDER
echo "projects/${PROJECT_NUMBER}/locations/global/workloadIdentityPools/${POOL_ID}/providers/${PROVIDER_ID}"

# WIF_SERVICE_ACCOUNT — paste this into GitHub → Settings → Variables → WIF_SERVICE_ACCOUNT
echo "${SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com"
```

These go in **Variables** (not Secrets) in GitHub → Settings → Secrets and variables → Actions → Variables tab. They are not sensitive — they identify the WIF pool, not a credential.

---

## Token validation strategy

**Decision: trust the gateway, propagate UID via header.**

`cove-api` is the only service that validates Firebase ID tokens. After successful validation it forwards the caller's UID to downstream services as an `X-Cove-Uid` HTTP header, and whether the caller is a guest as `X-Cove-Guest`. Downstream services (`cove-media`, `cove-catalog`, `cove-directory`, `cove-user`) read the headers and trust them — they do not re-validate the Bearer token.

```
iOS App
  │  Authorization: Bearer <Firebase ID token>
  ▼
cove-api
  │  validates token via Firebase Admin SDK
  │  X-Cove-Uid: <uid>          ← injected
  │  X-Cove-Guest: true|false   ← injected, from the token's sign-in provider
  ▼
cove-media / cove-catalog / cove-directory / cove-user
     reads X-Cove-Uid (and X-Cove-Guest) from headers, no Firebase SDK required
```

### Why this is safe

Downstream services are never exposed to public traffic. They are reachable only via in-cluster Kubernetes Service DNS (`cove-media.cove-staging.svc.cluster.local`). An attacker on the public internet cannot send a forged `X-Cove-Uid` or `X-Cove-Guest` header — they can only reach `cove-api` via Cloudflare Tunnel, and `cove-api` overwrites both headers on every request regardless of what the client sent (and removes them on unauthenticated requests).

NetworkPolicy manifests (added in `danicajiao/homelab#25`) enforce this at the cluster level: downstream services only accept traffic from `cove-api`, not from arbitrary pods. (Note: K3s ships with flannel, which does not enforce NetworkPolicy — these manifests are declarative intent that becomes active if the cluster migrates to a policy-enforcing CNI such as Cilium or Calico.)

### Implementation pattern

`cove-api` — `uidProxy` wraps `httputil.NewSingleHostReverseProxy` and calls `covauth.SetIdentityHeaders` (`internal/auth/middleware.go`) before forwarding. It sets both identity headers from the context the auth middleware filled in, so client-supplied values are always replaced:

```go
func SetIdentityHeaders(r *http.Request) {
    uid, ok := UIDFromContext(r.Context())
    if !ok {
        r.Header.Del(HeaderUID)
        r.Header.Del(HeaderGuest)
        return
    }
    r.Header.Set(HeaderUID, uid)
    r.Header.Set(HeaderGuest, strconv.FormatBool(IsGuestFromContext(r.Context())))
}
```

Downstream service middleware (`UIDMiddleware` in each service — replaces Firebase Admin SDK token validation):

```go
func UIDMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Header.Get("X-Cove-Uid") == "" {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusUnauthorized)
            _, _ = w.Write([]byte(`{"error":"unauthorized"}`))
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

### Guest identity

Guests are Firebase anonymous users. The auth middleware in `cove-api` marks a caller as a guest when the token's sign-in provider (`firebase.sign_in_provider`) is `anonymous`, and `X-Cove-Guest` is always `true` or `false` on an authenticated request. A missing header counts as `false`.

`cove-user` enforces what guests can do:

- **Guest profiles.** `POST /users/me` without a username (or with no body) creates a guest profile: `is_guest = true` and a null `username`. Anyone else must send a username. `PATCH /users/me` sets the username once a guest links a real login, which keeps the same Firebase UID.
- **Account-required routes.** `AccountRequiredMiddleware` answers favorites and follows (`/users/me/favorites*`, `/users/me/follows*`) with 403 `{"error":"account_required"}` for a guest. Interests, activity and recommendations work for guests.
- **Linked guests.** When a stored guest's request arrives with `X-Cove-Guest: false`, the guest has linked a login and `cove-user` clears `is_guest`.
- **Last seen.** `TouchLastSeen` middleware updates `profile.users.last_seen_at` on authenticated requests, at most once a day per user.
- **Cleanup.** `cove-user cleanup-guests` (`internal/cleanup/guests.go`) deletes guests with no username whose `last_seen_at` is more than `GuestIdleDays` (30) days old, then exits. Their interests, flags and activity go with them through `ON DELETE CASCADE`. A daily `CronJob` in the homelab repo runs it at 03:30 America/Denver (`apps/cove/base/cove-user/cronjob-cleanup-guests.yaml`, added in `danicajiao/homelab#77`). The prod overlay keeps it suspended until the guest browsing epic is promoted to `cove-prod`.

`cove-directory` has its own `AccountRequiredMiddleware` on the confirm routes (`POST /businesses/{id}/confirmations`, `/places/{id}/confirmations` and `/items/{id}/confirmations`), which answer a guest the same way. The gateway doesn't block guests itself. It sends `/items/{id}/confirmations` to `cove-directory`, while every other `/items/*` path goes to `cove-catalog`: chi picks the most specific route, so the order they're registered in doesn't matter.

Firebase App Check and rate limits for anonymous sign-ins are out of scope for now.

### When to revisit

Revisit if any of the following change:

- A downstream service gains a public ingress (even temporarily)
- The cluster moves to multi-tenant infrastructure (GKE, shared node pools)
- A security audit flags lateral movement risk within the cluster

At that point, replacing the `X-Cove-Uid` header with an internal JWT signed by a cluster secret provides defence-in-depth without requiring the Firebase Admin SDK in every downstream service.

---

## Container images

Images are stored in Google Artifact Registry, in the Docker repository `services` (project `cove-6a685`, location `us-central1`):

```
us-central1-docker.pkg.dev/cove-6a685/services/cove-api:sha-<commit>
us-central1-docker.pkg.dev/cove-6a685/services/cove-media:sha-<commit>
us-central1-docker.pkg.dev/cove-6a685/services/cove-catalog:sha-<commit>
us-central1-docker.pkg.dev/cove-6a685/services/cove-directory:sha-<commit>
us-central1-docker.pkg.dev/cove-6a685/services/cove-user:sha-<commit>
us-central1-docker.pkg.dev/cove-6a685/services/cove-migrate:sha-<commit>
```

`ci-services.yml` builds every package on pushes to `main` and `integration/**` and tags it `sha-<full commit>` (never `latest`), so every deployed version is traceable. Each build is one Docker image manifest (`provenance: false`). Builds from before #541 are an OCI index plus an untagged image and an untagged attestation, so they show as three versions. `cd-services.yml` deploys the images and tags them for the cleanup policy. A staging deploy moves `staging-current` to the deployed version, so exactly one version per package has it; the homelab "Deploy cove … to staging" commits are the staging history. A promotion adds a dated `prod-<YYYYMMDD-HHMMSS>` (UTC) tag when its PR opens, and those stay as the release record. See [CD - Services](CI_CD_WORKFLOWS.md#5-cd---services-cd-servicesyml).

### Repository settings: cleanup policy

**The repository isn't managed by IaC.** Neither this repo nor `danicajiao/homelab` has Terraform or similar for it; its settings are applied with `gcloud` by someone with `roles/artifactregistry.repoAdmin` (or Owner) on `cove-6a685`. The CI service account has `writer` (push and add tags) and `artifactRegistryTagMover` on this repo (move and delete tags), but can't change these settings.

**Cleanup policy:** [`deploy/gar/cleanup-policy.json`](../deploy/gar/cleanup-policy.json).

| Policy | Action | Keeps or deletes |
|---|---|---|
| `keep-recent` | Keep | The 5 newest versions of each package |
| `keep-deployed` | Keep | Versions tagged `staging-current` (what staging runs now) or `prod-*` (everything prod has run) |
| `delete-rest` | Delete | Every other version older than 7 days, tagged or not |

A keep policy wins over a delete policy. The 7-day grace leaves time to deploy or promote a fresh build before cleanup can reach it. GAR runs cleanup in a background job about once a day.

A "version" is one manifest. Builds from before #541 are three versions each (index, image, attestation), so for those the 5 newest versions cover one or two builds. Since #541 each build is one version.

**Tags are not immutable, on purpose.** GAR won't delete a tagged version while immutable tags are on, and every build carries a `sha-` tag, so with immutability the cleanup policy could only remove untagged leftovers. Mutable tags are also what lets CD move `staging-current`. Nothing moves a `sha-` or `prod-` tag: `ci-services.yml` skips the build and push when `sha-<commit>` already exists, and promotions add a new dated `prod-` tag each time.

**Applying them, in this order:**

1. **Tag what's deployed now.** Before any policy can delete, the version staging runs must carry `staging-current` and every version prod runs a `prod-` tag. CD tags versions as it deploys them; anything deployed before CD (or by hand) needs one added:

   ```bash
   REG=us-central1-docker.pkg.dev/cove-6a685/services
   TS=$(date -u +%Y%m%d-%H%M%S)
   # For every PACKAGE and the SHA_TAG the overlay pins (read them from
   # homelab's apps/cove/overlays/<env>/kustomization.yaml):
   # Braces matter in zsh: "$p:sha-..." would be read as a :s modifier.
   gcloud artifacts docker tags add "${REG}/${PACKAGE}:${SHA_TAG}" "${REG}/${PACKAGE}:prod-${TS}"
   ```

2. **Dry-run the policy:**

   ```bash
   gcloud artifacts repositories set-cleanup-policies services \
     --project=cove-6a685 --location=us-central1 \
     --policy=deploy/gar/cleanup-policy.json --dry-run
   ```

3. **Check the dry run.** Dry-run results are only logged when Data Write audit logs are on for Artifact Registry (IAM & Admin → Audit logs → Artifact Registry API → Data write). Turn that on first. Then, after the next background run (up to a day), list what it would delete:

   ```bash
   gcloud logging read 'protoPayload.serviceName="artifactregistry.googleapis.com" AND protoPayload.request.parent="projects/cove-6a685/locations/us-central1/repositories/services/packages/-" AND protoPayload.request.validateOnly=true' \
     --resource-names="projects/cove-6a685" --project=cove-6a685
   ```

   None of these may be in the list: a version tagged `staging-current` or `prod-*`, or any of a package's 5 newest versions. GAR never deletes an image a parent manifest still references, so the untagged image inside a kept pre-#541 index is safe; it goes once its index is deleted. If the dry run would delete something it shouldn't, fix the policy before going on.

4. **Enforce it:**

   ```bash
   gcloud artifacts repositories set-cleanup-policies services \
     --project=cove-6a685 --location=us-central1 \
     --policy=deploy/gar/cleanup-policy.json --no-dry-run
   ```

To read the current settings:

```bash
gcloud artifacts repositories describe services --project=cove-6a685 --location=us-central1
gcloud artifacts repositories list-cleanup-policies services --project=cove-6a685 --location=us-central1
gcloud artifacts docker images list us-central1-docker.pkg.dev/cove-6a685/services --include-tags
```

---

## Migration phases

Each phase is independently shippable. The iOS app is updated incrementally — it never calls a service that isn't deployed.

### Phase 0 — Foundations ✅ complete

- K3s cluster running with Argo CD, ESO, CNPG, Garage, kube-prometheus-stack, Loki, Alloy, Cloudflare Tunnel
- `api.coveapp.dev` resolves to a placeholder response
- `cove-staging` and `cove-prod` namespaces exist, Argo CD overlays wired up
- iOS app still calls Firebase directly — no behavior change

### Phase 1 — Gateway ✅ complete

- Deploy `cove-api` to `cove-staging` and `cove-prod` behind Cloudflare Tunnel
- iOS `CoveAPIClient` sends Firebase ID Token on all requests via `FirebaseAuthMiddleware`
- Gateway validates token, returns typed responses defined in `openapi.yaml`
- iOS app routes all cove-api calls through `CoveAPIClient`; Firebase SDK still used directly for Auth, Firestore, and Storage
- Smoke test: `CoveAPIClient.shared.health()` returns a `HealthResponse` with `status == "ok"`

### Phase 2 — Image service ✅ complete

- `cove-media` deployed to `cove-staging` and `cove-prod`
- `POST /images` — accepts JPEG/PNG/WebP, normalizes to WebP quality 90, strips EXIF (including GPS), stores content-addressed object in the environment's Garage bucket (`images/<sha256>.webp`)
- `GET /images/{filename}/url` — generates a short-lived HMAC-SHA256 signed imgproxy URL (1 hr TTL); interim mechanism until `cove-catalog` embeds pre-signed URLs in Phase 3
- `cove-api` proxies `/images/*` to `cove-media` and `/i/*` to imgproxy
- iOS app loads all images via `CoveAPIClient.imageURL(filename:width:height:)` through the `ImageRepository` protocol; `CoveAPIImageRepository` is the active implementation
- Firebase Storage fully retired; `FirebaseStorage` unlinked from the iOS Xcode target
- Firestore `products.defaultImageURL` and `brands.imageURL` now store Garage keys (`images/<sha256>.webp`) instead of `gs://` URLs

### Phase 3 — Data services ✅ complete

See [Data Model](DATA_MODEL.md) for the canonical schema (business / place / item / signals) and the rest of the model.

- Provision a single CNPG `Cluster` (`cove-db`, with PostGIS + ltree) hosting the `cove` database with three schemas: `directory`, `catalog`, and `profile`. The `directory` schema (businesses + places) was pre-positioned for a future `cove-directory` service — no service owned it in Phase 3. PostGIS enables radius-based discovery queries.
- `profile.user_flags` migration added to `cove-db`
- Deploy `cove-catalog` (item ingestion, `GET /discovery` endpoint) and `cove-user` (user profiles, interests, `GET /recommendations/categories`, `POST /users/me/activity`) to `cove-staging`, then to `cove-prod` once the integration branch merged to `main` (prod promotion is now `cd-services.yml`'s `promote` action)
- Postgres replaces Firestore for all structured data; cross-schema foreign keys preserve referential integrity for user-centric features (favorites, follows, interests)
- iOS app calls `api.coveapp.dev/discovery`, `api.coveapp.dev/recommendations/*`, `api.coveapp.dev/users/*`, and `api.coveapp.dev/categories`
- Firestore retired upon completion

### Phase 4 (planned) — Self-serve directory

`cove-directory` exists since #413 and owns the `directory` schema. Its early demo data came from migrations; new demo data goes in `seeds/` (see [Seed data](DATABASE_MIGRATIONS.md#seed-data)). Not yet planned in detail; tracked separately. Scope:

- Self-serve onboarding flow (business + place, business/individual verification)
- Business and place profile management, including a market's vendors; trust-signal verification
- Claiming a page and suggested edits. Verification levels already read `claimed_at` and `directory.upheld_reports` (epic #470), which are set by hand until these ship
- Business-facing dashboard API (separate iOS/web surface)

---

## Manifest conventions

Follow these in every service manifest:

- **Always set resource requests and limits** — required for Prometheus to track resource usage; also required by GKE Autopilot if the cluster ever migrates
- **Externalize all config** via `ConfigMap` and `Secret` — no hardcoded endpoints or credentials in images
- **Use Kustomize overlays** for environment differences (image tag, replica count, resource limits)
- **Never hardcode namespace** in base manifests — Kustomize overlays set `namespace:` at the overlay level
- **One Deployment per service** — no sidecars except where explicitly justified (e.g., a metrics exporter)

---

## K3s → GKE migration path

K3s uses the same Kubernetes API as GKE — manifests written today run on GKE unchanged. If the cluster ever needs to move:

1. Images are already in Google Artifact Registry — no changes
2. Provision a GKE cluster
3. Apply existing Kustomize configs with a new `overlays/gke/` overlay
4. Update Cloudflare Tunnel to point at the GKE cluster's internal Service
5. Decommission K3s

---

## References

- [Postgres Primer](POSTGRES_PRIMER.md) — indexes, JSONB, full-text search, ltree, PostGIS
- [Data Model](DATA_MODEL.md) — the canonical data model (entities, trust layer, schemas, discovery query)
- [iOS App Architecture](IOS_APP_ARCHITECTURE.md) — current iOS app structure and Firebase usage
