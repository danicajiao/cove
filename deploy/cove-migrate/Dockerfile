# cove-migrate: runs every service's migrations on the shared database, in the
# order in scripts/migration-order. The Argo CD PreSync Job runs it before each
# rollout (danicajiao/cove#549).
#
#   docker build -f deploy/cove-migrate/Dockerfile -t cove-migrate .
#   docker run --rm -e DATABASE_URL='postgres://...' cove-migrate
#
# Built from the repo root. CI tags it sha-<commit>, like the services.

# golang-migrate, pinned. The binary is static and includes the postgres driver.
FROM migrate/migrate:v4.19.1 AS migrate

# The repo layout migrate-fresh.sh expects: it finds migration-order and each
# service's migrations from its own location (<root>/scripts/).
FROM alpine:3.22 AS files
WORKDIR /cove
COPY scripts/migration-order scripts/migrate-fresh.sh scripts/
COPY services/cove-directory/migrations services/cove-directory/migrations
COPY services/cove-catalog/migrations services/cove-catalog/migrations
COPY services/cove-user/migrations services/cove-user/migrations
# Old migrations kept for reference; golang-migrate ignores subfolders, but
# they don't belong in the image.
RUN rm -rf services/*/migrations/_archive

FROM alpine:3.22
RUN apk add --no-cache bash
COPY --from=migrate /usr/local/bin/migrate /usr/local/bin/migrate
COPY --from=files /cove /cove
USER 65532:65532
# Exits non-zero when a step fails or a service's version is dirty.
ENTRYPOINT ["/bin/bash", "-c", "exec /cove/scripts/migrate-fresh.sh \"${DATABASE_URL:?DATABASE_URL is not set}\""]
