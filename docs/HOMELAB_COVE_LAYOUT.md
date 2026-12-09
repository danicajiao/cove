# Cove Infrastructure Layout in Homelab

> Cove's backend services and the platform operators they depend on live in the [`homelab`](https://github.com/danicajiao/homelab) repo, alongside other K3s tenants. This doc is a pointer; runbooks and operational details live in `homelab/docs/`.

## Why homelab and not a dedicated repo

Originally planned as a separate `cove-infra` repo, then consolidated into homelab because:

- **One cluster → one GitOps source of truth.** Splitting GitOps for the same cluster across two repos creates coordination headaches around shared platform components.
- **Shared platform operators deduplicate across tenants.** Argo CD, External Secrets Operator, CloudNativePG, Garage, the observability stack — all installed once, used by every tenant.
- **Argo CD bootstrap is a one-time, cluster-wide concern**, not a per-product one.

If Cove ever migrates off the home K3s cluster (e.g., to GKE), the `apps/cove/` subtree and the cove-relevant pieces of `infra/` carve out cleanly into a new repo. No design choice today blocks that path.

## Where Cove sits in homelab

```
homelab/
├── apps/
│   ├── gaming/
│   │   └── minecraft/                    # separate tenant, not Cove
│   └── cove/
│       ├── base/                         # cove-api (P1), cove-media + imgproxy (P2), cove-catalog + cove-directory + cove-user (P3), cove-db (CNPG cluster + cove-db-migrator secret); each in its own subdir
│       ├── components/
│       │   ├── migrate/                  # cove-migrate PreSync Job: migrations before every sync
│       │   └── seed/                     # cove-seed PostSync Job: demo data, staging only
│       └── overlays/
│           ├── staging/                  # → cove-staging namespace; includes migrate + seed
│           └── prod/                     # → cove-prod namespace; adds migrate with its first CD promotion (danicajiao/cove#553)
├── infra/                                # cluster-wide platform operators
│   ├── argocd/
│   ├── external-secrets/
│   ├── cnpg/
│   ├── garage/
│   ├── kube-prometheus-stack/
│   ├── loki/
│   ├── alloy/
│   └── cloudflare-tunnel/
└── argocd/                               # Argo CD Application manifests (app-of-apps roots)
    ├── root.yaml                         # applied directly; not listed in kustomization.yaml
    ├── kustomization.yaml                # lists every child Application below
    ├── argocd-self.yaml
    ├── cert-manager.yaml
    ├── external-secrets.yaml
    ├── cnpg.yaml
    ├── cnpg-barman-plugin.yaml
    ├── garage.yaml
    ├── kube-prometheus-stack.yaml
    ├── loki.yaml
    ├── alloy.yaml
    ├── cloudflare-tunnel.yaml
    ├── minecraft.yaml
    ├── apps-cove-staging.yaml
    └── apps-cove-prod.yaml
```

`apps/` is per-tenant per-environment. `infra/` is cluster-singleton platform components. `argocd/` is the app-of-apps tree Argo CD reconciles against.

## Service source (in the cove monorepo)

Backend services live in the `danicajiao/cove` monorepo under `services/cove-<name>/`, **not** in separate repos. The `ci-services.yml` workflow builds each service's container image and pushes it to GAR; `homelab` declares how those images run.

