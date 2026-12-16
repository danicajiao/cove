# Packages

Shared code consumed by multiple apps and services. The litmus test: if a file would otherwise be copy-pasted between two consumers, it belongs here.

Current:

| Package | Purpose | Consumers |
|---|---|---|
| `entity/` | The shared Ref and Summary shapes for items, places and businesses, the SQL that selects them and their row scanners, and the verification level rule and query that cove-directory and cove-catalog share. See "Entity shapes" and "Verification levels" in `docs/DATA_MODEL.md` | `cove-catalog`, `cove-directory`, `cove-user` |
| `imgproxy/` | Signs imgproxy URLs for the image variants | `cove-catalog`, `cove-directory`, `cove-media`, `cove-user` |

Each Go package is its own module. A service uses it through a `replace` directive in its `go.mod`, and its Dockerfile copies it into the image (the build context is the repo root).

Planned:

| Package | Purpose | Consumers |
|---|---|---|
| `api-schema/` | OpenAPI / GraphQL schema, source of truth for request/response shapes | apps + services |
| `design-tokens/` | Color, spacing, radius tokens as raw JSON; generated into Swift constants and CSS variables | `apps/ios`, `apps/web` |

Packages should only be created when there's a real second consumer.
