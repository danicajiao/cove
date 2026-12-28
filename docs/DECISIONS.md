# Decisions

A short record of decisions that shape Cove's model and architecture: what was decided, why, and where the detail lives. The design docs hold the full description; this page is the index of *why*, so a decision made in a PR or an issue comment can still be found later.

Add an entry when a decision changes the model, an API contract, or how things ship. Keep each one to a few lines and link to the doc section, issue or PR that has the detail. Newest first. If a decision is reversed, don't delete it: add a new entry and mark the old one **Superseded** with a link.

---

## 2026-12 · Contributions

### Unclaimed pages change right away, claimed pages take suggestions
**Decision:** anyone with an account can add to or change a page no business has claimed, and it shows right away. On a claimed page, everything from anyone but the business is a suggestion. When a contribution touches two pages, one claim is enough to make it a suggestion. Reviews, ratings, visits, sightings and confirmations aren't affected. Cove still checks claims and a business's trust signals, claimed or not. This is the rule for now, to be looked at again before a public launch. Planned, not built.
**Why:** a page nobody runs gets better only if people can fix it, and holding each change back would slow that down. A business that claimed its page is looking after it, so others shouldn't change it without a check. One rule, set by the claim, is easy to explain and applies to every kind of contribution.
**Detail:** [Data Model: How listings change hands](DATA_MODEL.md#how-listings-change-hands)

### "Add a location" is only on business pages
**Decision:** a business's page asks for its missing locations; its places' pages don't. The person first picks from places Cove already has with no known operator, and adds a new one only if it isn't there. It follows the rule above and isn't part of epic [#614](https://github.com/danicajiao/cove/issues/614). Drafted in Figma, not built.
**Why:** a list of locations belongs to the business. Once Foursquare's places are in Cove, a missing location is often already there without its operator, so adding it again would make a duplicate.
**Detail:** [Data Model: How listings change hands](DATA_MODEL.md#how-listings-change-hands)

## 2026-12 · Reviews

### Items and places are rated separately
**Decision:** people review an item or a place, and each has its own score. Neither changes the other: a great café can have a coffee that isn't for you. The form starts with whatever the person came from, which is the only rating it requires; the other is optional. A business isn't reviewed itself. Its score combines its places' ratings, or its items' ratings when it has no place of its own. Each person has one review per item and one per place, and can edit or delete it. Editing can add a new visit without losing the earlier ones. Planned for v3.
**Why:** people often come to talk about the thing they found, not where they bought it, and one shared score would hide which of the two was good. One editable review per person stops anyone counting twice and keeps opinions current.
**Detail:** [Data Model: Reviews](DATA_MODEL.md#reviews)

### Reviews tell Cove what's available where
**Decision:** a review of a place asks when the person went and what they got, and a review of an item asks when and where they got it. Either way, each item counts as a sighting of it at that place, dated by the visit. Two or more people with recent visits make it "Recently seen here"; one makes it "Seen here". Ratings don't affect availability, and neither reviews nor sightings affect which places surface. Deleting a review keeps its sightings. Planned for v3.
**Why:** a new place needs items and proof that they're there, and people already talk about what they got. Asking once, in the review, covers both without a separate "I saw this" step. Using the visit date keeps a late review from making an old sighting look new. Someone who deletes a review has usually changed their mind about the opinion, not about having seen the item, so the history stays.
**Detail:** [Item Availability: Who confirms availability](ITEM_AVAILABILITY.md#who-confirms-availability)

### New items show right away, like new places
**Decision:** an item someone adds is listed at once, unless its maker or the place is claimed, when it's a suggestion ([Contributions](#unclaimed-pages-change-right-away-claimed-pages-take-suggestions)). During TestFlight, Cove reviews added items and places by hand afterwards; a review queue comes before any public launch. Item grids and place lists end with a card asking people to add what's missing. Planned, not built.
**Why:** holding items back while places show at once would leave a new place looking empty after someone filled it in. With a small group of testers, reviewing afterwards is enough.
**Detail:** [Item Availability: Who confirms availability](ITEM_AVAILABILITY.md#who-confirms-availability), [Data Model: How listings change hands](DATA_MODEL.md#how-listings-change-hands)

## 2026-12 · Accounts

### Contributing needs an account, and owners use a normal one
**Decision:** adding a place or an item, suggesting an edit, confirming details and claiming a page all need an account, as favorites, follows and visit lists do. Reviews and photos will too. Searching, browsing, sharing, getting directions and picking interests stay open to guests. There is no separate business account: an owner claims a page with a normal Cove account, and Cove then verifies that they run it.
**Why:** Cove needs to know who sent each change, to review it and stop spam. Shop owners are often regular Cove users too, and a second account would mean two logins.
**Detail:** [Data Model: How listings change hands](DATA_MODEL.md#how-listings-change-hands)

## 2026-12 · Categories

### Made for you is Eat & Drink, packaged is Food
**Decision:** a meal or drink made for you goes in Eat & Drink under its cuisine, and a packaged one goes in Food. A business that sells both lists two items: Bonfire's Chupacabra Burrito, and the wrapped "Chupacabra Burrito (Grab & Go)" that shops like Mango Tree carry. Packaged meals get a new category, Prepared Foods. Baked goods and sweets stay in Food, apart from a restaurant's plated desserts.
**Why:** the wrapped burrito is a different product, with its own price, shelf life and rating. Filing it as Food also keeps a coffee shop with burritos in its fridge out of the cuisine listings. One item with a "made fresh" or "grab and go" label at each place was considered, but it would mix fresh and reheated in one rating and need a new field.
**Detail:** [Category Taxonomy](CATEGORY_TAXONOMY.md#why-eat--drink-is-separate-from-food) · [#645](https://github.com/danicajiao/cove/issues/645)

### Cuisines get a third level, shared by items and places
**Decision:** American, Latin, European, Asian and African split into level 3 cuisines, such as American > Southwest. Latin and Asian split by country (Colombian, not South American). Dishes and places use the same list; there are no separate item and place categories.
**Why:** "American" says too little about a dish or a restaurant. A burrito and the restaurant that makes it share a cuisine, so one list lets one interest find both, while the place's type already says what kind of place it is.
**Detail:** [Category Taxonomy](CATEGORY_TAXONOMY.md#cuisines-have-a-third-level) · [#645](https://github.com/danicajiao/cove/issues/645)

## 2026-12 · Places

### A place needs a map point, not an address
**Decision:** someone adding a place by hand sets a pin in the Denver area; the address is optional. Typing one moves the map there, through the US Census Bureau's geocoder, and the person adjusts the pin.
**Why:** pop-ups and market stalls may not have a street address, and distance and search only use the point. The pin becomes Cove's own record, so the lookup has to be data Cove may store, which rules out Apple's and Google's.
**Detail:** [Data Model: Place sourcing](DATA_MODEL.md#place-sourcing) · [#620](https://github.com/danicajiao/cove/issues/620) · [#623](https://github.com/danicajiao/cove/issues/623)

### A chain needs a verified trust signal to be listed
**Decision:** independent places are listed by default. Chains are left out of the Foursquare import unless Cove has verified a trust signal for them, with evidence: Patagonia is in as a B Corp, Walmart and Target are out. The import finds chains by counting how many US places share a name or website, with reviewed lists for exceptions.
**Why:** Cove is for local businesses with good practices, and thousands of chain stores would dilute that even at the bottom of the ranking. One rule for every chain avoids exceptions based on reputation. This replaces the earlier view that ranking alone would bury a chain without signals.
**Detail:** [Data Model: Chains](DATA_MODEL.md#chains)

### Foursquare places are normal Cove places from the start
**Decision:** a Foursquare place shows and works like any other place. There is no "Not on Cove yet" state and no "Add to Cove" step for it; adding is only for places the catalog doesn't have. Cove creates its own record only when someone acts on the place: follows it, saves it, adds an item, confirms its details, claims its page, reviews it, or adds its hours, who runs it or a trust signal. The list can change as features ship. The person never sees the record being created. Its starting level is **From Foursquare**, with no badge, beside **Community added** for places people add.
**Why:** adding a place Cove already had the details for gave Cove nothing new and put a step in front of what the person came to do. Creating records only then avoids a placeholder business for every place, and lets the import clean up the ones nobody has acted on. The level still says plainly that nobody has vouched for the place.
**Detail:** [Data Model: Place sourcing](DATA_MODEL.md#place-sourcing) · [Verification levels](DATA_MODEL.md#verification-levels)

### Maps providers only draw the map
**Decision:** Cove no longer searches Apple Maps (or, later, Google Places) when it has no match for a place. People find places in Cove and the Foursquare catalog, and add anything missing by hand. MapKit draws the maps, with pins placed from Cove's own coordinates.
**Why:** the catalog already has a place's name, type, address, coordinates, phone and website, all of which Cove may keep. Apple's results could only be shown live, and because their details can't be saved, adding one meant typing it in anyway. The cost is that a place that opened since the last monthly release may be missing until someone adds it. If that happens often, a live search can be added back without changing the model.
**Detail:** [Data Model: Place sourcing](DATA_MODEL.md#place-sourcing)

### Places come from an open catalog, provider IDs and Cove's own facts
**Decision:** Cove's places are its own records. The Foursquare OS Places open dataset (Apache 2.0) is imported for the Denver area as a catalog people can find before anyone adds to it. When Cove has no match, each platform searches its own maps provider live (Apple Maps on iOS, Google Places on Android later), and Cove keeps only that provider's place ID, one per provider. Name, location and type always come from a person, the business or the catalog, never from a live provider.
**Why:** every live provider's terms allow storing its place IDs and forbid storing names, addresses and, beyond short caching, coordinates. Open data is the only catalog Cove may keep, and it updates monthly, so a live search covers new places. Hanging reviews, photos and follows off Cove's own ID keeps testers' contributions through a provider switch and an Android launch.
**Detail:** [Data Model: Place sourcing](DATA_MODEL.md#place-sourcing)
**Superseded** in part by [Maps providers only draw the map](#maps-providers-only-draw-the-map), which drops the live search, and by [Foursquare places are normal Cove places from the start](#foursquare-places-are-normal-cove-places-from-the-start). The catalog and Cove's own facts still stand.

### Place hours are weekly openings plus a season
**Decision:** a place's hours are rows in `directory.place_hours`, one per opening on an ISO day (a day can have two, for a lunch break), plus an optional season on the place (`season_from_month`, `season_to_month`) for a market that runs May to November. The API returns them as data (`PlaceHours`), and the app writes the line ("Mon–Sat · 6 AM – 6 PM", "Sun · 9 AM – 1 PM · May to November"). A place with no rows shows "Not added yet".
**Why:** every place view in Figma has an Hours row. Structured hours can later say "open now" and be suggested and confirmed like any fact. Dated schedules (pop-ups, closures) wait for events.
**Detail:** [Data Model](DATA_MODEL.md#directory-schema) · [#492](https://github.com/danicajiao/cove/issues/492)

### A business and each of its places are followed, and counted, on their own
**Decision:** business and place headers show a follower count and a Follow button, as in Figma, since both a business and each of its places can be followed (their updates and events differ). The count is `follower_count` from the page's detail: the accounts that follow that page alone, so a business's count leaves out its places' followers. It says how many, never who. The app moves it by one when someone follows or unfollows in the app, so it agrees with the button.
**Why:** a place's followers chose that location; adding them to the business would count one person twice and blur what the number means. cove-directory serves the pages, so it counts `profile.follows` with a read grant from cove-user, like the one it already has on `profile.users`, instead of a second call per page.
**Detail:** [Data Model](DATA_MODEL.md) · [#491](https://github.com/danicajiao/cove/issues/491) · [#492](https://github.com/danicajiao/cove/issues/492) · [#607](https://github.com/danicajiao/cove/issues/607)

### Online stores aren't places, for now
**Decision:** every place is a physical place with an address and a map point (since then, [the address became optional](#a-place-needs-a-map-point-not-an-address)). The temporary `online` place type and the last placeholder online store (Onyx Coffee Lab's) are gone, and `directory.places.location` is `NOT NULL`. A business that sells online reaches Cove through the local places that carry its items. How an online store could be listed on Cove is a design question for later, answered on its own rather than by bringing the type back.
**Why:** a place without a location showed up in "Also available at" with no distance, and contradicted the rule that every place has a verifiable local address.
**Detail:** [Data Model](DATA_MODEL.md#geospatial-the-local-availability-gate) · [#595](https://github.com/danicajiao/cove/issues/595)

---

## 2026-12 · Verification levels (epic [#470](https://github.com/danicajiao/cove/issues/470))

### Levels are computed on read, from one shared rule
**Decision:** no level is stored. Each read of a business, place or item page works it out from the page's claim, confirmations and upheld reports. A page is Business verified when it's claimed; a place also when its operator is, and an item when its maker is. The rule and the query live in `packages/entity/verification.go`, which cove-directory (business and place pages, every confirm route) and cove-catalog (item detail) both use.
**Why:** a level changes as confirmations age out of the 6-month window, with no write to trigger a recompute. One shared rule means the item page and the item's confirm response always report the same level.
**Detail:** [Data Model: Verification levels](DATA_MODEL.md#verification-levels) · [#473](https://github.com/danicajiao/cove/issues/473)

### Claimed pages ask only for "Suggest an edit"
**Decision:** an unclaimed page asks for "Confirm details", then "Claim this page" on businesses and places. A claimed page shows only "Suggest an edit", never "Confirm details". Every confirm prompt ends the same way: "Know about {business}?", "Been to {place}?" and "Bought or seen this lately?", each followed by "Help others by confirming the details."
**Why:** confirmations don't set a claimed page's level, and the business manages the page, so the useful thing to ask for is a correction. The shared ending doesn't need rewording if more things become confirmable.
**Detail:** [Data Model: Verification levels](DATA_MODEL.md#verification-levels) · [#475](https://github.com/danicajiao/cove/issues/475)

### Every page counts only its own confirmations
**Decision:** a business, place or item is Community verified at 3 independent confirmations of its own page, from the last 6 months and after its own latest upheld report. A business's places' confirmations don't count toward it, and its confirmations don't count toward its places; a business with places and one without follow the same rule. A claim still makes a page Business verified. A business's `confirmation_count` is its own page's count, so the level still matches the count shown. The link between a business and the places it runs is checked from both sides: confirming a business confirms its list of locations, confirming a place confirms who runs it, and each counts toward its own page.
**Why:** what you confirm is what gets verified. A business page vouches for the business's own facts (its description, website, Based in and locations) and a place for its own (that it exists and is open, its address and hours), so confirming a place's hours shouldn't verify a business's website or description. The level still matches the count shown, so "Confirmed by 3 people" always means verified.
**Detail:** [Data Model: Verification levels](DATA_MODEL.md#verification-levels) · [#472](https://github.com/danicajiao/cove/issues/472)

### Account age is settled when a confirmation is made
**Decision:** each row in `directory.confirmations` keeps a copy of the account's `profile.users.created_at`, and a confirmation counts only if the account was at least 7 days old when it confirmed. Confirming again later, once the account is old enough, makes it count. The rule lives in the `directory.independent_confirmations` view, which cove-catalog reads for items.
**Why:** `directory` can't join `profile.users` in a view, because cove-directory migrates before cove-user and the table doesn't exist yet on an empty database. Judging age at the time of confirming also stops a new account from confirming at once and counting a week later.
**Detail:** [Data Model: Verification levels](DATA_MODEL.md#verification-levels) · [#472](https://github.com/danicajiao/cove/issues/472)

### Upheld reports are rows, and only later confirmations count
**Decision:** `directory.upheld_reports` holds one row per upheld report against a business, place or item. Only confirmations made after a page's latest upheld report count, so the page stays Community added until 3 people confirm it again. A report resets only the page it was upheld against: one against a business leaves its places alone, and one against a place leaves its business alone.
**Why:** confirmations from before a report vouched for facts that turned out wrong, so they can't vouch for the corrected page. A table keeps the history and covers items without touching `catalog`.
**Detail:** [Data Model: Verification levels](DATA_MODEL.md#verification-levels) · [#472](https://github.com/danicajiao/cove/issues/472)

### cove-directory stores item confirmations and checks the item when writing
**Decision:** `POST /items/{id}/confirmations` lives in cove-directory with the other confirm routes. `confirmations.item_id` is a plain uuid, and the insert selects the item from `catalog.items`, so an unknown or unlisted item stores nothing and returns 404.
**Why:** `directory` has no foreign keys into other schemas, and cove-directory already reads `catalog.items`. One service owns every confirmation.
**Detail:** [#472](https://github.com/danicajiao/cove/issues/472)

### Planned: "Suggest an edit" is the one flow for a page's facts being wrong
**Status:** planned, not built.
**Decision:** "Suggest an edit" is the one flow for saying a page is wrong: a "no" on Confirm details, wrong facts, "It's closed" and "Something else". On a claimed page it's the only prompt, with no Confirm details; unclaimed pages show Confirm details. On an unclaimed page the edit shows right away; on a claimed page Cove checks it first. An edit resets the page's confirmations when it takes effect, the same as an upheld report. Until it's built, the app's "Suggest an edit" link shows a "Coming soon" alert.
**Why:** every way a page can be wrong ends in the same thing, a change to its facts, so one flow covers them all, claimed or not. An edit means the confirmed facts changed, so earlier confirmations no longer vouch for the page, as with an upheld report.
**Detail:** [Data Model: Verification levels](DATA_MODEL.md#verification-levels) · epic [#470](https://github.com/danicajiao/cove/issues/470)

### Planned: Cove reviews suggested edits and reports
**Status:** planned, not built.
**Decision:** suggestions, which only claimed pages get ([Contributions](#unclaimed-pages-change-right-away-claimed-pages-take-suggestions)), and reports on any page go to Cove's review queue, and Cove decides. When the page is claimed, the business is notified of the outcome.
**Why:** a page's level depends on the outcome, so the decision stays with Cove rather than with whoever suggested it or the business. A claimed business still hears about changes to its page.
**Detail:** [Data Model: Rollout](DATA_MODEL.md#rollout) · epic [#470](https://github.com/danicajiao/cove/issues/470)

### Planned: a claim lapses to the community level without owner activity
**Status:** planned, not built.
**Decision:** a claimed page shows "Updated by owner · <time>" in its detail line. After 12 months with no owner activity (an edit in the owner portal, or a one-tap "Still accurate"), it falls back to its community level, with reminders to the owner at 10 and 11 months. Claiming is free; paid tiers, if any, add tools, never the badge.
**Why:** Business verified should mean someone is looking after the page now, the same as Community verified means true now. "Visibility is never for sale", so the badge can't be part of a paid plan.
**Detail:** [Data Model: Verification levels](DATA_MODEL.md#verification-levels) · epic [#470](https://github.com/danicajiao/cove/issues/470)

---

## 2026-12 · Item view matches Figma (epic [#569](https://github.com/danicajiao/cove/issues/569))

### The item view's sections follow where it was opened
**Decision:** opened from a place, the item view shows Viewing from (that place only), More at this location and Also available at (every other place). Opened from anywhere else, business views included, it shows {Maker} locations (the maker's places with the item), More from {maker} and Also available at (the rest), using the item's maker. An unknown maker, or one that runs no places, shows only Also available at. Each row shows up to 4, nearest first, and is hidden when empty. The app passes only a place as the origin (`Path.item(id:fromPlaceId:)`).
**Why:** it follows the Figma item views. From a place, people want that place first; everywhere else, the maker's own places and other things are the best next step. A business origin would give the same rows as the item's maker, so it isn't passed. Replaces "Available here", "Also nearby", "Find it nearby", "Where to find it" and "Similar to this".
**Detail:** [Item Availability: The place list on Item Details](ITEM_AVAILABILITY.md#the-place-list-on-item-details) · [#572](https://github.com/danicajiao/cove/issues/572)

### A business's items come from `GET /items?business_id=`
**Decision:** "More from {business}" reads `GET /items?business_id={id}&limit=N`, a list route on cove-catalog that returns `ItemSummary`s newest first. `GET /businesses/{id}` doesn't embed the business's items.
**Why:** items belong to cove-catalog. The item view needs only the items, not the business page's places and vendors, which `GET /businesses/{id}` loads in four more queries. A list route can take more filters and paging later without changing a page-shaped response.
**Detail:** [Data Model: Entity shapes](DATA_MODEL.md#entity-shapes) · [#570](https://github.com/danicajiao/cove/issues/570)

### An item's places are Summaries; discovery keeps Refs
**Decision:** `GET /items/{id}` returns each place as `ItemPlace`, a `PlaceSummary` with `listing_url` and, when the request has `lat`/`lon`, `distance_m`, nearest first. Discovery's places stay `PlaceRef`s, now named `DiscoveryPlace`. `GET /places/{id}` adds `other_locations`, the operator's other places.
**Why:** the item view shows its places as compact place cards, which need the Summary. Keeping the name `ItemPlace` for the item's places keeps the app's Swift compiling; no screen shows discovery's places as cards, so they stay small.
**Detail:** [Data Model: Entity shapes](DATA_MODEL.md#entity-shapes) · [#570](https://github.com/danicajiao/cove/issues/570)

---

## 2026-12 · Figma handoff uses Dev Mode statuses

### Build only what's marked Ready for dev
**Decision:** a view or component is built only from a Figma node marked **Ready for dev**, and the node is marked **Completed** when its PR merges. Views are marked per screen frame, components per component set. Agents read the status but can't set it, so the designer sets both.
**Why:** a status on the node says which designs are final without a separate tracker, and Figma flags **Changed** when a finished design is edited, so drift from the code shows up in the file.
**Detail:** [Design System: Design Handoff](DESIGN_SYSTEM.md#design-handoff)

---

## 2026-12 · Automated deploys and migrations (epic [#540](https://github.com/danicajiao/cove/issues/540))

### Deploys run migrations, and drops ship a release later
**Decision:** every Argo CD sync runs the `cove-migrate` PreSync Job, which migrates every service up before the rollout. A migration that drops or renames something ships one release after the code stops using it (expand/contract). Supersedes [Schema renames deploy with their images](#schema-renames-deploy-with-their-images).
**Why:** nobody runs migrations by hand any more, and the Job runs while the old pods still serve, so every migration has to work with the images already running.
**Detail:** [Database Migrations: How migrations deploy](DATABASE_MIGRATIONS.md#how-migrations-deploy) · [#549](https://github.com/danicajiao/cove/issues/549)

### Demo data lives in `seeds/`, not migrations
**Decision:** new demo data is an idempotent file in `seeds/`, applied after every staging sync by a PostSync Job and never on prod. Reference data the app needs (categories, signals) stays in migrations, and existing seed migrations stay as they are.
**Why:** migrations run everywhere, prod included, and can't be fixed once applied. Seeds re-apply on every run, so fixing a file fixes staging.
**Detail:** [Database Migrations: Seed data](DATABASE_MIGRATIONS.md#seed-data) · [#550](https://github.com/danicajiao/cove/issues/550), [#551](https://github.com/danicajiao/cove/issues/551)

### Staging deploys push to homelab `main`; prod goes through a PR
**Decision:** every successful push build (`main` or `integration/**`) deploys to staging with a direct commit to homelab `main` from the `cove-cd` GitHub App. Prod is promoted by hand: the `promote` action opens a homelab PR with a checklist.
**Why:** staging should always run the latest build without a PR to merge each time; prod keeps a human check, a backup and a planned iOS release.
**Detail:** [CI/CD Workflows: CD - Services](CI_CD_WORKFLOWS.md#5-cd---services-cd-servicesyml) · [#543](https://github.com/danicajiao/cove/issues/543), [#544](https://github.com/danicajiao/cove/issues/544)

### TestFlight builds call the prod API
**Decision:** TestFlight and App Store builds are Release builds and call `api.coveapp.dev`. An iOS release that needs new endpoints waits for the prod promotion that adds them; a promotion that removes endpoints waits for the iOS release that stops using them. A TestFlight build on staging is parked for later.
**Why:** pointing TestFlight at staging needs its own build configuration; that's left for later, so the existing Release setup stays.
**Detail:** [CI/CD Workflows: iOS releases and the prod API](CI_CD_WORKFLOWS.md#ios-releases-and-the-prod-api) · [#546](https://github.com/danicajiao/cove/issues/546)

## 2026-12 · Businesses operate places (epic [#459](https://github.com/danicajiao/cove/issues/459))

### Every place is run by a business
**Decision:** a place always has an operator (`directory.places.operated_by`, `NOT NULL`). The migration created a business for each place that had none. Places have no trust score of their own; `places.trust_score` was dropped.
**Why:** trust and verification belong to who runs a place, not to the storefront. One model for cafés, shops, chains and markets.
**Detail:** [Data Model](DATA_MODEL.md) · [#460](https://github.com/danicajiao/cove/issues/460)

### Unknown makers share one fallback business, "Other"
**Decision:** items whose maker is unknown point at the fallback business Other (slug `other`). Other has no page, never appears in listings, adds nothing to trust or signals, can't be a vendor or followed, and items made by Other return no `business` in the API.
**Why:** keeps `items.business_id` meaningful without inventing businesses, and keeps a placeholder out of everything people see.
**Detail:** [Data Model](DATA_MODEL.md) · [#460](https://github.com/danicajiao/cove/issues/460), [#484](https://github.com/danicajiao/cove/pull/484)

### Signals attach to businesses or items, never places
**Decision:** `catalog.entity_signals` targets a business or an item. A place shows its operator's signals. When place signals were moved onto operators, the stronger status won (verified, then community vouched, then pending); on a tie the operator's row stayed.
**Why:** a place's claims are its operator's claims. Keeping the stronger status means no business ends up weaker than one of its places was.
**Detail:** [Data Model](DATA_MODEL.md) · [#462](https://github.com/danicajiao/cove/issues/462), [#484](https://github.com/danicajiao/cove/pull/484)

### Trust and signals count each business once
**Decision:** an item shows its own signals plus those of its maker and of the operators of active places that carry it, each business once. Discovery trust is the maker's score plus the nearest operator's, counting a shared business once; Other counts 0. Item signals aren't part of `base_trust`.
**Why:** a business that makes an item and runs the place selling it shouldn't be counted twice.
**Detail:** [Data Model](DATA_MODEL.md) · [#462](https://github.com/danicajiao/cove/issues/462)

### Market vendors are their own link
**Decision:** `directory.place_vendors` links a business that sells at a place without running it, with an optional schedule and note. A place's vendors are the businesses with a vendor row first, then makers of items available there, each group by name; the operator, Other and inactive businesses are left out. A database trigger stops a place's operator from also being its vendor.
**Why:** a market lists its vendors before any of their items are on Cove. The rule lives in the database because vendor rows will come from several writers (seeds, claims, community edits).
**Detail:** [Data Model](DATA_MODEL.md) · [Item Availability](ITEM_AVAILABILITY.md) · [#461](https://github.com/danicajiao/cove/issues/461)

### Vendor "type" is the business tier, for now
**Superseded** by [Place hours are weekly openings plus a season](#place-hours-are-weekly-openings-plus-a-season): businesses have a `kind` ("Events", "Roaster") and places have hours.
**Decision:** businesses have no type ("Events", "Coffee roaster"), so the API's vendor type is `tier`. Place hours live in the place description until places have an hours field.
**Why:** not worth a column before the product decides what a business type is.
**Detail:** [#492](https://github.com/danicajiao/cove/issues/492) tracks the missing fields.

### `/producers/{id}` stays as an alias
**Decision:** the gateway and cove-directory keep `/producers/{id}` as a deprecated alias of `/businesses/{id}`.
**Why:** shipped iOS builds call it. Remove it once an iOS build that calls `/businesses/{id}` has shipped.
**Detail:** [Backend Infrastructure](BACKEND_INFRASTRUCTURE.md) · [#464](https://github.com/danicajiao/cove/issues/464)

### `operated_by` is an optional field in the specs
**Decision:** in the gateway and cove-directory specs, `operated_by` is a plain optional `$ref`, not `oneOf` with `null`. The server always sends it; `null` means the operator has no page.
**Why:** swift-openapi-generator silently drops a `oneOf` with a `null` branch, so the iOS client had no `operated_by` at all.
**Detail:** [#490](https://github.com/danicajiao/cove/pull/490)

### The iOS spec copy ships with the iOS rename
**Decision:** a gateway spec change that renames generated types is copied into iOS in the PR that updates the app code, not in the gateway PR.
**Why:** regenerating the client breaks the iOS build until the app code is renamed.
**Detail:** [#464](https://github.com/danicajiao/cove/issues/464), [#466](https://github.com/danicajiao/cove/issues/466)

### Schema renames deploy with their images
**Superseded** by [Deploys run migrations, and drops ship a release later](#deploys-run-migrations-and-drops-ship-a-release-later).
**Decision:** migrations that rename tables or columns run in the same deploy as the new service images, in the order directory, catalog, user. Merging to an integration branch deploys nothing; staging only runs `main`.
**Why:** old images query the old names and fail against the new schema. An empty database runs the cross-service steps in `scripts/migration-order` with `scripts/migrate-fresh.sh` ([#494](https://github.com/danicajiao/cove/issues/494)).
**Detail:** [Database Migrations](DATABASE_MIGRATIONS.md)

### Guests sign in to save places and confirm details
**Decision:** saving a place to a visit list and confirming a page's details both need an account. Guests are asked to sign in.
**Why:** visit lists are personal, and confirmations only count from accounts the verification rules can check.
**Detail:** [Item Availability: Visit lists](ITEM_AVAILABILITY.md#visit-lists) · [Data Model: Verification levels](DATA_MODEL.md#verification-levels)

### Item views: generic everywhere except from a place
**Superseded** by [The item view's sections follow where it was opened](#the-item-views-sections-follow-where-it-was-opened), which keeps the split and renames the sections.
**Decision:** an item opened from a place's view is tied to that place ("Available here" first, then "More at this location"). Opened from anywhere else, it's the generic view with the nearby place list. "Add to visit list" on an item with several places first asks "Which location?", nearest first.
**Why:** people coming from a place want that place's details; everyone else wants to find where to get it.
**Detail:** [Item Availability](ITEM_AVAILABILITY.md) · [#469](https://github.com/danicajiao/cove/pull/469)
