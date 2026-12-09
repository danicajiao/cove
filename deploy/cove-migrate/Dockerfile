# cove-migrate: runs every service's migrations on the shared database, in the
# order in scripts/migration-order. The Argo CD PreSync Job runs it before each
# rollout (danicajiao/cove#549). With the `seed` argument it applies the demo
# data in seeds/ instead, for staging and local or test databases only.
#
#   docker build -f deploy/cove-migrate/Dockerfile -t cove-migrate .
#   docker run --rm -e DATABASE_URL='postgres://...' cove-migrate
#   docker run --rm -e DATABASE_URL='postgres://...' -e COVE_SEED_ENV=staging cove-migrate seed
#
# Built from the repo root. CI tags it sha-<commit>, like the services.

# golang-migrate, pinned. The binary is static and includes the postgres driver.
FROM migrate/migrate:v4.19.1 AS migrate

# The repo layout migrate-fresh.sh expects: it finds migration-order and each
# service's migrations from its own location (<root>/scripts/).
FROM alpine:3.22 AS files
WORKDIR /cove
COPY scripts/migration-order scripts/migrate-fresh.sh scripts/seed.sh scripts/
COPY deploy/cove-migrate/entrypoint.sh entrypoint.sh
COPY seeds seeds
COPY services/cove-directory/migrations services/cove-directory/migrations
COPY services/cove-catalog/migrations services/cove-catalog/migrations
COPY services/cove-user/migrations services/cove-user/migrations
# Old migrations kept for reference; golang-migrate ignores subfolders, but
# they don't belong in the image.
RUN rm -rf services/*/migrations/_archive

FROM alpine:3.22
# psql runs the seeds.
RUN apk add --no-cache bash postgresql17-client
COPY --from=migrate /usr/local/bin/migrate /usr/local/bin/migrate
COPY --from=files /cove /cove
USER 65532:65532
# `migrate` (the default) or `seed`; see entrypoint.sh. Exits non-zero when a
# step fails, a service's version is dirty or a seed file fails.
ENTRYPOINT ["/cove/entrypoint.sh"]
CMD ["migrate"]
