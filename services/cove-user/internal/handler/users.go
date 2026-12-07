package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/danicajiao/cove/packages/entity"
)

// ── User profile ──────────────────────────────────────────────────────────────

// User flag constants — presence of a row in profile.user_flags with this value means the flag is set.
const (
	flagInterestsOnboarded = "interests_onboarded"
)

type userProfile struct {
	UID                string    `json:"uid"`      // auth_uid — Firebase UID exposed as "uid" for API compatibility
	Username           *string   `json:"username"` // null for a guest, and for a linked user who hasn't picked one yet
	CreatedAt          time.Time `json:"created_at"`
	IsGuest            bool      `json:"is_guest"`
	InterestsOnboarded bool      `json:"interests_onboarded"` // true once PUT /users/me/interests has been called
}

// GetMeHandler handles GET /users/me.
// Returns 404 if the user doesn't exist in profile.users.
func (d *Deps) GetMeHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")

	const q = `
SELECT u.auth_uid, u.username, u.created_at, u.is_guest,
       EXISTS(SELECT 1 FROM profile.user_flags f WHERE f.user_id = u.id AND f.flag = 'interests_onboarded')
FROM profile.users u
WHERE u.auth_uid = $1`

	var u userProfile
	err := d.DB.QueryRow(r.Context(), q, authUID).Scan(&u.UID, &u.Username, &u.CreatedAt, &u.IsGuest, &u.InterestsOnboarded)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "user profile not found")
			return
		}
		log.Printf("ERROR GetMeHandler auth_uid=%s: %v", authUID, err)
		writeError(w, http.StatusInternalServerError, "profile query failed")
		return
	}

	if u.IsGuest && !isGuest(r) {
		d.markLinked(r, authUID)
		u.IsGuest = false
	}

	writeJSON(w, http.StatusOK, u)
}

// CreateUserHandler handles POST /users/me.
// Creates a new profile row for the authenticated user. A guest may omit the
// username, which creates a guest profile; anyone else must supply one.
// Returns 409 if the profile already exists (idempotent double-submit safety).
func (d *Deps) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")
	guest := isGuest(r)

	var req struct {
		Username string `json:"username"`
	}
	// A guest may send no body at all.
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !(guest && errors.Is(err, io.EOF)) {
		writeError(w, http.StatusBadRequest, "username is required")
		return
	}
	var username *string
	if trimmed := strings.TrimSpace(req.Username); trimmed != "" {
		username = &trimmed
	} else if !guest {
		writeError(w, http.StatusBadRequest, "username is required")
		return
	}

	const q = `
INSERT INTO profile.users (auth_uid, username, is_guest)
VALUES ($1, $2, $3)
RETURNING auth_uid, username, created_at, is_guest`

	var u userProfile
	err := d.DB.QueryRow(r.Context(), q, authUID, username, guest).
		Scan(&u.UID, &u.Username, &u.CreatedAt, &u.IsGuest)
	// New users have no flags yet — interests_onboarded is always false on creation.
	if err != nil {
		if isDuplicate(err) {
			// Distinguish which unique constraint fired:
			//   users_auth_uid_key → same Firebase user posted twice (safe to retry)
			//   users_username_key → username already claimed by another user
			if duplicateConstraint(err) == "users_username_key" {
				writeError(w, http.StatusConflict, "username already taken")
				return
			}
			writeError(w, http.StatusConflict, "user already exists")
			return
		}
		log.Printf("ERROR CreateUserHandler auth_uid=%s: %v", authUID, err)
		writeError(w, http.StatusInternalServerError, "user creation failed")
		return
	}

	writeJSON(w, http.StatusCreated, u)
}

