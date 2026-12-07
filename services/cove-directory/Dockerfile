# Stage 1 — Build
# Pure Go service (no CGo). The build context is the repo root (set in CI) so
# the shared packages/entity and packages/imgproxy modules — referenced via
# replace directives in go.mod — are available to copy in before the build runs.
FROM golang:1.25-bookworm AS builder

WORKDIR /build

# Shared modules first. The replace directives in services/cove-directory/go.mod point
# at ../../packages/entity and ../../packages/imgproxy, so both must exist on
# disk before `go build` resolves them. The container layout mirrors the repo
# so the relative paths line up.
COPY packages/entity/ ./packages/entity/
COPY packages/imgproxy/ ./packages/imgproxy/

# Service module files next, so the dependency-download layer caches
# independently of service source changes.
COPY services/cove-directory/go.mod services/cove-directory/go.sum ./services/cove-directory/
WORKDIR /build/services/cove-directory
RUN go mod download

# Service source.
COPY services/cove-directory/ ./

# COMMIT_SHA is injected by CI via --build-arg so /health reports the running commit.
ARG COMMIT_SHA=dev

# CGO_ENABLED=0 — pure Go, no C dependencies.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-X main.commitSHA=${COMMIT_SHA}" \
    -o /build/cove-directory \
    ./cmd/directory/

# Stage 2 — Run
# gcr.io/distroless/static is suitable for pure Go binaries with no CGo.
# Smaller and lower attack surface than debian-slim.
FROM gcr.io/distroless/static-debian12

COPY --from=builder /build/cove-directory /cove-directory

EXPOSE 8080

ENTRYPOINT ["/cove-directory"]
