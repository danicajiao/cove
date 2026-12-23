# Media Architecture

> **Status:** Phase 2 complete. `cove-media` is deployed and handling image uploads and signed-URL delivery. The full variant-serving pipeline (imgproxy + Cloudflare CDN) and the Postgres `catalog.media` table are Phase 3 work — those sections document the target design. v1 covers item images only; videos and documents are deferred.

## Contents

- [Overview](#overview)
- [The mental model](#the-mental-model)
- [Data model](#data-model)
- [Variant catalog](#variant-catalog)
- [Serving variants](#serving-variants)
- [Picking variants on iOS](#picking-variants-on-ios)
- [Business upload flow](#business-upload-flow)
- [Seed images uploaded by hand](#seed-images-uploaded-by-hand)
- [The imgproxy URL — anatomy](#the-imgproxy-url--anatomy)
- [Auth model](#auth-model)
- [Caching](#caching)
- [Pre-warming](#pre-warming)
- [Garbage collection](#garbage-collection)
- [What's deferred](#whats-deferred)
- [References](#references)

---

## Overview

Every item in Cove has at least one image, and most have a small gallery. Those images need to:

- Render fast and crisp on every device size (small iPhone to 4K desktop in a future web client)
- Survive an upload from any business's camera (HEIC, JPEG, PNG, oddly-rotated, with embedded GPS metadata)
- Cache aggressively at the edge so the cluster doesn't re-do work
- Stay safe from URL abuse without breaking how `<img>` and `AsyncImage` work

This doc describes the system that delivers all of that. For the broader data model — including the polymorphic `media` table and item/business/place schema — see [Data Model](DATA_MODEL.md); for Postgres mechanics see [Postgres Primer](POSTGRES_PRIMER.md).

---

## Phase 2 signed-URL endpoint — lifecycle

`cove-media` exposes `GET /images/{filename}/url`, which returns a short-lived HMAC-SHA256 signed imgproxy URL (1 hr TTL). This is the endpoint the iOS app calls today via `CoveAPIClient.imageURL(filename:width:height:)`.

**Phase 2 role:** interim mechanism — lets the iOS app fetch images before `cove-catalog` exists to embed signed URLs in its responses.

**Phase 3 onwards:** `cove-catalog` will generate and embed pre-signed variant URLs directly in item list and detail responses. iOS will stop calling `GET /images/{filename}/url` for day-to-day image loading; the signed URL will be available in the response payload alongside the item data.

**Ongoing role:** the endpoint stays deployed and useful for business-facing preview flows — e.g., preview a just-uploaded image before it is associated with an item.

---

## The mental model

Three pieces, each doing one thing well:

| Piece | Role |
|---|---|
| **Garage** (`cove-media-staging` and `cove-media-prod` buckets) | Stores one canonical, high-resolution copy of every uploaded image. S3-compatible, in-cluster. |
| **imgproxy** | Generates resized / re-encoded variants on the fly from the canonical source. Open-source, libvips-backed, runs as a single Deployment in the cluster. |
| **Cloudflare** | Caches every uniquely-URL'd variant at the edge. Once warmed, the cluster never sees that exact URL again. |

The principle that ties them together: **one source of truth, infinite derived views.** Businesses upload once. imgproxy turns that one source into whatever shape a screen needs. Cloudflare remembers every shape and serves it from the edge. The cluster pays the transformation cost exactly once per (image, variant) combination.

```mermaid
flowchart LR
    Business["Business app"] -->|"POST /images (bytes)"| CImg["cove-media<br/>rotate · strip EXIF<br/>WebP q90 · SHA-256"]
    CImg -->|"images/{sha256}.webp"| Garage[("Garage · cove-media<br/>canonical original")]
    Client["iOS app"] -->|"signed variant URL"| CF{"Cloudflare edge<br/>cache hit?"}
    CF -->|hit| Client
    CF -->|miss| IMG["imgproxy<br/>resize / re-encode on the fly"]
    IMG -->|"fetch original"| Garage
    IMG -->|"variant bytes · cached ~1 yr"| CF
```

---

## Data model

Images are stored in the polymorphic `catalog.media` table — one row per image, attached to an item, business (logo), or place (photo) via an exclusive arc. An item's `primary` image is used in every list view; `gallery` images show up on the detail screen carousel. The **canonical table definition lives in [Data Model](DATA_MODEL.md)**; this doc covers the storage, transformation, and serving pipeline that sits on top of it.

The fields this pipeline relies on: `media_key` (the content-addressed Garage object key), `role` (`primary` / `gallery` / `logo`), `sort_order` (carousel order), `alt_text`, and source `width`/`height` (layout hints for the client).

Notes:

- **`media_key` is content-addressed.** `cove-media` writes objects under `<sha256-of-bytes>.webp`, so the same upload twice never wastes storage and never overwrites a different image.
- **`width` / `height` are source dimensions.** Clients use these to reserve layout space *before* the image loads, eliminating layout shift in list views.
- **No `image_key` column on `catalog.items`.** The primary image is `WHERE role = 'primary'` on this table; list queries pull it via a `LATERAL JOIN`.
- **`ON DELETE CASCADE`.** Deleting an item removes its media rows automatically. (The Garage objects themselves are pruned by a separate cleanup job — see "Garbage collection" below.)

### Why a child table, not multiple columns on `catalog.items`

A `primary_image_key` + `gallery_image_keys jsonb` shape on `catalog.items` would work for v1 but:

- Variable-cardinality gallery items model badly in flat columns
- Sort order would either live in the JSONB (awkward to UPDATE) or require renaming columns
- Cascade behavior is cleaner with a real child table
- Alt text and source dimensions need somewhere structured to live

The child-table cost is one JOIN per item on list queries — indexed, negligible.

---

## Variant catalog

A small, fixed catalog of sizes. Server-defined; clients pick by name.

| Variant | Fits within | Used for |
|---|---|---|
| `thumb` | 200 × 200 | Small thumbnails |
| `sm` | 400 × 400 | Cards and rows (2×) |
| `md` | 800 × 800 | Cards (3×) |
| `lg` | 1600 × 1600 | Full-width photos: covers, headers, the item view |
| `xl` | 3200 × 3200 | Item gallery only; retina desktop / future web client |

Every variant resizes with `fit` (`rs:fit:<n>:<n>`): the image keeps its shape and is scaled down until its long side fits the box. Nothing is cropped on the server, because only the app knows the shape of the slot it draws into. A square crop used to cut the ends off wide photos (the 600×300 burritos) and most of a cover before the app cropped it again ([#598](https://github.com/danicajiao/cove/issues/598)). imgproxy never enlarges, so a variant bigger than the source returns the source size. Output format is WebP for v1; AVIF support can be added with a new variant suffix without disturbing existing URLs.

### Fit: cover or contain

Each `catalog.media` row has a `fit`, returned with its variants, that tells the app how to draw the image in a slot of another shape:

| `fit` | The app | For |
|---|---|---|
| `cover` (default) | Fills the slot, cropping the image's edges | Photos |
| `contain` | Shows the whole image over `fills/image`, which shows around it | Logos, and product cutouts on a transparent background |

A cutout's transparent padding shows the same `fills/image` as the bands `contain` adds, so the background looks seamless and the product is never cropped. A photo with bands would look broken, so photos fill. The seed sets `contain` on logos and on images with see-through pixels. Images uploaded through `POST /images` get the default, `cover`, until uploads set it.

### Why a fixed catalog, not arbitrary client-requested dimensions

| Aspect | Fixed catalog (chosen) | Arbitrary dimensions |
|---|---|---|
| CDN cache hit rate | Bounded set of URLs per image — predictable | Each unique dimension fragments cache; near-duplicates never share a hit |
| Signing surface | Server signs only catalog URLs; client cannot ask for any other | Server has to sign anything the client asks for, or expose the signing key |
| Forward compatibility | Add a new variant by deploying server config | No central place to manage available sizes |
| iOS implementation | Switch over a known enum | Compute pixel dimensions everywhere |

### Adding a new variant

When the future web client needs `2k` (2048 × 2048) for retina laptops:

1. Add the row to the catalog (single config value in `cove-catalog` / `cove-media`)
2. Server starts including `2k` in response shapes that already return the full set (or add it to specific endpoints)
3. Clients that know about it use it; clients that don't ignore it

No migration. No URL rotation. No cache invalidation.

---

## Serving variants

Response shapes differ by endpoint — list views need one image with a few sizes; detail views need the full gallery with the full size set.

### List endpoint (e.g. search, browse)

OpenAPI schema:

```yaml
ItemSummary:
  properties:
    id:         { type: string, format: uuid }
    name:       { type: string }
    priceCents: { type: integer }
    businessName: { type: string }   # null for Other (the app shows "Other")
    primaryImage:
      $ref: '#/components/schemas/ImageVariants'

ImageVariants:
  required: [width, height, fit, thumb, sm, md, lg]
  properties:
    width:   { type: integer }
    height:  { type: integer }
    fit:     { type: string, enum: [cover, contain] }
    thumb:   { type: string, format: uri }
    sm:      { type: string, format: uri }
    md:      { type: string, format: uri }
    lg:      { type: string, format: uri }
```

SQL backing it (search query, primary image only):

```sql
SELECT
    p.id, p.name, p.price_cents,
    b.name AS business_name,
    img.media_key, img.width, img.height, img.fit
FROM catalog.items p
LEFT JOIN directory.businesses b ON b.id = p.business_id
LEFT JOIN LATERAL (
    SELECT media_key, width, height, fit
    FROM catalog.media
    WHERE item_id = p.id AND role = 'primary'
    LIMIT 1
) img ON TRUE
WHERE p.is_active
  AND p.search_vec @@ websearch_to_tsquery('english', $1)
ORDER BY ts_rank(p.search_vec, websearch_to_tsquery('english', $1)) DESC
LIMIT $2;
```

The Go handler then signs four imgproxy URLs per result (`thumb`, `sm`, `md`, `lg`) and assembles the response. `lg` lets a full-width cover on a 3× screen get a big enough image.

### Detail endpoint

OpenAPI schema:

```yaml
ItemDetail:
  properties:
    # ...all the item fields...
    media:
      type: array
      items: { $ref: '#/components/schemas/ItemMedia' }

ItemMedia:
  required: [role, width, height, fit]
  properties:
    role:    { type: string, enum: [primary, gallery] }
    altText: { type: string }
    width:   { type: integer }
    height:  { type: integer }
    fit:     { type: string, enum: [cover, contain] }
    variants:
      properties:
        thumb: { type: string, format: uri }
        sm:    { type: string, format: uri }
        md:    { type: string, format: uri }
        lg:    { type: string, format: uri }
        xl:    { type: string, format: uri }
```

SQL fetches the full gallery for the item:

```sql
SELECT media_key, role, alt_text, width, height, fit
FROM catalog.media
WHERE item_id = $1
ORDER BY sort_order;
```

The handler signs all five variants per media item.

### Payload size

A list response with 25 results × 4 variant URLs (~200 chars each) is ~20 KB just in image URLs — fine over modern mobile networks, cheaper than fetching extra metadata. Detail responses with 6 media items × 5 variants are ~6 KB — also fine.

---

## Picking variants on iOS

Every variant keeps the image's shape, so the size a slot needs depends on three things: the slot's size in points, the screen's scale, and the image's own `width`, `height` and `fit`. `ImageVariants.url(forSlot:mode:)` (`Models/DiscoveryItem.swift`) works out the long side the image needs and picks the smallest variant whose box covers it:

- **Filling (`cover`):** the image is scaled until it covers the slot in both directions, so a wide photo in a square slot needs a long side as many times the slot as the photo is wide.
- **Fitting (`contain`):** the image is scaled until it fits inside the slot, so it never needs more than the slot's long side.

`contentMode` turns `fit` into SwiftUI's `.fill` or `.fit`, and views draw with `.aspectRatio(contentMode: image.contentMode)` over `fills/image`. `ItemMedia` has the same two members, up to `xl`.

```swift
if let image = item.image, let url = image.url(forSlot: CGSize(width: 175, height: 175)) {
    AsyncImage(url: url) { phase in
        if let loaded = phase.image {
            loaded.resizable().aspectRatio(contentMode: image.contentMode)
        } else {
            ItemImagePlaceholder()
        }
    }
}
```

Two worked examples:
- A 600×300 burrito cutout (`contain`) on a 175 pt card at 3× needs a 525 px long side, so it gets `md`.
- A 2000×1500 cover photo (`cover`) filling a 440×300 pt header at 3× needs 1320 px, so it gets `lg`.

Slots: item cards 175 × 175, large place cards 280 × 160, compact place rows 64 × 64, business cards 330 × 140, the place and business covers their measured size, the item view 440 × 340 (the widest iPhone). Logos always fit their circle, whatever their `fit`.

---

## Business upload flow

Businesses upload once; the server handles everything that needs to be identical across items.

### Minimum requirements (enforced server-side in `cove-media`)

| Requirement | Value | Why |
|---|---|---|
| Minimum dimensions | 2000 × 2000 | Need clean downscale to `xl` (3200) without upscaling artifacts on retina displays |
| Maximum dimensions | 8000 × 8000 | Cap imgproxy memory/CPU per transformation |
| Maximum file size | 20 MB | Generous for high-quality phone or DSLR shots |
| Accepted formats | JPEG, PNG, WebP | HEIC support is deferred (see "What's deferred" below) |
| Aspect ratio | Any (documented preference: square or 4:3 for catalog browsing) | Server `fill`-crops to square variants regardless |

These are returned in a structured error response when violated so the client can show a useful message ("Image must be at least 2000×2000 pixels").

### Normalization pipeline

After accepting the upload, `cove-media` runs the bytes through libvips before writing to Garage:

```
1. Decode source format            (handles JPEG, PNG, WebP — govips/libvips)
2. Auto-rotate from EXIF flag      (phone photos often have rotation set)
3. Strip EXIF metadata             (privacy: removes GPS coordinates; size win)
4. Re-encode as WebP, quality 90   (high-fidelity, compact)
5. Compute SHA-256 of resulting bytes
6. Write to Garage as images/<sha256>.webp  (bucket: cove-media)
7. Return { key, width, height } to the caller
```

Why each step matters:

- **Strip EXIF** — phone photos embed GPS coordinates by default. Without this, every item image leaks the business's location.
- **Auto-rotate** — phones store the image with the sensor's native orientation and a separate rotation flag. Without rotating during decode, half the uploads display sideways.
- **WebP quality 90** — visually lossless; ~40-60% smaller than the equivalent JPEG. Cheap storage win.
- **Content-addressed key** — if a business uploads the same image twice (different items, same source photo), Garage stores one object. If a business retries mid-upload, we don't pollute storage with half-written objects.

Note: sRGB color-space normalization and HEIC acceptance are deferred to a future iteration (see "What's deferred").

### Associating with an item

Upload is decoupled from item association:

1. Business app calls `POST /images` with the image bytes → response: `{ media_key, width, height }`
2. Business app calls `POST /items` (or `PATCH`) with the desired role: `{ media_key, role: 'primary' }`
3. `cove-catalog` inserts into `media`

This split means a business can upload several images and then arrange them — no need for the upload endpoint to know about items.

---

## One bucket per environment

| Environment | Bucket | Garage key |
|---|---|---|
| Staging | `cove-media-staging` | `cove-media` |
| Prod | `cove-media-prod` | `cove-media-prod` |

Each key reaches only its own bucket, so nothing on staging can change or delete prod's images. The services read the bucket from `GARAGE_BUCKET` (cove-media) and `IMGPROXY_BUCKET` (cove-media, cove-catalog, cove-directory, cove-user), set per environment in `danicajiao/homelab`, and don't start without it. The database stores only the object key (`images/...`), never the bucket.

`cove-media-prod` was created in December 2026 with only the category and city images (269 files). The keys for those are set by migrations, which run on prod too, so **a new category or city image must be uploaded to both buckets**.

---

## Seed images uploaded by hand

Category images (`images/categories/`), city header photos (`images/cities/`) and the images of the seeded businesses, places and items don't go through `POST /images`. They're uploaded straight to the bucket under readable keys, and the migration or seed file that uses them sets those keys. Upload them before running it. Category and city images go to both buckets; business, place and item images are demo data and go to `cove-media-staging` only.

| Prefix | Size | Record of sources | Set by |
|---|---|---|---|
| `images/categories/card/`, `images/categories/wide/` | 1560×720 and 1560×388 Figma exports | `services/cove-catalog/media/category-images.csv` | cove-catalog migrations |
| `images/cities/` | 1560px wide at the photo's own ratio, metadata stripped | `services/cove-directory/media/city-images.csv` | cove-directory `000012_city_photos` |
| `images/businesses/`, `images/places/`, `images/items/` | Long edge at most 2000px, metadata stripped; photos JPEG, logos PNG | `services/cove-catalog/media/seed-images.csv` | `seeds/001_catalog_seed_images.sql` |

The processed files live outside git, under `Cove Resources/assets/`.

### Naming seed images

Business, place and item images are named after the slugs in the database, and the file name is the last part of the key:

| Image | Key | `catalog.media.role` |
|---|---|---|
| Business logo | `images/businesses/<business-slug>-logo-<n>.png` | `logo` |
| Business cover | `images/businesses/<business-slug>-cover-<n>.jpg` | `cover` |
| Place photo | `images/places/<place-slug>-<n>.jpg` | `primary` for the first, `gallery` after |
| Item photo | `images/items/<maker-slug>-<item-name>-<n>.jpg` | `primary` for the first, `gallery` after |

Photos are JPEG, except that a photo with a transparent background stays PNG so the app's background shows through it. Logos are always PNG.

`n` only keeps names unique; it isn't the display order. Order comes from `role` and `sort_order` on the media row, so images a business or person uploads later (content-addressed keys from `POST /images`) are more rows alongside these. A number is never reused or shifted: a replacement image gets the next free number, which also keeps Cloudflare from serving the old one's cached variants.

These images come from the businesses' own websites and are for demo data only: seeds run on staging and local databases, never prod.

### Credentials

Uploads use the `cove-uploads` Garage key, which has read and write on `cove-media-staging` and nothing else. It's for people uploading by hand, separate from the services' own keys (`cove-media`, `cove-media-prod`), so it can be revoked without breaking anything.

The key is stored locally as the `garage` AWS CLI profile (`~/.aws/credentials`), with region `garage`. It isn't in Secret Manager or the cluster. To set it up on a new machine, show the key's secret and enter both values in `aws configure`:

```bash
kubectl exec -n garage garage-0 -- /garage key info cove-uploads --show-secret
aws configure --profile garage
```

The Key ID starts with `GK`; the secret key is the long hex string. If the key is ever lost or leaked, create a new one and allow it on the bucket:

```bash
kubectl exec -n garage garage-0 -- /garage key create cove-uploads
kubectl exec -n garage garage-0 -- /garage bucket allow --read --write cove-media-staging --key cove-uploads
```

To upload category or city images to prod, allow the key on `cove-media-prod` the same way, then take the access away with `bucket deny --read --write cove-media-prod --key cove-uploads` when you're done.

### Uploading

Garage isn't exposed outside the cluster, so port-forward its S3 port and leave it running:

```bash
kubectl port-forward -n garage svc/garage 3900:3900
```

Then upload and list, for example the city photos:

```bash
aws s3 cp '<local folder>/' s3://cove-media-staging/images/cities/ \
  --endpoint-url http://localhost:3900 --recursive --content-type image/jpeg --profile garage
aws s3 ls s3://cove-media-staging/images/cities/ --endpoint-url http://localhost:3900 --profile garage
```

Uploading the same key again overwrites the object, and Cloudflare keeps serving the old variants until their cache expires. To replace a seed image right away, give it a new key and update the row.

---

## The imgproxy URL — anatomy

Every variant URL the server returns looks like this:

```
https://api.coveapp.dev/i/<sig>/rs:fill:600:600/plain/s3://cove-media-prod/<key>.webp@webp
└─────┬──────────┘  └┬┘ └─┬┘ └──────┬───────┘  └──┬──┘ └──────┬───────────────┘  └─┬─┘
   public host       │  signature  processing      source     S3 source URL         output
                    path           options          format    (Garage)             format
                    prefix
```

| Component | What it does |
|---|---|
| `https://api.coveapp.dev` | Public hostname (Cloudflare Tunnel) |
| `/i/` | Path prefix routed to imgproxy via cove-api. **Not Bearer-authenticated** — see [Auth model](#auth-model) below. |
| `<sig>` | HMAC-SHA256 signature over the path. Server-side secret. Prevents URL forgery. |
| `rs:fill:600:600` | imgproxy processing options. `rs` = resize, `fill` = crop to fill exact dimensions. Other options chainable: `rs:fill:600:600/q:80/bg:fff`. |
| `plain/` | Source URL format mode. `plain` keeps the source URL human-readable; alternative is base64. |
| `s3://cove-media-prod/<key>.webp` | The source for imgproxy to fetch. imgproxy is configured (via env) to resolve `s3://` against the in-cluster Garage endpoint. |
| `@webp` | Output format. imgproxy transcodes to this regardless of source format. |

### Signing in Go

```go
type ImgproxyClient struct {
    PublicBaseURL string  // "https://api.coveapp.dev"
    Key           []byte  // IMGPROXY_KEY (from ESO secret)
    Salt          []byte  // IMGPROXY_SALT (from ESO secret)
}

func (c *ImgproxyClient) SignedURL(bucket, key, variant string) string {
    width, height := variantDimensions(variant)  // looks up the catalog
    path := fmt.Sprintf(
        "/rs:fill:%d:%d/plain/s3://%s/%s@webp",
        width, height, bucket, key,
    )
    mac := hmac.New(sha256.New, c.Key)
    mac.Write(c.Salt)
    mac.Write([]byte(path))
    sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
    return fmt.Sprintf("%s/i/%s%s", c.PublicBaseURL, sig, path)
}
```

The signing key + salt are 32+ byte random values stored in GCP Secret Manager and synced into the cluster via ExternalSecret. The same values are mounted into the imgproxy Deployment as `IMGPROXY_KEY` and `IMGPROXY_SALT`.

If the keys ever drift, every URL signed with one fails verification on the other — a clear, loud failure mode (every image returns 403).

---

## Auth model

This is the most nuanced part of the architecture. Image URLs need to coexist with three constraints:

1. **Cloudflare wants to cache by URL.** Per-user URLs destroy hit rate.
2. **`<img src>` and `AsyncImage` don't add auth headers.** Custom URLSession wiring at every image-loading site is unworkable.
3. **The catalog is public.** Item images are meant to be seen by anyone discovering what's nearby.

### The four options

| Option | How it works | CDN-friendly | Right for |
|---|---|---|---|
| **A. Public signed URLs** | Signature makes URL unguessable; anyone with the URL can fetch | ✅ Yes — same URL for all users | Public catalog images |
| **B. Per-user signed URLs** | Server signs with user UID embedded; each user gets a unique URL | ❌ No — cache fragments per user | Private documents per user |
| **C. Short-lived signed URLs** | Signature includes expiration; URL works for a window (e.g. 1 hour) | ⚠️ Within the validity window, yes; URLs rotate when keys do | Business drafts, time-limited access |
| **D. Token-protected URLs** | Every fetch requires a Bearer header | ❌ No — every user pays full transformation cost | Genuinely private data with no cacheability requirement |

### Recommendation for Cove

**Per-image-class strategy:**

| Image class | Strategy | Expiry |
|---|---|---|
| Active catalog (`is_active = true` on the item) | Option A — public signed | Effectively unlimited |
| Business drafts (`is_active = false`, not yet published) | Option C — short-lived signed | 1 hour, refreshed via authenticated endpoint |
| Truly private (future: business verification documents, receipts) | Option D — token-protected | Per-request auth, no CDN |

The implementation is straightforward: `cove-catalog` checks the item state when constructing the URL and decides which signing mode to use. imgproxy's `IMGPROXY_TOKEN_EXP` config supports verifying the expiry portion of the signature.

### "But the catalog is auth-only — why is the image URL public?"

Image **URLs** are public; the **API that produces them** is not. To discover an item image's URL, a client must first call `/items/search` or `/items/{id}` with a valid Firebase ID Token. The Bearer-token check at `cove-api` happens *before* the URL is returned.

Once a URL is in hand, anyone can fetch the bytes — but the URL is unguessable (HMAC-SHA256 signature), and you can't enumerate them without going through the authenticated API. This is the same pattern Etsy, Shopify storefronts, Amazon product images, and every major marketplace uses. Authenticated image serving is reserved for things like medical records, financial documents, and other categories where bytes leaking would be a real harm — not for item catalog images.

---

## Caching

The architecture is layered specifically so the cluster does each transformation **once, ever**:

```
Layer        Caches                          Lifetime
─────        ──────                          ────────
Cloudflare   Variant URL → variant bytes     1 year (immutable URLs)
imgproxy     (none; relies on Cloudflare)    —
Cluster      Garage → original bytes         indefinite
```

### Cache hit rate

For a typical catalog browse session:
- First user to view item X at variant `md`: imgproxy transforms (~30-80ms libvips), Cloudflare caches
- Every subsequent user requesting the same variant URL: served from Cloudflare edge (~10-30ms total round-trip), cluster never sees the request

Because URLs are deterministic (same source key + same variant = same URL across all callers), every item's variants converge to the cache quickly. The cluster's imgproxy pod handles a small, bounded number of transformations: **(images uploaded) × (variants in catalog)**. At 1,000 items with 5 images each and a 5-variant catalog, that's 25,000 transformations across the lifetime of the item. Negligible.

### Cache headers from imgproxy

The Cloudflare edge cache doesn't kick in automatically for our URL pattern — the path ends in `@webp` (imgproxy's output format suffix), not `.webp`, so Cloudflare's static-asset extension heuristic doesn't match. What actually triggers caching is the **origin response headers** imgproxy sends:

```http
Cache-Control: public, max-age=31536000, immutable
ETag: "<sha256-of-bytes>"
```

Cloudflare's default "Respect Origin Headers" behavior on the Free plan caches based on these regardless of URL pattern. `immutable` tells Cloudflare (and browser caches) that the URL's response will never change — they can serve from cache without revalidation. This is safe because the URL itself encodes the content (via `media_key` = SHA-256 of source bytes). If the source changes, it gets a new key, which produces new URLs.

### Cloudflare configuration

The Free plan covers everything we need: edge caching, ~~unlimited~~ bandwidth, basic DDoS protection. The paid features (Argo Smart Routing, Tiered Cache, Cache Reserve) trim 20-30ms off transit and matter at much higher traffic — they're not load-bearing for Cove.

Optionally, a single Cache Rule in the Cloudflare dashboard provides belt-and-suspenders coverage and lets you override TTL without redeploying imgproxy:

- **Match:** Hostname is `api.coveapp.dev` AND URI Path matches `/i/*`
- **Action:** Eligible for cache, Edge TTL 1 year

Free plan allows up to 5 Cache Rules. With the origin headers above already doing the work, this rule is optional.

### When does the cache miss?

- First request for a (source, variant) combination since deployment
- A new variant is added to the catalog
- The signing key rotates (every URL becomes invalid → forces re-signing on the server and re-fetching by clients)

The first two are normal cache-warm scenarios. The third is operationally significant: rotate keys rarely (or not at all), and have a plan if you need to.

---

## Pre-warming

Optionally, `cove-media` can pre-warm Cloudflare's cache right after a successful upload:

```go
go func(key string) {
    for _, variant := range []string{"thumb", "sm", "md", "lg", "xl"} {
        url := imgproxy.SignedURL(bucket: "cove-media", key, variant)
        // HEAD request: warms Cloudflare's cache without downloading bytes
        _, _ = http.Head(url)
    }
}(key)
```

Errors are ignored — if pre-warming fails, the first real user request just triggers a normal cache miss and continues. This is purely opportunistic optimization to make the first user of a new item see snappy load times.

For items with very high traffic, the variants stay warm at the Cloudflare edge naturally; pre-warming is mostly useful for the long tail (new items, infrequently-viewed items where the cache might have evicted).

---

## Garbage collection

When an item is deleted, `ON DELETE CASCADE` removes its `media` rows. The Garage objects themselves are **not** automatically removed — we want to keep them briefly in case a business changes its mind, and content-addressing means the same image might still be referenced by another item.

A small periodic job sweeps unreferenced objects:

```sql
-- Find Garage keys referenced by no media row.
-- Run weekly; delete objects older than 30 days that don't appear in this query.
SELECT DISTINCT media_key FROM catalog.media;
```

The job lists Garage objects, diffs against the SELECT, and deletes any object that is:
- Not referenced in `media`
- Older than 30 days (gives businesses a window to recover)

It must skip the hand-uploaded prefixes, `images/categories/` and `images/cities/`. Those are referenced from `catalog.categories` and `directory.cities`, not `media`, so the diff would otherwise delete them.

This stays out of the hot path entirely.

---

## What's deferred

These are real future requirements but explicitly out of scope for v1:

- **HEIC input** — iPhone's default capture format. govips supports it when built with HEIC support; defer until business upload UX exists and we can test end-to-end.
- **sRGB color-space normalization** — Adobe RGB and P3 sources render with shifted colors when imgproxy converts at delivery time. Normalizing on upload avoids surprises; deferred because most phone uploads are already sRGB.
- **Videos** — would need a separate pipeline (HLS/DASH transcoding, manifest generation, per-bandwidth renditions). No imgproxy equivalent for video that fits this stack cleanly.
- **Documents** (business certifications, ingredient lists as PDFs) — would use Option D (token-protected, no transformation, just signed-URL serving).
- **Watermarking** — imgproxy supports it; not a v1 requirement.
- **AI-driven cropping** (face detection, salient-object detection) — imgproxy supports `gravity:smart`; defer until v1 catalog shows it's needed.
- **AVIF output** — modern format, ~20% smaller than WebP. Add as a new variant suffix when iOS / web client adoption justifies the imgproxy CPU cost increase.
- **Per-business signing keys** — would let us revoke one business's image access without rotating the global key. Defer until the owner portal exists.

Each of these can slot in without disturbing the v1 architecture — add a new endpoint, new variant, new field on `media`, or new background job. The data model and serving model don't need to change to accommodate them.

---

## References

- [Data Model](DATA_MODEL.md) — the canonical data model (service layout, schema, polymorphic media table)
- [Postgres Primer](POSTGRES_PRIMER.md) — Postgres mechanics
- [Backend Infrastructure](BACKEND_INFRASTRUCTURE.md) — cluster topology, deployment, Garage
- [imgproxy documentation](https://docs.imgproxy.net/) — full options reference, signing details, deployment guides