// UpdateUserHandler handles PATCH /users/me.
// Sets the username on an existing profile, typically right after a guest signs
// up and links a real login to their account. Also syncs is_guest from the
// gateway header. Returns 404 if there is no profile, 409 if the name is taken.
func (d *Deps) UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")

	var req struct {
		Username string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Username) == "" {
		writeError(w, http.StatusBadRequest, "username is required")
		return
	}

	const q = `
UPDATE profile.users u
SET username = $2, is_guest = $3
WHERE u.auth_uid = $1
RETURNING u.auth_uid, u.username, u.created_at, u.is_guest,
          EXISTS(SELECT 1 FROM profile.user_flags f WHERE f.user_id = u.id AND f.flag = 'interests_onboarded')`

	var u userProfile
	err := d.DB.QueryRow(r.Context(), q, authUID, strings.TrimSpace(req.Username), isGuest(r)).
		Scan(&u.UID, &u.Username, &u.CreatedAt, &u.IsGuest, &u.InterestsOnboarded)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "user profile not found")
			return
		}
		if duplicateConstraint(err) == "users_username_key" {
			writeError(w, http.StatusConflict, "username already taken")
			return
		}
		log.Printf("ERROR UpdateUserHandler auth_uid=%s: %v", authUID, err)
		writeError(w, http.StatusInternalServerError, "profile update failed")
		return
	}

	writeJSON(w, http.StatusOK, u)
}

// ── Favorites ─────────────────────────────────────────────────────────────────

// favoriteItem is one result of GET /users/me/favorites (the spec's
// FavoriteItem): the shared ItemSummary plus when it was favorited.
type favoriteItem struct {
	entity.ItemSummary
	FavoritedAt time.Time `json:"favorited_at"`
}

type favoritesResponse struct {
	Favorites []favoriteItem `json:"favorites"`
	Total     int            `json:"total"`
}

// GetFavoritesHandler handles GET /users/me/favorites.
func (d *Deps) GetFavoritesHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")

	userID, ok := d.lookupUserID(r, w, authUID)
	if !ok {
		return
	}

	limit := 25
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	var total int
	err := d.DB.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM profile.favorites WHERE user_id = $1`, userID).Scan(&total)
	if err != nil {
		log.Printf("ERROR GetFavoritesHandler count user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "favorites query failed")
		return
	}

	// Every favorite is listed, as before: an item that was deactivated after
	// it was favorited stays until it is removed. Its maker follows the shared
	// rule and is left out when it has no page.
	q := `
SELECT ` + entity.ItemColumns + `,
    f.created_at
FROM profile.favorites f
JOIN catalog.items i ON i.id = f.item_id
` + entity.ItemJoins + `
WHERE f.user_id = $1
ORDER BY f.created_at DESC, i.id
LIMIT $2 OFFSET $3`

	rows, err := d.DB.Query(r.Context(), q, userID, limit, offset)
	if err != nil {
		log.Printf("ERROR GetFavoritesHandler query user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "favorites query failed")
		return
	}
	defer rows.Close()

	favorites := []favoriteItem{}
	for rows.Next() {
		var sc entity.ItemScan
		var favoritedAt time.Time
		if err := rows.Scan(append(sc.Dest(), &favoritedAt)...); err != nil {
			log.Printf("ERROR GetFavoritesHandler scan user_id=%s: %v", userID, err)
			writeError(w, http.StatusInternalServerError, "favorites scan failed")
			return
		}
		row := sc.Row()
		favorites = append(favorites, favoriteItem{ItemSummary: row.Summary(d.Signer), FavoritedAt: favoritedAt})
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "favorites iteration failed")
		return
	}

	writeJSON(w, http.StatusOK, favoritesResponse{Favorites: favorites, Total: total})
}

// AddFavoriteHandler handles POST /users/me/favorites/{itemId}.
func (d *Deps) AddFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")
	itemID := chi.URLParam(r, "itemId")

	userID, ok := d.lookupUserID(r, w, authUID)
	if !ok {
		return
	}

	const q = `