| Service | Path in `danicajiao/cove` | Phase | Deployment | Implementation issue |
|---|---|---|---|---|
| `cove-api` | `services/cove-api/` | 1 | staging + prod | [danicajiao/cove#229](https://github.com/danicajiao/cove/issues/229) |
| `cove-media` | `services/cove-media/` | 2 | staging + prod | [danicajiao/cove#238](https://github.com/danicajiao/cove/issues/238), renamed in [danicajiao/cove#414](https://github.com/danicajiao/cove/issues/414) |
| `imgproxy` | upstream image; HMAC signing helper in `packages/imgproxy/` | 2 | staging + prod | — |
| `cove-catalog` | `services/cove-catalog/` | 3 | staging + prod | [danicajiao/cove#321](https://github.com/danicajiao/cove/issues/321), split in [danicajiao/cove#413](https://github.com/danicajiao/cove/issues/413) |
| `cove-directory` | `services/cove-directory/` | 3 | staging + prod | [danicajiao/cove#413](https://github.com/danicajiao/cove/issues/413) |
| `cove-user` | `services/cove-user/` | 3 | staging + prod | [danicajiao/cove#322](https://github.com/danicajiao/cove/issues/322) |

`cove-api` shipped in Phase 1; `cove-media` (then `cove-image`) and `imgproxy` in Phase 2; `cove-user` and `cove-item` in Phase 3. Epic [danicajiao/cove#393](https://github.com/danicajiao/cove/issues/393) split `cove-item` into `cove-catalog` and `cove-directory`, renamed `cove-image` to `cove-media`, and cut both environments over in one homelab PR ([danicajiao/homelab#73](https://github.com/danicajiao/homelab/pull/73)). The `cove-api` and `cove-media` issue links predate the monorepo decision and reference the original separate-repo planning tickets.

Each service has a matching CNPG role bootstrapped in `apps/cove/base/cove-db/cluster.yaml` (`cove_catalog`, `cove_directory`, `cove_user`). Services still connect as the `app` user.

Both overlays must have an `images:` entry for every package (the five services and `cove-migrate`), or cove's `cd-services.yml` stops before writing anything. It sets each entry's `newTag: sha-<commit>`: straight on homelab `main` for staging, through a `deploy/cove-prod-sha-<short>` PR for prod. Pushes to `main` come from the `cove-cd` GitHub App, the only non-admin bypass actor on homelab's branch ruleset, and the workflow refuses to change any file but the staging overlay. See [CD - Services](CI_CD_WORKFLOWS.md#5-cd---services-cd-servicesyml).

## Migrations and seed data

Migrations and seeds run as Argo CD hooks from the `cove-migrate` image, which the overlay pins with the services:

- **`components/migrate`** is a PreSync Job: before each sync applies anything else, it migrates every service up in [`scripts/migration-order`](../scripts/migration-order). A failure ends the sync Failed and the old pods keep serving.
- **`components/seed`** is a PostSync Job, staging only: after the rollout, it applies [`seeds/`](../seeds/README.md) with `COVE_SEED_ENV=staging`.
- Both connect as the `cove_migrator` login through the `cove-db-migrator` secret (`base/cove-db/external-secret-migrator.yaml`, password from GCP Secret Manager), acting as `app`. `cluster.yaml` declares the role as a CNPG managed role.

The Job headers in homelab cover when a hook doesn't run (self-heal syncs, a change to the Job alone, and stale Argo CD operation state) and how to bring up a new environment. See [Database Migrations](DATABASE_MIGRATIONS.md#how-migrations-deploy) for the deploy flow, expand/contract, and recovering from a failed migration.

`cove-user` also runs as a daily `CronJob` (`apps/cove/base/cove-user/cronjob-cleanup-guests.yaml`, 03:30 America/Denver) that runs `cove-user cleanup-guests` with the same image to delete guest profiles idle for 30 days. It was added in [danicajiao/homelab#77](https://github.com/danicajiao/homelab/pull/77), and the prod overlay keeps it suspended until the guest browsing epic ([danicajiao/cove#430](https://github.com/danicajiao/cove/issues/430)) is promoted.

## Runbooks

Operational docs live in [`homelab/docs/`](https://github.com/danicajiao/homelab/tree/main/docs):

| Runbook | Covers |
|---|---|
| `argocd-install.md` | Argo CD bootstrap, app-of-apps pattern, day-2 ops |
| `cnpg-install.md` | CloudNativePG operator install and cluster provisioning |
| `external-secrets-install.md` | External Secrets Operator setup and secret stores |
| `garage-install.md` | Garage S3-compatible object storage install |
| `kube-prometheus-stack-install.md` | Prometheus + Grafana monitoring stack |
| `loki-install.md` | Loki log aggregation install |
| `node-setup.md` | K3s node provisioning and prerequisites |
| `commands.md` | Common cluster operations cheat sheet |

## See also

- [Backend Infrastructure](BACKEND_INFRASTRUCTURE.md) — overall stack and migration phases
- [iOS App Architecture](IOS_APP_ARCHITECTURE.md) — current iOS app structure
