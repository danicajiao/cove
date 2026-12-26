# iOS App Architecture

This document covers the Cove iOS app's architecture — how it's structured, how data flows, and how key systems work.

## Contents

- [Overview](#overview)
- [Project Structure](#project-structure)
- [Authentication & Navigation](#authentication--navigation)
- [Tab Structure](#tab-structure)
- [ViewModels](#viewmodels)
- [Global State](#global-state)
- [Networking](#networking)
- [Item Type System](#item-type-system)
- [Key Data Flows](#key-data-flows)
- [Not Yet Implemented](#not-yet-implemented)
- [Firebase Data Model (historical)](#firebase-data-model-historical)

---

## Overview

Cove uses **MVVM (Model-View-ViewModel)** with SwiftUI. State is managed through a combination of `@StateObject`, `@EnvironmentObject`, and `@Published` properties.

The app talks to two separate backends:
- **Firebase** — Auth (sign-in) only. Accessed directly through the Firebase iOS SDK. Firestore and Firebase Storage were retired in Phase 3.
- **cove-api gateway** — the custom K3s-hosted backend. All calls go through `CoveAPIClient`, which is generated from the gateway's OpenAPI spec. Image loading goes through this path via `CoveAPIImageRepository`.

---

## Project Structure

```
apps/ios/Cove/
├── Supporting Files/     # App entry point (CoveApp.swift), Info.plist
├── Models/               # Data models and global state (AppState, FavoritesStore, FollowStore, TabState, AccountPrompt, DetailsConfirming, DiscoveryItem, LocationProvider, etc.)
│                         #   Note: Path, AuthState, AuthMethod enums are defined in AppState.swift;
│                         #   Apple, Google and Facebook sign-in are in AppState+SocialSignIn.swift
├── View Models/          # Business logic (HomeViewModel, PlaceViewModel, BusinessViewModel, etc.)
├── Views/                # SwiftUI views organized by feature
│   ├── Account/          # AccountSheetView (the guest sign-up sheet)
│   ├── Business/         # BusinessView (a business's page)
│   ├── Onboarding/       # UsernameOnboardingView, InterestOnboardingView
│   ├── Place/            # PlaceView (a place's page, with a market's vendors and the operator's other locations)
│   ├── Profile/          # ProfileHeaderView, StatsRowView, ProfileRowView, GuestPromptCardView
│   └── ...               # HomeView, FavoritesView, ItemDetailView, ProfileLoadErrorView, auth views
├── Components/           # Reusable UI components (ItemCard, CategoryCard, PlaceCard, BusinessCard, SignalChip, BusinessLogo, ItemHeader, BadgedTitle, RatingReviews, VerificationBadge, VerificationSection, PageVerificationSection, VerificationScroll, ShareButton, BookmarkButton, RotatingCityBadge, FilmGrain, DetailScreen, etc.)
├── Networking/           # CoveAPIClient, APIEnvironment, repositories, generated OpenAPI spec
├── Styles/               # Custom button styles and shadow modifiers
├── Constants/            # Design token constants (Spacing.swift, Radius.swift) and LevelOneCategories
└── Resources/            # Assets, fonts (Gazpacho, Lato), Rive animations
```

---

## Authentication & Navigation

### Auth-Driven Routing

`CoveApp` is the root of the app. It switches on `AppState.authState` (six cases) to decide which UI to show:

```mermaid
flowchart TD
    CoveApp["CoveApp (root)<br/>switches on AppState.authState"]
    CoveApp -->|".loggedOut"| Auth["auth flow"]
    Auth -->|"network available"| Welcome["WelcomeView"]
    Auth -->|"no network"| Splash["SplashView"]
    CoveApp -->|".needsUsernameOnboarding"| UN["UsernameOnboardingView"]
    CoveApp -->|".needsInterestOnboarding"| IO["InterestOnboardingView"]
    CoveApp -->|".loggedIn / .guest"| Main["MainView (tab bar)"]
    CoveApp -->|".profileLoadFailed"| Err["ProfileLoadErrorView"]
    Welcome -.->|"Get started (guest)"| IO
    UN -.->|"username set"| IO
    IO -.->|"interests_onboarded"| Main
```

`AppState` holds `@Published var authState: AuthState`:

| Case | Shown | Meaning |
|---|---|---|
| `.loggedOut` | `WelcomeView`, `LoginView` or `SignupView` (`SplashView` with no network) | No Firebase user |
| `.needsUsernameOnboarding` | `UsernameOnboardingView` | Signed-up user with no profile or no username |
| `.needsInterestOnboarding` | `InterestOnboardingView` | Interests not picked yet (guests and signed-up users) |
| `.loggedIn` | `MainView` | Signed-up user, fully onboarded |
| `.guest` | `MainView` | Anonymous Firebase user with a guest profile and interests picked |
| `.profileLoadFailed` | `ProfileLoadErrorView` | Signed in, but the profile couldn't be loaded. Its retry button calls `AppState.retryProfileLoad()` |

`MainView` also stays on screen during `.needsUsernameOnboarding` and `.needsInterestOnboarding` while the sign-up sheet is open (`showsMainView` in `CoveApp.swift`). A guest who signs up from the sheet finishes onboarding inside it and ends up back where they were.

Auth navigation is owned locally by `CoveApp` via `@State private var authScreen: Path?`: `nil` shows `WelcomeView`, `.login` and `.signup` show those screens. It is reset to `nil` via `.onChange(of: appState.authState)` on logout. `WelcomeView` has two buttons: **Get started** starts a guest session (`AppState.startGuestSession`) and **Log in** opens `LoginView`. `SignupView` is reached from `LoginView`.

### Post-sign-in onboarding

A Firebase auth state listener in `AppState.init` calls `handlePostSignIn` whenever a user signs in, and sets `.loggedOut` when the user signs out. `handlePostSignIn` loads the `cove-user` profile (`GET /users/me`) and routes:

- **Guest** (anonymous Firebase user): no profile (404) → create a guest profile with `POST /users/me` and no body; then interests if not picked, then `.guest`. Guests never see username onboarding.
- **Signed-up user**: no profile or no username → `.needsUsernameOnboarding`; then interests if not picked, then `.loggedIn`.
- **Any other error** loading the profile → `.profileLoadFailed`.

For a signed-up user, entry into the app is gated on two `cove-user`-backed checks before reaching `.loggedIn`:

1. **Username** — if the signed-in user has no username, `authState` becomes `.needsUsernameOnboarding` and `UsernameOnboardingView` collects one. A new user's profile is created with `POST /users/me`. A guest who just linked a login already has a profile, so the username is set with `PATCH /users/me` (`AppState.hasProfile` picks between them).
2. **Interests** — `AppState` then loads the profile and reads the `interests_onboarded` flag. If `false`, `authState` becomes `.needsInterestOnboarding` and `InterestOnboardingView` fetches the category tree (`GET /categories`) and shows the level 1 categories as full-width cards with their wide images (`wide_image_key`), in the fixed order and pill colors from `Constants/LevelOneCategories.swift`. Tapping a card selects it and expands its level 2 categories as pills; tapping it again deselects it and clears its pills. Every selected level 1 and level 2 ID is saved via `PUT /users/me/interests` (which sets `interests_onboarded`). If already onboarded, it goes straight to `.loggedIn`.

Once both checks pass, `authState` flips to `.loggedIn` and `MainView` is shown. When interest onboarding finishes, `finishInterestOnboarding()` sets `.guest` for an anonymous user and `.loggedIn` otherwise.

### Supported Auth Methods

| Method | Provider |
|--------|----------|
| Guest | Firebase Auth anonymous sign-in (`signInAnonymously`) |
| Email/Password | Firebase Auth |
| Google | GoogleSignIn SDK → Firebase Auth |
| Facebook | FBSDKLoginKit → Firebase Auth |
| Apple | AuthenticationServices (`ASAuthorizationAppleIDProvider`) → Firebase Auth |

Apple, Google and Facebook sign-in live in `Models/AppState+SocialSignIn.swift`. Apple sign-in sends Apple the SHA-256 hash of a random nonce and Firebase the raw nonce, and builds the credential with `OAuthProvider.appleCredential(withIDToken:rawNonce:fullName:)`. Closing Apple's sheet, or the system's "Sign in to your Apple Account" prompt, shows no error. Apple sends the name and email only on the first authorization, so the app doesn't rely on them. It needs the `com.apple.developer.applesignin` entitlement (`Cove.entitlements`), Sign In with Apple on the App ID, and the Apple provider in Firebase (no Services ID or key, since sign-in is native only). Revoking a user's Apple token, which Apple requires when an account is deleted, waits for account deletion and needs those Firebase fields filled in.

### Guest browsing

Guests are anonymous Firebase users with a `cove-user` profile that has no username. They can browse, pick interests and record activity. Favorites, follows and "Confirm details" need an account: the gateway marks guest requests with `X-Cove-Guest: true`, `cove-user` (favorites, follows) and `cove-directory` (confirmations) answer those routes with 403 `account_required`, and `CoveAPIClient` turns that into `CoveAPIError.accountRequired`. See [Guest identity](BACKEND_INFRASTRUCTURE.md#guest-identity) in Backend Infrastructure.

**Linking a login keeps the guest's UID.** When the current user is anonymous, sign-up and log in link the new credential to the guest account instead of signing in:

- `signInOrLink(with:method:onFailure:)` (Apple, Google, Facebook) links the credential, and logs which way it went. If the login already belongs to another account (`credentialAlreadyInUse` or `emailAlreadyInUse`), it signs in to that account instead and the guest's data is dropped. Merging is out of scope.
- `emailSignUp` links an email credential for a guest, with the same fallback to `emailLogIn`.
- After a successful link, the ID token is refreshed so the gateway sees the new sign-in provider, then `handlePostSignIn` routes the user to username onboarding.

**Sign-up sheet.** When a guest tries an account-only action, the view calls `AppState.requireAccount(_:then:)` with an `AccountPrompt` (`.favorite`, `.follow`, `.confirmDetails`, `.createAccount` or `.logIn`). `MainView` presents `AccountSheetView` for `appState.accountPrompt`. The sheet starts on a short prompt, or straight on sign-up or log in when opened from the Profile tab. Sign-up, log in, username and interest onboarding all run inside the sheet. When the state reaches `.loggedIn`, the sheet closes and the pending action runs. "Not now", swiping down or signing out cancels it. The sheet can't be swiped away during onboarding.

Favoriting and "Confirm details" use the sheet. `LikeButton` calls `requireAccount(.favorite)` for a guest and retries with `FavoritesStore.addFavorite`, which only adds, since the account the guest ends up in may already have the item. `FollowButton` does the same with `requireAccount(.follow)` and `FollowStore.follow`. If the gateway refuses a favorite with `account_required` anyway, `FavoritesStore.accountRequired` is set and `MainView` opens the sheet without retrying. `PageVerificationSection` calls `requireAccount(.confirmDetails)` for a guest and confirms once they have an account; if the gateway refuses a confirmation with `account_required`, it opens the same sheet (see [Verification](#verification)).

**Profile tab.** For a guest, `ProfileView` shows `GuestPromptCardView` (Create account, Log in) in place of the profile header and stats, and hides the Profile and Security and Logins rows. Logging out as a guest asks for confirmation first, since the interest picks are lost.

**Cleanup.** `cove-user` deletes guest profiles idle for more than 30 days (see [Guest identity](BACKEND_INFRASTRUCTURE.md#guest-identity)).

### Navigation Enums

`Path` is defined in `Models/AppState.swift` alongside `AuthState` and `AuthMethod`. `CoveApp` uses its `.login` and `.signup` cases to pick the auth screen; `TabNavigationStack` uses the rest for in-tab navigation via `.navigationDestination(for: Path.self)`:

```swift
enum Path: Hashable {
    case login
    case signup
    /// fromPlaceId: the place the item was opened from (the place layout); nil elsewhere.
    case item(id: String, fromPlaceId: String? = nil)
    case place(id: String)
    case business(id: String)
    /// Discovery results scoped to a category subtree (ltree path + display name).
    case categoryResults(path: String, name: String)
}
```

---

## Tab Structure

`MainView` hosts a `TabView` with 4 labeled tabs (Home, Browse, Favorites, Profile; there is no Bag tab). Each tab is wrapped in a `TabNavigationStack` to support in-tab navigation (e.g., tapping an item from the Home tab pushes `ItemDetailView` without leaving the tab).

| Tab | Value | View | Status |
|-----|-----|------|--------|
| Home | `AppTab.home` | `HomeView` | Implemented |
| Browse | `AppTab.browse` | Placeholder `Text` | Not implemented |
| Favorites | `AppTab.favorites` | `FavoritesView` | Implemented |
| Profile | `AppTab.profile` | `ProfileView` | Implemented |

Tab selection is managed by `TabState` (`Models/TabState.swift`) — an `ObservableObject` that tracks `currentTab` and `previousTab` as `AppTab` values.

---

## ViewModels

### HomeViewModel
Serves `HomeView`, which matches the Figma Home view: a header over the covering city's photo with the greeting and the rotating city badge, search, then Search by category, Places near you, Featured, Popular items and Businesses with purpose. Places near you and Businesses with purpose each show at most `HomeViewModel.rowLimit` (10) results and Popular items at most `HomeViewModel.itemLimit` (4), which the app passes to the endpoints as `limit`. `HomeView` calls `load(displayScale:)` from `.task`, which loads every section at once and keeps sections already loaded; `forceRefresh` reloads them and locates again, though Home has no pull to refresh for now.

- **Location:** `LocationProvider` (`Models/LocationProvider.swift`) asks for when-in-use permission (`NSLocationWhenInUseUsageDescription`) and returns a `HomeLocation`. Without permission or a fix it returns `HomeLocation.fallback`, Denver Union Station, the point the Figma mock-ups measure from.
- **Header:** `city` comes from `GET /cities/nearest` through `HomeRepository` (`CoveAPIHomeRepository`), and is `nil` outside every city. `HomeView` shows the city's photo, or the bundled fallback photo when there is no city or photo (see [Design System](DESIGN_SYSTEM.md#components)). `badgeText` ("DENVER, CO •") comes from reverse geocoding the device's own location with `LocationProvider.cityAndState`, so the fallback point gets no badge. `greeting(at:)` gives the time-of-day greeting with the user's first name, or "neighbor" for guests.
- **Places near you and Businesses with purpose:** `places` from `GET /places` and `businesses` from `GET /businesses`, both through `HomeRepository` around the location.
- **Popular items:** `items` from `GET /discovery` through `ItemRepository` (`CoveAPIItemRepository.fetchHome(limit:)`), cached in memory for 5 minutes. Items with a `sale_price_cents` show the Item Card's sale variant.
- **Search by category:** every level 1 category from `GET /recommendations/categories` via `CoveAPIClient`, with the user's picks first, kept in server order. It prefetches each card's image and records `category_tap` attention events when a card is tapped.

A section that is empty or fails shows "No … yet" instead of a spinner. Previews use `PreviewHomeRepository` (`Networking/Repositories/Preview/PreviewDirectoryRepositories.swift`), which returns the Figma data.

### ItemDetailViewModel
Serves `ItemDetailView`, which matches the Figma item views. Initialized with an `itemId` and, when the item was opened from a place view, that place's `fromPlaceId` (`Path.item(id:fromPlaceId:)`; `ItemCard(item:fromPlaceId:)` passes it). `ItemDetailView` calls `fetch()` from `.task`: it locates the person the way Home does (`LocationProvider`, or `HomeLocation.fallback`), loads `GET /items/{id}` with `lat`/`lon` so each place has its distance, nearest first, then loads at once the maker (`GET /businesses/{id}`, for its website and whether it runs any places), the maker's items (`GET /items?business_id=&limit=5`, only without a `fromPlaceId`), the origin place (`GET /places/{id}`, only with one, for its items) and the category tree (`GET /categories`, for the header's "Parent · Category"). A section whose request fails stays hidden; only a failed item request shows the error state.

It depends on three repositories, each with a `CoveAPI*` default: `ItemRepository` (`fetchItem(id:lat:lon:)`, `fetchBusinessItems(businessId:limit:)`, `fetchCategories()`, `confirmItem(id:)`), `PlaceRepository` (`fetchPlace(id:lat:lon:)`) and `BusinessRepository` (`fetchBusiness(id:)`). `CoveAPIClient` gained `item(id:lat:lon:)`, `items(businessId:limit:)` and `place(id:lat:lon:)` for them.

It works out each row, up to `rowLimit` (4), and the view hides a row with nothing in it:

- **From a place:** `viewingFrom` (that place only), `moreAtThisLocation` (the place's other items), `alsoAvailableAt` (every other place with the item).
- **From anywhere else:** `makerLocations` (places with the item that the maker operates), `moreFromMaker` (its other items), `alsoAvailableAt` (places the maker doesn't operate). With an unknown maker, or one that runs no places, the first two are empty and every place is under Also available at.

Above the rows: a photo carousel from `media` (the primary photo first, with page dots), the Item Header with `categoryPath` and `priceNote`, and Rating & Reviews with mock values. The header's Verification Badge and the Verification Section at the top of More details show the item's `verification` (see [Verification](#verification)); More details also has the maker's website. The top bar has `BackButton` and `ShareButton`, which shares the item's name. Previews use `PreviewItemRepository` and `PreviewMakerRepository` (`Networking/Repositories/Preview/PreviewCatalogRepositories.swift`) with `PreviewPlaceRepository`. [Item Availability](ITEM_AVAILABILITY.md#the-place-list-on-item-details) has the product rules behind the rows.

### FavoritesViewModel
Serves `FavoritesView`. Fetches the current user's favorites through `FavoritesRepository` (`CoveAPIFavoritesRepository`). `GET /users/me/favorites` returns each item's `ItemSummary`, most recently favorited first, so no per-item fetch is needed. Publishes `favorites: [DiscoveryItem]` and `isLoading`.

### PlaceViewModel
Serves `PlaceView`. Initialized with a `placeId`, it locates the person the way Home does (`LocationProvider`, or `HomeLocation.fallback`), then loads `GET /places/{id}` with `lat`/`lon` through `PlaceRepository` (`CoveAPIPlaceRepository.fetchPlace(id:lat:lon:)`, which calls `CoveAPIClient.place(id:lat:lon:)`) and publishes `place`, `verification`, `isLoading` and `errorMessage`. It confirms the place's details with `confirmPlace(id:)` ([Verification](#verification)). The place carries its operator (`operated_by`, absent when the operator has no page), the operator's signals, the items available there, its vendors and `other_locations`, the operator's other places with their distances, nearest first. `otherLocations` is empty when the place has no operator. `PlaceView` shows a "Vendors" row of `BusinessCard`s with each vendor's schedule and note, "Available here" as `ItemCard`s that open the item in its place layout (`fromPlaceId`), "Other {business} locations" as compact `PlaceCard`s (hidden when there are none), and More details: verification, "Run by" the operator (linking to `Path.business`, or "Not added yet" without one), website, address and hours.

### BusinessViewModel
Serves `BusinessView`. Initialized with a `businessId`, it locates the person the way Home does (`LocationProvider`, or `HomeLocation.fallback`), then loads `GET /businesses/{id}` with `lat`/`lon` through `BusinessRepository` (`CoveAPIBusinessRepository.fetchBusiness(id:lat:lon:)`, which calls `CoveAPIClient.business(id:lat:lon:)`) and publishes `business`, `verification`, `isLoading` and `errorMessage`. It confirms the business's details with `confirmBusiness(id:)` ([Verification](#verification)). `BusinessView` shows the business's signals, the places it runs under "Their locations" and the places it sells at under "Also available at", nearest first, each as a `PlaceCard` with its distance that links to `Path.place`. `ItemDetailViewModel` loads the maker without a location: it only checks whether the maker runs any places.

Both pages use `DetailScreen` for the cover, sheet and back button, and `SignalChipRow` for signals. The cover is the page's photo: the business's `cover`, or the place's `image`. With none, or while it loads, it shows a symbol for the kind of page. As in Figma, the 300 pt cover runs under the status bar, the same as the item view's photos: the scroll view ignores the top safe area, and the back button sits below it. Pulling down past the top grows the cover from its bottom edge, as Home's header photo and the item view's photos do, so the edge stays under the sheet's rounded corners. `PreviewDirectoryRepositories.swift` (`Networking/Repositories/Preview/`) has the preview implementations of both repositories.

### Verification

Business, place and item pages show their verification level ([Data Model: Verification levels](DATA_MODEL.md#verification-levels)) in two places: a badge after the name in the header, and the Verification Section at the top of More details.

- **`VerificationBadge`** (`Components/`): the level's symbol in a 24×20 slot. `Components.Schemas.Verification.badgeLevel` maps the API's `level` to it.
- **`BadgedTitle`**: the page title with the badge drawn inline after the last word, so the two wrap together. `BusinessView` and `PlaceView` use it in their headers, and `ItemHeader` on the item view. On a page with a Verification block, tapping the badge scrolls to it.
- **`VerificationScroll`**: the scroll plumbing behind that tap. The page's scroll view adopts `scrollsToVerification(room:)` (`DetailScreen` does it for business and place views, `ItemDetailView` for itself), and the block adopts `verificationScrollTarget()`, which leaves room for the floating top bar.
- **`VerificationSection`**: the block itself, built from a `Page` (`.business`, `.place` or `.item`) and a `Verification`. It shows the level, the detail line and the prompts; the copy is in its `detail(for:verification:now:)`, `prompt(for:verification:)` and `claimPrompt(for:verification:)`. Unclaimed pages get "Confirm details" (plus "Claim this page" on businesses and places); claimed pages get only "Suggest an edit". While a confirmation is sending the link reads "Confirming…", and once `confirmed_by_me` is true it reads "You confirmed these details" (no Figma design for that state yet). "Claim this page" and "Suggest an edit" show a "Coming soon" alert.
- **`PageVerificationSection`**: wires `VerificationSection` to a page's view model. It shows nothing when the page has no `verification`.

**The confirm flow.** `BusinessViewModel`, `PlaceViewModel` and `ItemDetailViewModel` conform to `DetailsConfirming` (`Models/DetailsConfirming.swift`). Each publishes `verification` (from its detail response) and `confirmation` (`ConfirmationState`: `isConfirming`, `errorMessage`, `needsAccount`), and implements `sendConfirmation()` with its repository's `confirmBusiness(id:)`, `confirmPlace(id:)` or `confirmItem(id:)`. These call `CoveAPIClient.confirmBusiness(id:)`, `confirmPlace(id:)` and `confirmItem(id:)` in `Networking/CoveAPIClient+Directory.swift`, which `POST` to `/businesses/{id}/confirmations`, `/places/{id}/confirmations` and `/items/{id}/confirmations`. The shared `confirmDetails()` sends it and replaces `verification` with the response, so the badge and the block update without reloading the page.

1. "Confirm details" in `PageVerificationSection`. For a guest (`appState.authState == .guest`), it calls `appState.requireAccount(.confirmDetails)` with `confirmDetails()` as the action to run after sign-up.
2. Otherwise `confirmDetails()` sends the request. A 403 `account_required` becomes `CoveAPIError.accountRequired`, sets `confirmation.needsAccount`, and the view opens the same sign-up sheet. Any other failure, including a 404 (which the repository turns into `RepositoryError.notFound`), sets `errorMessage`, shown in a "Couldn't confirm" alert, and the block stays as it was.
3. On success the new `verification` replaces the old one.

Previews use the preview repositories, whose confirm methods return the page's verification with one more confirmation (`Verification.confirmedInPreview()`).

### ProfileViewModel
Serves `ProfileView`. Reads display name, initials and photo URL from `Auth.auth().currentUser`, and loads the `cove-user` profile via `UserRepository` (`CoveAPIUserRepository`) in `fetchProfile()`.

---

## Global State

### AppState
Injected at the root via `.environmentObject`. Owns:
- `authState` — drives the root UI split between auth flow and main app
- All sign-in/sign-out methods for every auth provider, including `startGuestSession`, `signInOrLink` and guest linking in `emailSignUp`
- `accountPrompt` and `requireAccount(_:then:)` — the guest sign-up sheet and the action to retry after sign-up
- `isGuest` — true while the Firebase user is anonymous

### FavoritesStore
Injected at the root (`CoveApp`) via `.environmentObject` and available throughout the entire app. Owns:
- `favoriteIds: Set<String>` — the set of favorited item IDs for the current user
- `isTogglingFavorite: Bool` — prevents concurrent toggle operations
- Listens to `Auth.auth().addStateDidChangeListener` to load favorites on sign-in and clear them on sign-out. Guests (anonymous users) never load favorites
- `toggle(_:categoryId:)` — optimistically updates `favoriteIds` locally, then syncs to `cove-user` via `CoveAPIFavoritesRepository` (`POST`/`DELETE /users/me/favorites/{itemId}`)
- `addFavorite(_:categoryId:)` — adds an item only if it isn't already a favorite. Used to retry a guest's favorite after sign-up
- `accountRequired: Bool` — set when the gateway refuses a favorite with `account_required`
- Used by `LikeButton` to read and mutate favorite state across all views

### FollowStore
Injected at the root (`CoveApp`) next to `FavoritesStore`, so a follow made on one screen shows on every other. Owns:
- `followedIds: Set<String>` — the IDs of the businesses and places the user follows (business and place IDs never collide, so one set holds both)
- `pendingIds: Set<String>` — targets with a write in flight; their buttons are disabled until it ends
- Listens to the Firebase auth state like `FavoritesStore`: loads follows on sign-in, clears them on sign-out, never loads for guests
- `toggle(_:)` — takes a `FollowTarget` (`.business(id:)` or `.place(id:)`), updates `followedIds` straight away, then writes through `CoveAPIFollowRepository` (`POST /users/me/follows`, `DELETE /users/me/follows/{entityId}`) and puts it back if the write fails
- `follow(_:)` — follows only if not already following. Used to retry a guest's follow after sign-up
- `countChanges: [String: Int]` — how far each page's follower count has moved through follows (+1) and unfollows (-1) made in the app since launch, reverted with a failed write and kept across sign-out. `FollowerCountLabel` in the business and place headers shows the page's `follower_count` plus the change since it read it, so the count moves with the button, wherever the follow was made
- Used by `FollowButton` in the business and place headers and on Business Cards

---

## Networking

The app has two completely separate networking tracks. They never share code.

```mermaid
flowchart LR
    subgraph fb["Firebase SDK · Google-managed"]
        FA["FirebaseAuth<br/>auth token issuance only"]
    end
    subgraph gw["cove-api gateway · K3s homelab via Cloudflare Tunnel"]
        Client["CoveAPIClient"] --> API["cove-api"]
    end
```

`CoveAPIClient` is the sole path to the gateway — all calls go through it, including image loading via `CoveAPIImageRepository`. The two tracks never share code; the Firebase ID token issued on the left is attached as a `Bearer` header to requests on the right.

### APIEnvironment

`APIEnvironment` selects the server URL at compile time:

```swift
// Debug builds → staging-api.coveapp.dev
// Release builds → api.coveapp.dev
static var current: APIEnvironment {
    #if DEBUG
        return .staging
    #else
        return .production
    #endif
}
```

This means TestFlight builds hit staging automatically; App Store builds hit production. No runtime toggle, no Info.plist key.

---

### CoveAPIClient

`CoveAPIClient` is the only path the iOS app uses to call cove-api. It wraps a generated `Client` struct produced by `swift-openapi-generator` from the gateway's OpenAPI spec.

**How the generation works:**

```mermaid
flowchart TD
    SRC["services/cove-api/api/openapi.yaml<br/>backend source of truth"]
    SRC -->|"manual copy when spec changes<br/>cp … → Networking/Generated/openapi.yaml"| COPY["Cove/Networking/Generated/<br/>openapi.yaml — iOS copy of the spec<br/>openapi-generator-config.yaml — types + client"]
    COPY -->|"⌘B triggers the OpenAPIGenerator build plugin"| GEN["DerivedData/.../GeneratedSources/<br/>Types.swift — Components.Schemas.* structs<br/>Client.swift — one typed method per operation<br/>(never checked in, never edited)"]
    GEN -->|"compiled into the app binary"| WRAP["Cove/Networking/CoveAPIClient.swift<br/>thin wrapper — what ViewModels call"]
```

The generated files live in DerivedData and are never committed. They recompile automatically whenever `openapi.yaml` changes.

**What `CoveAPIClient` adds on top of the generated `Client`:**

| Concern | How it's handled |
|---|---|
| Server URL | `APIEnvironment.current.baseURL` — staging in Debug, prod in Release |
| Auth | `FirebaseAuthMiddleware` injects `Authorization: Bearer <token>` on every request |
| Response unwrapping | Each method switches over the generated response enum and returns a plain Swift type |
| Errors | `CoveAPIError` (`Networking/CoveAPIError.swift`): `.unexpectedStatus(Int)`, `.invalidResponseBody(String)`, and `.accountRequired` for a guest's 403 on favorites, follows and confirmations |
| Shared instance | `CoveAPIClient.shared` for standard use; injectable `serverURL` + `session` for tests |

**Calling an endpoint:**

```swift
// What a ViewModel or repository calls:
let health = try await CoveAPIClient.shared.health()
// health.service == "cove-api"
// health.status  == "ok"
// health.commit  == "a3f8c12"
```

---

### FirebaseAuthMiddleware

A `ClientMiddleware` that runs on every outgoing request to cove-api. It fetches the current Firebase user's ID token and injects it as a Bearer header before forwarding the request.

```mermaid
flowchart TD
    Call["CoveAPIClient.shared.health()"]
    Call --> MW["FirebaseAuthMiddleware.intercept(...)"]
    MW --> Tok["Auth.auth().currentUser? → get ID token"]
    Tok --> Hdr["request.headerFields[.authorization] = Bearer {token}"]
    Hdr --> Send["URLSessionTransport → staging-api.coveapp.dev"]
    Send --> Resp["response decoded into<br/>Components.Schemas.HealthResponse"]
```

Routes that opt out of auth (e.g. `GET /health`) receive the header anyway — the gateway ignores it. This keeps the middleware unconditional with no per-route branching.

If no user is signed in the request is forwarded without a header. Unauthenticated routes continue to work; protected routes receive a 401 from the gateway.

---

### Adding a new gateway endpoint

When a new route is added to cove-api:

1. Backend adds the route to `services/cove-api/api/openapi.yaml`
2. Copy the updated spec into iOS:
   ```bash
   cp services/cove-api/api/openapi.yaml apps/ios/Cove/Networking/Generated/openapi.yaml
   ```
3. Build (`⌘B`) — the plugin regenerates `Types.swift` and `Client.swift`
4. Add a method to `CoveAPIClient.swift` that calls the generated method and unwraps the response

---

### ImageRepository — protocol and active implementation

Image loading is abstracted behind the `ImageRepository` protocol (`Networking/Repositories/ImageRepository.swift`). Views access it through the SwiftUI environment. The environment key defaults to `CoveAPIImageRepository()`, and `CoveApp` also injects it explicitly on `MainView()` whenever the main app is shown.

```swift
// Protocol — key-based: takes the Garage object key directly
protocol ImageRepository: Sendable {
    func imageURL(for key: String) async throws -> URL
}
```

The environment key provides a default of `CoveAPIImageRepository()`, so views receive the correct implementation without explicit injection at each call site. Tests and Previews override it with a mock via `.environment(\.imageRepository, mock)`.

**`CoveAPIImageRepository`** is the active implementation. It:
1. Strips the `images/` prefix from the Garage key to get the bare filename
2. Calls `api.imageURL(filename:width:height:)` on the injected `CoveAPIClient` (defaults to `.shared`) — the `GET /images/{filename}/url` gateway endpoint
3. Returns the signed imgproxy URL ready for `AsyncImage`

`FirebaseImageRepository` was removed in Phase 2. There are no remaining references to Firebase Storage in the iOS codebase.

---

## Item Type System

The app has one model per shared gateway schema, and every card takes its Summary:

| Card | Takes | Built from |
|---|---|---|
| `ItemCard` | `DiscoveryItem` | `ItemSummary` (`DiscoveryItem(summary:)`) |
| `PlaceCard` | `Components.Schemas.PlaceSummary` | Used as generated |
| `BusinessCard` | `Components.Schemas.BusinessSummary` | Used as generated |

`DiscoveryItem` (`Models/DiscoveryItem.swift`) wraps an `ItemSummary` and adds display helpers: `madeBy` (the maker's name, or "Other"), `price` and `salePrice` in dollars, and `image`. Every list of items builds it from its Summary: discovery results, place items, favorites, and the item page's `value1`.

Context schemas such as `NearbyPlace`, `ItemPlace`, `OtherLocation`, `BusinessPlace`, `PlaceVendor`, `VendorPlace` and `FavoriteItem` are `allOf`s, which swift-openapi-generator splits into `value1` (the Summary) and `value2` (the context fields). Context fields travel beside the Summary, not inside the card model: `PlaceCard` takes `distanceM`, an optional `detail` line (Home passes the area) and an optional `availability` line (previews only, until there's availability data), and `BusinessCard` takes a `detail` line (a vendor's schedule and note) that replaces the description. Detail pages (`ItemDetail`, `PlaceDetail`, `BusinessDetail`) split the same way.

Categories are data, served by `GET /categories`.

---

## Key Data Flows

### App Launch → Items Displayed

```
1. CoveApp checks authState → .loggedIn
2. MainView shown with HomeView in first tab
3. HomeView .task → viewModel.load(displayScale:), which runs these at once:
   a. GET /recommendations/categories → categories → CategoryCard row
   b. CoveAPIItemRepository → GET /discovery → DiscoveryItems → Popular items ItemCard grid
   c. LocationProvider → device location (or Denver Union Station), then at once:
      - CoveAPIHomeRepository → GET /cities/nearest → header photo
      - reverse geocoding → city badge
      - CoveAPIHomeRepository → GET /places → Places near you PlaceCards
      - CoveAPIHomeRepository → GET /businesses → Businesses with purpose BusinessCards
```

### Item Tap → Detail View

```
1. User taps ItemCard
2. NavigationLink(value: Path.item(id:fromPlaceId:)) fires (fromPlaceId only from a place view's Available here, or the item view's More at this location)
3. TabNavigationStack routes to ItemDetailView(itemId:fromPlaceId:)
4. .task → fetch: location, then the item with distances, then maker, maker's items, origin place, categories
5. UI renders the place layout or the maker layout
```

### Place and Business Pages

```
1. User taps a place card on ItemDetailView, or a Place Card on Home → NavigationLink(value: Path.place(id:)).
   A Business Card on Home goes straight to step 4 via Path.business(id:)
2. TabNavigationStack routes to PlaceView(placeId:) → PlaceViewModel → location → GET /places/{id}?lat=&lon=
3. User taps the operator's name under "Run by" in More details, or a vendor's BusinessCard → Path.business(id:)
4. TabNavigationStack routes to BusinessView(businessId:) → BusinessViewModel → GET /businesses/{id}
5. A PlaceCard under "Their locations" or "Also available at" (business view), or "Other {business} locations" (place view) → Path.place(id:) again
```

### Sign Out

```
1. User taps "Log Out" in ProfileView → confirmation alert ("Log out of guest mode?" for a guest)
2. appState.logOut() called (works for every provider, including guests)
3. Firebase Auth signOut()
4. Provider-specific cleanup when that provider was linked (GIDSignIn.signOut() / LoginManager().logOut())
5. authState = .loggedOut → CoveApp resets authScreen = nil → WelcomeView shown
```

---

## Not Yet Implemented

| Feature | Location |
|---------|----------|
| Browse tab | Placeholder `Text` in `MainView` |
| Search | `TextField` in `HomeView` is present but not connected |
| Reviews | `RatingReviews` on `ItemDetailView` shows mock values and its button does nothing |
| Claim this page, Suggest an edit, Add hours | The Verification Section's links and a place's "Add hours" show a "Coming soon" alert |
| Visit lists | `BookmarkButton` on compact place cards has an empty action (#479); the item view has no bottom bar yet |
| Section header links | "See all" and "Map" in `SectionHeader` are drawn but open nothing |
| Profile editing | `ProfileRowView` items are not wired up |

---


## Firebase Data Model (historical)

> **Retired in Phase 3.** Firestore is no longer used for structured data. This section is preserved for reference when reviewing git history or understanding legacy code.

### Collections

| Collection | Purpose |
|------------|---------|
| `products` | All product listings |
| `product_details` | Type-specific product details (keyed by `productDetailsId`) |
| `brands` | Brand/store info shown in the Home "Stores" section |
| `users/{uid}/favorites` | Per-user favorited product IDs |

### Product Document Structure

```
products/{productId}
  ├── categoryId: String          // Firestore-era field; replaced by ltree category path in Phase 3
  ├── defaultPrice: Float
  ├── defaultImageURL: String     // Garage object key, e.g. "images/<sha256>.webp"
  ├── productDetailsId: String    // Foreign key to product_details
  ├── isFavorite: Bool?           // Set client-side after favorites query
  ├── createdAt: Timestamp
  └── info: { ... }              // Type-specific nested object
```

Note: `defaultImageURL` previously held a Firebase Storage `gs://` URL. As of Phase 2 it holds a Garage object key (`images/<sha256>.webp`). The same key format applies to `brands.imageURL`.

### Image Loading

Product images were loaded from Firestore document keys and resolved to signed imgproxy URLs via `CoveAPIImageRepository`. Firebase Storage was retired in Phase 2; `FirebaseImageRepository` is removed.