INSERT INTO profile.favorites (user_id, item_id)
VALUES ($1, $2)
ON CONFLICT (user_id, item_id) DO NOTHING`

	ct, err := d.DB.Exec(r.Context(), q, userID, itemID)
	if err != nil {
		log.Printf("ERROR AddFavoriteHandler user_id=%s item=%s: %v", userID, itemID, err)
		writeError(w, http.StatusInternalServerError, "add favorite failed")
		return
	}
	if ct.RowsAffected() == 0 {
		writeError(w, http.StatusConflict, "item already favorited")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RemoveFavoriteHandler handles DELETE /users/me/favorites/{itemId}.
func (d *Deps) RemoveFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")
	itemID := chi.URLParam(r, "itemId")

	userID, ok := d.lookupUserID(r, w, authUID)
	if !ok {
		return
	}

	ct, err := d.DB.Exec(r.Context(),
		`DELETE FROM profile.favorites WHERE user_id = $1 AND item_id = $2`, userID, itemID)
	if err != nil {
		log.Printf("ERROR RemoveFavoriteHandler user_id=%s item=%s: %v", userID, itemID, err)
		writeError(w, http.StatusInternalServerError, "remove favorite failed")
		return
	}
	if ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "favorite not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ── Follows ───────────────────────────────────────────────────────────────────

// followedBusiness is a business in GET /users/me/follows (the spec's
// FollowedBusiness): the shared BusinessSummary plus when it was followed.
type followedBusiness struct {
	entity.BusinessSummary
	FollowedAt time.Time `json:"followed_at"`
}

// followedPlace is a place in GET /users/me/follows (the spec's
// FollowedPlace): the shared PlaceSummary plus when it was followed.
type followedPlace struct {
	entity.PlaceSummary
	FollowedAt time.Time `json:"followed_at"`
}

type followsResponse struct {
	Businesses []followedBusiness `json:"businesses"`
	Places     []followedPlace    `json:"places"`
}

// GetFollowsHandler handles GET /users/me/follows: the businesses and the
// places the user follows, each list newest first. Every follow is listed, as
// before: a business or place that was deactivated after it was followed
// stays until it is unfollowed. A place's operator follows the shared rule and
// is left out when it has no page.
func (d *Deps) GetFollowsHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")

	userID, ok := d.lookupUserID(r, w, authUID)
	if !ok {
		return
	}
	ctx := r.Context()

	businesses, businessTimes, err := d.followedBusinessRows(ctx, userID)
	if err != nil {
		log.Printf("ERROR GetFollowsHandler businesses user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "follows query failed")
		return
	}
	places, placeTimes, err := d.followedPlaceRows(ctx, userID)
	if err != nil {
		log.Printf("ERROR GetFollowsHandler places user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "follows query failed")
		return
	}

	// One signals query for the businesses and the places' operators.
	var ids []string
	seen := map[string]bool{}
	add := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, b := range businesses {
		add(b.ID)
	}
	for _, p := range places {
		add(p.Operator())
	}
	signals, err := d.signalsByBusiness(ctx, ids)
	if err != nil {
		log.Printf("ERROR GetFollowsHandler signals user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "signals query failed")
		return
	}

	resp := followsResponse{
		Businesses: make([]followedBusiness, len(businesses)),
		Places:     make([]followedPlace, len(places)),
	}
	for i, b := range businesses {
		resp.Businesses[i] = followedBusiness{BusinessSummary: b.Summary(d.Signer, signals), FollowedAt: businessTimes[i]}
	}
	for i, p := range places {
		resp.Places[i] = followedPlace{PlaceSummary: p.Summary(d.Signer, signals), FollowedAt: placeTimes[i]}
	}
	writeJSON(w, http.StatusOK, resp)
}

// followedBusinessRows returns the businesses a user follows, newest first,
// with when each was followed.
func (d *Deps) followedBusinessRows(ctx context.Context, userID string) ([]entity.BusinessRow, []time.Time, error) {
	q := `
SELECT ` + entity.BusinessColumns + `,
    f.created_at
FROM profile.follows f
JOIN directory.businesses b ON b.id = f.business_id
` + entity.BusinessJoins + `
WHERE f.user_id = $1 AND f.business_id IS NOT NULL
ORDER BY f.created_at DESC, b.id`

	rows, err := d.DB.Query(ctx, q, userID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var out []entity.BusinessRow
	var times []time.Time
	for rows.Next() {
		var sc entity.BusinessScan
		var at time.Time
		if err := rows.Scan(append(sc.Dest(), &at)...); err != nil {
			return nil, nil, err
		}
		out = append(out, sc.Row())
		times = append(times, at)
	}
	return out, times, rows.Err()
}

// followedPlaceRows returns the places a user follows, newest first, with
// when each was followed.
func (d *Deps) followedPlaceRows(ctx context.Context, userID string) ([]entity.PlaceRow, []time.Time, error) {
	q := `
