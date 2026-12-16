# Cove Documentation

Welcome to the documentation for the Cove iOS app.

## 📖 Documentation Structure

### Getting Started
- **[Quick Start Guide](QUICK_START.md)** - Get the project building locally
  - Prerequisites and dependencies
  - Firebase configuration
  - Build and run instructions

### App
- **[Design System](DESIGN_SYSTEM.md)** - Color tokens, typography, spacing, radius, shadow, Figma↔Swift component mapping, and the Figma handoff (Ready for dev / Completed)
- **[App Architecture](IOS_APP_ARCHITECTURE.md)** - How the app is structured and how data flows
  - MVVM pattern and ViewModels
  - Authentication and navigation, including guest browsing and the sign-up sheet
  - Repository abstraction layer (CoveAPI implementations)
  - Firebase data model (historical; Firestore retired in Phase 3)

### CI/CD
- **[CI/CD Workflows](CI_CD_WORKFLOWS.md)** - All workflows, versioning, and deployment. [Interactive version](CI_CD_WORKFLOWS.html) (open in a browser)
  - Workflow overview and architecture
  - TestFlight and App Store deployment
  - Backend service CI (test, build, push to GAR) and CD (staging deploys, prod promotion through a homelab PR)
  - OpenAPI spec linting and migration checks (squawk, version numbering)
  - iOS releases and the prod API
  - Local Fastlane usage and troubleshooting

- **[Secrets Setup Guide](SECRETS_SETUP.md)** - Configuring GitHub secrets for CI/CD
  - Code signing certificates and provisioning profiles
  - App Store Connect API key
  - GitHub Personal Access Token
  - The `cove-cd` GitHub App and the other workflow secrets are listed in [CI/CD Workflows](CI_CD_WORKFLOWS.md#required-secrets)

### Backend Architecture
- **[Backend Infrastructure](BACKEND_INFRASTRUCTURE.md)** - K3s cluster, the `cove-api` gateway and guest identity headers, Cloudflare Tunnel, and migration phases (Phases 0–3 complete)
- **[Data Model](DATA_MODEL.md)** - The canonical data model: business/place/item entities, market vendors, listings and verification levels (confirmations, claims), the trust signal system, composite scoring, geospatial discovery, schemas, and the discovery query
- **[Architecture Map](architecture-map/README.md)** - Interactive map, committed at `docs/ARCHITECTURE_MAP.html` and rebuilt by the docs audit with `docs/architecture-map/generate.sh`: the app, gateway routes, each service's endpoints and the tables they read and write, with columns, keys and seed rows
- **[Decisions](DECISIONS.md)** - Why the model and architecture are the way they are: a short, dated record of decisions with links to the docs, issues and PRs that hold the detail
- **[Item Availability](ITEM_AVAILABILITY.md)** - Mostly planned: item kinds (goods, house-made, one of a kind), chain menus, secondhand items, brands and unknown makers, and visit lists. The place list on Item Details says which of the item view's rows are built (epic #569) and which are still planned. [Interactive version](ITEM_AVAILABILITY.html) (open in a browser)
- **[Homelab Layout for Cove](HOMELAB_COVE_LAYOUT.md)** - Where Cove's backend services, the migrate and seed Jobs, and platform operators live in the [`homelab`](https://github.com/danicajiao/homelab) repo

### Backend Reference
- **[Postgres Primer](POSTGRES_PRIMER.md)** - Schemas, indexes, EXPLAIN ANALYZE, transactions, JSONB, full-text search, and ltree — the concepts Cove's backend depends on
- **[Media Architecture](MEDIA_ARCHITECTURE.md)** - Image storage in Garage, on-the-fly transformation via imgproxy, the variant catalog, business upload normalization, signed-URL auth model, and Cloudflare caching
- **[Database Migrations](DATABASE_MIGRATIONS.md)** - Writing a migration (CI checks, timeouts), how deploys run migrations (PreSync Job, expand/contract), running golang-migrate by hand, setting up an empty database, seed data, the `cove_migrator` role, dirty-state recovery, per-service migration tables, and superuser boundary rules
- **[Category Taxonomy](CATEGORY_TAXONOMY.md)** - The full v1 category tree (252 nodes across 10 top-level categories), design principles for tree nodes vs attributes, and the add/remove runbook

### Feature Planning
- **[LLM Integration Ideas](LLM_INTEGRATION_IDEAS.md)** - Potential ways to incorporate LLMs as production features

### Technical Reference
- **[Fastlane Configuration](../apps/ios/fastlane/README.md)** - Fastlane lanes and local usage

## 🎯 Which Document Should I Read?

### I want to run this project locally
→ Start with [Quick Start Guide](QUICK_START.md)

### I want to understand how the app works
→ Read [App Architecture](IOS_APP_ARCHITECTURE.md)

### I'm implementing UI and need color/font/spacing tokens
→ Read [Design System](DESIGN_SYSTEM.md)

### I need to configure CI/CD secrets
→ Follow [Secrets Setup Guide](SECRETS_SETUP.md)

### I want to understand the CI/CD workflows
→ Read [CI/CD Workflows](CI_CD_WORKFLOWS.md), or step through [the interactive version](CI_CD_WORKFLOWS.html)

### Something in CI/CD isn't working
→ See Troubleshooting section in [CI/CD Workflows](CI_CD_WORKFLOWS.md)

### I want to understand the backend infrastructure
→ Read [Backend Infrastructure](BACKEND_INFRASTRUCTURE.md)

### I want to understand the data layer
→ Read [Data Model](DATA_MODEL.md)

### I'm working on schema or backend service work
→ Read [Data Model](DATA_MODEL.md) for the entities and schemas, then [Postgres Primer](POSTGRES_PRIMER.md) for Postgres mechanics

### I'm working on Item Details, item kinds, or where an item is sold
→ Read [Data Model](DATA_MODEL.md) for the entities, then [Item Availability](ITEM_AVAILABILITY.md). [App Architecture](IOS_APP_ARCHITECTURE.md#itemdetailviewmodel) has how `ItemDetailView` builds its rows

### I'm working on image uploads, serving, or anything imgproxy-related
→ Read [Media Architecture](MEDIA_ARCHITECTURE.md)

### I need to write, deploy or troubleshoot a database migration
→ Read [Database Migrations](DATABASE_MIGRATIONS.md)

### I want to understand or extend the category taxonomy
→ Read [Category Taxonomy](CATEGORY_TAXONOMY.md)

---

**Last Updated**: December 2026
