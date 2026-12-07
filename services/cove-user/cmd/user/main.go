package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/danicajiao/cove/packages/imgproxy"

	"github.com/danicajiao/cove/services/cove-user/internal/cleanup"
	"github.com/danicajiao/cove/services/cove-user/internal/handler"
)

// commitSHA is set at build time via ldflags:
//
//	go build -ldflags "-X main.commitSHA=$(git rev-parse --short HEAD)" ./cmd/user/
//
// It defaults to "dev" for local builds where the flag is not supplied.
var commitSHA = "dev"

func main() {
	ctx := context.Background()

	// "cove-user" serves HTTP. "cove-user cleanup-guests" deletes idle guest
	// profiles and exits; a daily Kubernetes CronJob runs it with the same image
	// and DATABASE_URL.
	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	if command != "" && command != "cleanup-guests" {
		log.Fatalf("unknown command %q (want: cleanup-guests, or no argument to serve)", command)
	}

	// ── Database ─────────────────────────────────────────────────────────────
	dbURL := mustEnv("DATABASE_URL")
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("failed to create DB pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Printf("database connected")

	if command == "cleanup-guests" {
		n, err := cleanup.DeleteIdleGuests(ctx, pool, cleanup.GuestIdleDays)
		if err != nil {
			pool.Close()
			log.Fatalf("cleanup-guests failed: %v", err)
		}
		log.Printf("cleanup-guests: deleted %d guest profiles idle for more than %d days", n, cleanup.GuestIdleDays)
		return
	}

	// ── imgproxy signer ───────────────────────────────────────────────────────
	// Favorites and follows return Summaries with signed image URLs. Only the
	// server needs the keys: cleanup-guests has returned above.
	imgproxyKey := mustEnv("IMGPROXY_KEY")
	imgproxySalt := mustEnv("IMGPROXY_SALT")
	imgproxyBaseURL := mustEnv("IMGPROXY_BASE_URL")
	imgproxyBucket := envOr("IMGPROXY_BUCKET", "cove-media")

	imgproxyTTL := time.Hour
	if v := os.Getenv("IMGPROXY_URL_TTL"); v != "" {
		secs, err := strconv.ParseInt(v, 10, 64)
		if err != nil || secs <= 0 {
			log.Fatalf("invalid IMGPROXY_URL_TTL %q: must be a positive integer (seconds)", v)
		}
		imgproxyTTL = time.Duration(secs) * time.Second
	}

	signer, err := imgproxy.NewSigner(imgproxyKey, imgproxySalt, imgproxyBaseURL, imgproxyBucket, imgproxyTTL)
	if err != nil {
		log.Fatalf("failed to initialise imgproxy signer: %v", err)
	}

	// ── Deps ─────────────────────────────────────────────────────────────────
	deps := &handler.Deps{
		DB:        handler.NewStore(pool),
		Signer:    signer,
		CommitSHA: commitSHA,
	}

	// ── Router ────────────────────────────────────────────────────────────────
	r := chi.NewRouter()

	// /health is unauthenticated — used by Kubernetes probes.
	r.Get("/health", deps.HealthHandler)

	// All other routes require X-Cove-Uid (injected by cove-api upstream).
	// Guests (X-Cove-Guest: true) can use everything except favorites and follows.
	r.Group(func(r chi.Router) {
		r.Use(handler.UIDMiddleware)
		r.Use(deps.TouchLastSeen)
		r.Get("/users/me", deps.GetMeHandler)
		r.Post("/users/me", deps.CreateUserHandler)
		r.Patch("/users/me", deps.UpdateUserHandler)

		// Favorites and follows need a signed-up account; guests get 403.
		r.Group(func(r chi.Router) {
			r.Use(handler.AccountRequiredMiddleware)
			r.Get("/users/me/favorites", deps.GetFavoritesHandler)
			r.Post("/users/me/favorites/{itemId}", deps.AddFavoriteHandler)
			r.Delete("/users/me/favorites/{itemId}", deps.RemoveFavoriteHandler)
			r.Get("/users/me/follows", deps.GetFollowsHandler)
			r.Post("/users/me/follows", deps.AddFollowHandler)
			r.Delete("/users/me/follows/{entityId}", deps.RemoveFollowHandler)
		})

		r.Get("/users/me/interests", deps.GetInterestsHandler)
		r.Put("/users/me/interests", deps.ReplaceInterestsHandler)
		r.Post("/users/me/activity", deps.IngestActivityHandler)
		r.Get("/recommendations/categories", deps.RecommendedCategoriesHandler)
	})

	port := envOr("PORT", "8080")
	log.Printf("cove-user listening on :%s (commit=%s)", port, commitSHA)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("%s must be set", key)
	}
	return v
}

func envOr(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