SELECT ` + entity.PlaceColumns + `,
    f.created_at
FROM profile.follows f
JOIN directory.places pl ON pl.id = f.place_id
` + entity.PlaceJoins + `
WHERE f.user_id = $1 AND f.place_id IS NOT NULL
ORDER BY f.created_at DESC, pl.id`

	rows, err := d.DB.Query(ctx, q, userID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var out []entity.PlaceRow
	var times []time.Time
	for rows.Next() {
		var sc entity.PlaceScan
		var at time.Time
		if err := rows.Scan(append(sc.Dest(), &at)...); err != nil {
			return nil, nil, err
		}
		out = append(out, sc.Row())
		times = append(times, at)
	}
	return out, times, rows.Err()
}

// signalsByBusiness returns the active signals of each given business, keyed
// by business ID (entity.SignalsByBusinessQuery).
func (d *Deps) signalsByBusiness(ctx context.Context, ids []string) (map[string][]entity.Signal, error) {
	signals := map[string][]entity.Signal{}
	if len(ids) == 0 {
		return signals, nil
	}
	rows, err := d.DB.Query(ctx, entity.SignalsByBusinessQuery, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sc entity.SignalScan
		if err := rows.Scan(sc.Dest()...); err != nil {
			return nil, err
		}
		signals[sc.BusinessID] = append(signals[sc.BusinessID], sc.Signal)
	}
	return signals, rows.Err()
}

// otherBusinessID is the fallback business for unknown makers (cove-directory
// migration 000005). It has no page, so nobody can follow it.
const otherBusinessID = "f1000001-c0ff-0000-0000-000000000000"

type addFollowRequest struct {
	BusinessID *string `json:"business_id"`
	PlaceID    *string `json:"place_id"`
}

// followTarget is the one side of the profile.follows exclusive arc a request names.
type followTarget struct {
	column   string // "business_id" or "place_id"; never user input
	id       string // canonical lowercase UUID
	notFound string // 404 message when the target doesn't exist
}

// AddFollowHandler handles POST /users/me/follows.
// Exactly one of business_id or place_id. A business or place that doesn't
// exist, and the fallback business "Other", return 404.
// profile.follows has no unique constraint — query before insert to detect duplicates.
func (d *Deps) AddFollowHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")

	userID, ok := d.lookupUserID(r, w, authUID)
	if !ok {
		return
	}

	var req addFollowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if (req.BusinessID == nil) == (req.PlaceID == nil) {
		writeError(w, http.StatusBadRequest, "exactly one of business_id or place_id must be provided")
		return
	}

	var target followTarget
	if req.BusinessID != nil {
		target = followTarget{column: "business_id", id: *req.BusinessID, notFound: "business not found"}
	} else {
		target = followTarget{column: "place_id", id: *req.PlaceID, notFound: "place not found"}
	}

	var parsed pgtype.UUID
	if err := parsed.Scan(target.id); err != nil {
		writeError(w, http.StatusBadRequest, "invalid "+target.column)
		return
	}
	target.id = formatUUID(parsed)

	if target.column == "business_id" && target.id == otherBusinessID {
		writeError(w, http.StatusNotFound, target.notFound)
		return
	}

	var existing int
	err := d.DB.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM profile.follows WHERE user_id = $1 AND `+target.column+` = $2`,
		userID, target.id).Scan(&existing)
	if err != nil {
		log.Printf("ERROR AddFollowHandler check user_id=%s %s=%s: %v", userID, target.column, target.id, err)
		writeError(w, http.StatusInternalServerError, "follow check failed")
		return
	}
	if existing > 0 {
		writeError(w, http.StatusConflict, "already following")
		return
	}

	_, err = d.DB.Exec(r.Context(),
		`INSERT INTO profile.follows (user_id, `+target.column+`) VALUES ($1, $2)`,
		userID, target.id)
	if err != nil {
		// The foreign key rejects a business or place that doesn't exist.
		if isForeignKeyViolation(err) {
			writeError(w, http.StatusNotFound, target.notFound)
			return
		}
		log.Printf("ERROR AddFollowHandler insert user_id=%s %s=%s: %v", userID, target.column, target.id, err)
		writeError(w, http.StatusInternalServerError, "add follow failed")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RemoveFollowHandler handles DELETE /users/me/follows/{entityId}.
// The ID can be a business or a place; one statement removes either follow.
func (d *Deps) RemoveFollowHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")
	entityID := chi.URLParam(r, "entityId")

	userID, ok := d.lookupUserID(r, w, authUID)
	if !ok {
		return
	}

	var parsed pgtype.UUID
	if err := parsed.Scan(entityID); err != nil {
		writeError(w, http.StatusNotFound, "follow not found")
		return
	}

	ct, err := d.DB.Exec(r.Context(),
		`DELETE FROM profile.follows WHERE user_id = $1 AND (business_id = $2 OR place_id = $2)`,
		userID, formatUUID(parsed))
	if err != nil {
		log.Printf("ERROR RemoveFollowHandler user_id=%s entity=%s: %v", userID, entityID, err)
		writeError(w, http.StatusInternalServerError, "remove follow failed")
		return
	}
	if ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "follow not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ── Interests ─────────────────────────────────────────────────────────────────

type interest struct {
	CategoryID   string    `json:"category_id"`
	CategoryPath string    `json:"category_path"`
	CategoryName string    `json:"category_name"`
	CreatedAt    time.Time `json:"created_at"`
}

type interestsResponse struct {
	Interests []interest `json:"interests"`
}

// GetInterestsHandler handles GET /users/me/interests.
func (d *Deps) GetInterestsHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")

	userID, ok := d.lookupUserID(r, w, authUID)
	if !ok {
		return
	}

	const q = `
SELECT i.category_id, c.path::text, c.name, i.created_at
FROM profile.interests i
JOIN catalog.categories c ON c.id = i.category_id
WHERE i.user_id = $1
ORDER BY c.name`

	rows, err := d.DB.Query(r.Context(), q, userID)
	if err != nil {
		log.Printf("ERROR GetInterestsHandler user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "interests query failed")
		return
	}
	defer rows.Close()

	interests := []interest{}
	for rows.Next() {
		var categoryID pgtype.UUID
		var path, name string
		var createdAt time.Time
		if err := rows.Scan(&categoryID, &path, &name, &createdAt); err != nil {
			log.Printf("ERROR GetInterestsHandler scan user_id=%s: %v", userID, err)
			writeError(w, http.StatusInternalServerError, "interests scan failed")
			return
		}
		interests = append(interests, interest{
			CategoryID:   formatUUID(categoryID),
			CategoryPath: path,
			CategoryName: name,
			CreatedAt:    createdAt,
		})
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "interests iteration failed")
		return
	}

	writeJSON(w, http.StatusOK, interestsResponse{Interests: interests})
}

type replaceInterestsRequest struct {
	CategoryIDs []string `json:"category_ids"`
}

// ReplaceInterestsHandler handles PUT /users/me/interests.
// Replaces the full interest set in a transaction: DELETE existing + INSERT new.
func (d *Deps) ReplaceInterestsHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")

	userID, ok := d.lookupUserID(r, w, authUID)
	if !ok {
		return
	}

	var req replaceInterestsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.CategoryIDs == nil {
		writeError(w, http.StatusBadRequest, "category_ids is required")
		return
	}

	tx, err := d.DB.Begin(r.Context())
	if err != nil {
		log.Printf("ERROR ReplaceInterestsHandler begin tx user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "transaction failed")
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck

	if _, err := tx.Exec(r.Context(),
		`DELETE FROM profile.interests WHERE user_id = $1`, userID); err != nil {
		log.Printf("ERROR ReplaceInterestsHandler delete user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "interests replace failed")
		return
	}

	for _, catID := range req.CategoryIDs {
		if _, err := tx.Exec(r.Context(),
			`INSERT INTO profile.interests (user_id, category_id) VALUES ($1, $2)
			 ON CONFLICT (user_id, category_id) DO NOTHING`,
			userID, catID); err != nil {
			log.Printf("ERROR ReplaceInterestsHandler insert user_id=%s cat=%s: %v", userID, catID, err)
			writeError(w, http.StatusInternalServerError, "interests replace failed")
			return
		}
	}

	if _, err := tx.Exec(r.Context(),
		`INSERT INTO profile.user_flags (user_id, flag) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, flagInterestsOnboarded); err != nil {
		log.Printf("ERROR ReplaceInterestsHandler flag user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "interests replace failed")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		log.Printf("ERROR ReplaceInterestsHandler commit user_id=%s: %v", userID, err)
		writeError(w, http.StatusInternalServerError, "interests replace failed")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ── Activity ────────────────────────────────────────────────────────────────────

type ingestActivityRequest struct {
	ActivityType string          `json:"activity_type"`
	CategoryID   *string         `json:"category_id,omitempty"`
	ItemID       *string         `json:"item_id,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
}

var validActivityTypes = map[string]bool{
	"category_tap": true,
	"item_view":    true,
	"result_dwell": true,
	"search":       true,
}

// IngestActivityHandler handles POST /users/me/activity.
func (d *Deps) IngestActivityHandler(w http.ResponseWriter, r *http.Request) {
	authUID := r.Header.Get("X-Cove-Uid")

	userID, ok := d.lookupUserID(r, w, authUID)
	if !ok {
		return
	}

	var req ingestActivityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if !validActivityTypes[req.ActivityType] {
		writeError(w, http.StatusBadRequest, "activity_type must be one of: category_tap, item_view, result_dwell, search")
		return
	}

	metadata := req.Metadata
	if metadata == nil {
		metadata = json.RawMessage(`{}`)
	}

	const q = `
INSERT INTO profile.activity (user_id, activity_type, category_id, item_id, metadata)
VALUES ($1, $2, $3, $4, $5)`

	_, err := d.DB.Exec(r.Context(), q, userID, req.ActivityType, req.CategoryID, req.ItemID, metadata)
	if err != nil {
		log.Printf("ERROR IngestActivityHandler user_id=%s type=%s: %v", userID, req.ActivityType, err)
		writeError(w, http.StatusInternalServerError, "activity ingest failed")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// lookupUserID resolves an auth_uid to the internal profile.users UUID.
// On not-found it writes 404; on DB error it writes 500.
// Returns ("", false) in either error case — callers should return immediately.
// A stored guest whose request no longer carries the guest header has linked a
// real login, so the row is marked as linked on the way through.
func (d *Deps) lookupUserID(r *http.Request, w http.ResponseWriter, authUID string) (string, bool) {
	var id pgtype.UUID
	var storedGuest bool
	err := d.DB.QueryRow(r.Context(),
		`SELECT id, is_guest FROM profile.users WHERE auth_uid = $1`, authUID).Scan(&id, &storedGuest)
	if err != nil {
		if isNotFound(err) {
			writeError(w, http.StatusNotFound, "user profile not found")
		} else {
			log.Printf("ERROR lookupUserID auth_uid=%s: %v", authUID, err)
			writeError(w, http.StatusInternalServerError, "user lookup failed")
		}
		return "", false
	}
	if storedGuest && !isGuest(r) {
		d.markLinked(r, authUID)
	}
	return formatUUID(id), true
}

// markLinked clears is_guest once a guest has linked a real login. Guest status
// only ever goes from true to false: a new guest session gets a new UID. A
// failure is logged and not returned, because the request itself can proceed
// and the next request retries.
func (d *Deps) markLinked(r *http.Request, authUID string) {
	if _, err := d.DB.Exec(r.Context(),
		`UPDATE profile.users SET is_guest = false WHERE auth_uid = $1 AND is_guest`, authUID); err != nil {
		log.Printf("ERROR markLinked auth_uid=%s: %v", authUID, err)
	}
}
