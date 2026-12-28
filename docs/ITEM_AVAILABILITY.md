# Item Availability

> **Status:** Planned, not built (November 2026; updated December 2026). Item kinds, per-place availability fields and visit lists are not built yet. The item view's place and item rows shipped in epic #569 without them: [The place list on Item Details](#the-place-list-on-item-details) says what's built and what's still planned. The business model they build on is: every place has one operating business, makers are businesses, and the fallback business Other exists (epic #459, [Businesses, places and vendors](DATA_MODEL.md#businesses-places-and-vendors)). [Data Model](DATA_MODEL.md) summarizes the item kinds, brands and visit lists described here. This document has the detail: how an item is sold, which places have it, and what Item Details shows as a result. [ITEM_AVAILABILITY.html](ITEM_AVAILABILITY.html) is an interactive version with example data: an explorer for Item Details as planned, with item kinds, and a chain menu grid. Open it in a browser, since GitHub shows HTML files as source.

## Contents

- [Summary](#summary)
- [The model](#the-model)
- [Item kinds](#item-kinds)
- [Worked examples](#worked-examples)
- [House-made items and locations](#house-made-items-and-locations)
- [Secondhand items and makers](#secondhand-items-and-makers)
- [The place list on Item Details](#the-place-list-on-item-details)
- [Visit lists](#visit-lists)
- [Schema changes](#schema-changes)
- [Decisions and open questions](#decisions-and-open-questions)

---

## Summary

Every item has a maker (a business) and a set of places that have it, through `catalog.availability`. The missing piece is **how the item is sold**, which this document calls its **kind**:

| Kind | Meaning | Example |
|---|---|---|
| **Goods** (default) | Any place can carry it | Onyx beans, a hemp soda, an art print, a vintage lamp |
| **House-made** | Only places its maker runs, and its own market stalls, have it | Thump's cold brew, a Call Your Mother bagel |
| **One of a kind** | Only one was ever made, so it's at one place until it sells | An original painting |

The kind decides what Item Details shows: the list of places, the price line, the main button and the community prompt.

Most of the schema already exists. The plan adds:
- `items.kind`, `items.at_every_location` and `items.sold_at`;
- a required `items.business_id`, with community-started pages for brands and the shared Other business for unknown makers;
- per-place price, sightings and condition on `availability`;
- visit lists in `profile`.

See [Schema changes](#schema-changes).

---

## The model

| Record | Table | Role |
|---|---|---|
| **Business** | `directory.businesses` | Makes things, runs places, or both: Thump, Onyx, a soda maker, an artist, a brand like DWR, a gallery's owner, a market organizer. Trust signals like B Corp attach here and show on everything it makes and every place it runs. The community can start a business's page, and the business claims it later. |
| **Place** | `directory.places` | Somewhere you can go, run by exactly one business (`operated_by`). A gallery or a consignment shop is run by its own business even if that business makes nothing. Other businesses can sell there as vendors (`directory.place_vendors`). |
| **Item** | `catalog.items` | One thing a business makes (`business_id`). Every item will have one, even if it's the shared Other business (see [Brands and unknown makers](#brands-and-unknown-makers)). It has one kind. |
| **Availability** | `catalog.availability` | Links an item to a place that has it, with that place's price, whether it's new or secondhand, and when locals last saw it there. |

A business that both makes and sells is two records: Thump the business and Thump the café it operates. That's what lets Thump open a second café, lets Onyx run eight, and fits places whose business makes nothing (a gallery) and businesses with no place (an artist). [Data Model](DATA_MODEL.md#businesses-places-and-vendors) explains the same split with New Belgium, and how every place has one operating business.

### Where an item is listed

An item is listed in one of two places, and that decides where it shows:

| Listing | Mapping | Example | Shows on |
|---|---|---|---|
| **Business-level** | One-to-many: listed once by the business, stocked at any of its locations | Mango Tree's Mafafas, Mexico beans, at Englewood and Littleton. Garage Sale's own stickers, if it made some, at every location. | The business view ("From Mango Tree Coffee"), and each stocking place's "Available here" |
| **Place-level** | One-to-one: exists only in one location's stock list | The Serena Lace Trim Cami, only at Garage Sale's Larimer Square store | Only that place's "Available here" |

- **A business-level item is one the business makes** (`items.business_id` is the business). Each location that stocks it gets an `availability` row, and a location can add any item its operator has listed. A house-made item is at every location by default ([House-made items and locations](#house-made-items-and-locations)).
- **A place-level item belongs to the place's stock list.** It's made by someone else, or by Other, and has a single `availability` row. Secondhand and one-of-a-kind items are always place-level: the copy is in one store.
- **Other businesses' items are place-level too.** Monarch is Onyx's business-level item, but Mango Tree carrying it is an entry in each Mango Tree location's stock list, not a listing on Mango Tree's business view.
- **The business view lists only business-level items.** A business with none, like Garage Sale today, shows no item section, and its stock appears on each location's "Available here".
- **A market vendor brings some of its business-level items.** Mango Tree sells at South Pearl Street Market through a "sells at" row (`directory.place_vendors`), which lists it among the market's vendors before any of its items are there. Each item it brings gets an `availability` row at the market, so the market's "Available here" shows only those. The market's operator, Jarman and Co, makes nothing, so the market has no "Made here" items.

---

## Item kinds

| | Goods | House-made | One of a kind |
|---|---|---|---|
| **Examples** | Onyx espresso blend, hemp soda, almond croissant, an art print, a vintage Toto lamp or 90s Levi's | Thump's cold brew, an Onyx latte, a Call Your Mother bagel | A painting, a one-off handmade chair |
| **Where it can be** | The maker's own places and any place that carries it, new or secondhand | Only places its maker runs: every location by default, or only some. Also a market where its maker has a stall. | One place at a time, until it sells |
| **Place list** | {Maker} locations for the maker's own places, then "Also available at" for the rest. Opened from a place: "Viewing from", then "Also available at". Empty state asks people to add a place. | {Maker} locations, nearest first, summed up as "All 5 Call Your Mother locations". Opened from a place: "Viewing from", then the other locations under "Also available at". No "add a place" prompt. | None. "Where it is" shows the one place and when it was last seen. |
| **Price line** | "List price", or "$24 at Thump · Denver, CO" when opened from a place or when only one place has it. With no list price and several places, "From $450". | "$5 at Thump · Denver, CO" | "$1,200 at Gallery 12 · Denver, CO", or "Sold" |
| **Main button** | Add to visit list | Add to visit list | Add to visit list. Once sold: follow the artist. |
| **Community prompt** | "Bought or seen this lately? Help others by confirming the details." (built: every item shows it today). For secondhand: "Seen one lately? Let others know where it is." | "Had this lately? Let others know it's still on the menu." | "Seen it lately? Let others know it's still there." |

Every kind shows the maker's other things in "More from {maker}", or the place's in "More at this location" when opened from a place, because they're the better next step. Today "More from {maker}" needs a maker that runs a place of its own; a maker with no places, like an artist or a brand, gets no "More from" row. Until kinds ship, every item uses the rows in [The place list on Item Details](#the-place-list-on-item-details), which are built.

### Choosing a kind

Whoever adds the item answers two questions. The kind defaults to Goods, and a maker who claims the listing can change it.

1. **Was only one ever made?** Yes → One of a kind. Ask about the design, not the copy: a shop might have the only vintage Toto lamp around, but the lamp was made many times.
2. **Can you buy it anywhere other than the maker's own places and market stalls?** Yes, or not sure → Goods. No → House-made, which then gets one setting: every location (the default) or only some.

Edge cases:

- A bakery that sells croissants in its own shop and to Onyx: **Goods**, since it travels.
- A meal made fresh at the maker's restaurants and also sold wrapped to other shops is two items: **House-made** and **Goods**. They're in different categories too ([Why Eat & Drink is separate from Food](CATEGORY_TAXONOMY.md#why-eat--drink-is-separate-from-food)).
- An original painting and prints of it are two items: **One of a kind** and **Goods**.
- A vintage lamp or 90s jeans: **Goods**. Being secondhand is about the copy, so it goes on each shop's availability row (see [Secondhand items and makers](#secondhand-items-and-makers)).

---

## Worked examples

| Example | Made by | Kind | Where it shows |
|---|---|---|---|
| Thump's cold brew | Thump | House-made, every location | Thump's café. A second café gets it automatically. |
| Beans Thump roasts and sells to other shops | Thump | Goods | Thump's cafés plus any shop that carries them |
| Onyx espresso blend sold at Thump | Onyx | Goods | Onyx's cafés and Thump, one row each, each with its own price |
| An Onyx latte | Onyx | House-made, every location | All 8 Onyx cafés |
| Bakery croissants sold at Onyx cafés | The bakery | Goods | The bakery's shop and each Onyx café that carries them |
| A local CBD soda at Thump | The soda maker | Goods | Thump and any other stockist |
| Bonfire's Chupacabra Burrito, made at the counter | Bonfire Burritos | House-made, every location | Both Bonfire restaurants |
| The same burrito wrapped, "Chupacabra Burrito (Grab & Go)" | Bonfire Burritos | Goods | Bonfire's own fridge, its stall at South Pearl Street Market, and any shop that carries it, like Mango Tree |
| Call Your Mother's everything bagel | Call Your Mother | House-made, every location | All 5 delis |
| A special only one deli makes | Call Your Mother | House-made, only some | That deli |
| An original painting at a gallery | The artist | One of a kind | The gallery, until it sells |
| Prints of that painting | The artist | Goods | The gallery and anywhere else that carries them |
| A 1996 Toto Cube Lamp | DWR, a community-started page | Goods | Each shop with copies, its row marked secondhand |
| A pair of 90s Levi's 501s | Levi's, a community-started page | Goods | Each shop with a pair, its row marked secondhand |
| A hand-carved chair, maker unknown | Other | One of a kind | The shop that has it, until it sells |

Onyx is in Arizona. Its places illustrate how this works once Cove covers more than one city. In v1, every place is in the Denver metro area ([Geospatial gate](DATA_MODEL.md#geospatial-the-local-availability-gate)).

---

## House-made items and locations

Call Your Mother runs 5 delis in Denver with one menu. Other restaurants change the menu by location. Both keep **one item per dish**, and a setting on each house-made item decides which locations have it:

- **Every location** (`at_every_location = true`, the default). The item counts as available at every place its maker runs. That list is worked out when it's read, not stored, so a sixth deli has the menu on the day it opens and nothing has to be copied.
- **Only some** (`at_every_location = false`). The item is only where an availability row lists it, the same as goods. A new location doesn't get it.

For every-location items, a stored availability row only records an exception:

| Case | Example | What's stored |
|---|---|---|
| Same menu everywhere | Call Your Mother's bagels | Nothing beyond the item |
| Missing at one location | The smallest deli drops the hot sandwich | One row at that deli with `is_active = false` |
| Price differs at one location | One deli charges more for lox | One row at that deli with its own `price_cents` |
| Only at some locations | A deli's own special | `at_every_location = false`, plus a row at each deli that has it |

Copying the menu into each deli instead would mean one row per item per deli (20 for Call Your Mother), plus a copy job whenever a deli opens. Every place `cove-directory` added would then need a matching write from `cove-catalog`. Working it out on read avoids both, since `cove_catalog` can already read `directory.places`.

Every query that asks "where is this item?" has to use the same rule, and that includes the discovery query and the item page's places (`GET /items/{id}`), which both join through `availability` today. A view keeps the rule in one place:

```sql
-- Places that have each item: stored rows, plus implied rows for every-location
-- house-made items at the places their maker runs. A stored row at one of
-- those places overrides the implied one (is_active = false turns it off there).
CREATE VIEW catalog.item_places AS
SELECT a.item_id, a.place_id, coalesce(a.price_cents, i.price_cents) AS price_cents
FROM catalog.availability a
JOIN catalog.items i ON i.id = a.item_id
WHERE a.is_active
UNION ALL
SELECT i.id, p.id, i.price_cents
FROM catalog.items i
JOIN directory.places p ON p.operated_by = i.business_id AND p.is_active
WHERE i.kind = 'house_made'
  AND i.at_every_location
  AND NOT EXISTS (
      SELECT 1 FROM catalog.availability a
      WHERE a.item_id = i.id AND a.place_id = p.id
  );
```

On Item Details, an every-location item with several places sums them up in its {Maker} locations row ("All 5 Call Your Mother locations"), nearest first, with the rest behind "See all". The row is built and lists up to 4 of the maker's places that have the item; the summary waits on item kinds. When some locations are turned off, it says "4 of 5 Call Your Mother locations" and "Not at RiNo". A location's own page lists the every-location items, minus any turned off there, plus its own specials marked "Only here".

**When locals add a chain's item:** someone adds the everything bagel after one visit. Because Call Your Mother runs more than one deli, the bagel starts as every location, since most chains keep one menu. A local who finds it missing taps "Not at this location", which turns it off at that deli. Once Call Your Mother claims its listing, it can set each item exactly.

---

## Secondhand items and makers

### Vintage isn't one of a kind

"One of a kind" means only one was ever made. Secondhand copies of a design made many times are **Goods**: one item for the design, and each shop's copies are an availability row marked secondhand. Discogs works the same way, with one page per record and many sellers' copies under it.

| | Item | Kind | What each shop has |
|---|---|---|---|
| 90s Levi's 501 | "Levi's 501, 1990s" (made by Levi's) | Goods | A row per shop: secondhand, its price, and a note like "W32, light wash" |
| 1996 Toto Cube Lamp | "Toto Cube Lamp, 1996" (made by DWR) | Goods | A local seller's row says 2 available at their price. A seller in another state has its own row. |
| An original painting, or a one-off handmade chair | One item | One of a kind | One place until it sells |

Availability gets three fields for this:
- **`condition`:** `new` or `secondhand`.
- **`quantity`:** optional.
- **`note`:** a short note for size or condition.

A shop with three pairs in different sizes is still one row ("W30–W34, from $68"), which keeps the one-row-per-item-per-place key. These fields record what a listing or a local reported, not live stock: Cove doesn't track inventory or model SKUs ([what's not modeled](DATA_MODEL.md#what-is-deliberately-not-modeled)).

**Secondhand sightings go stale faster.** Vintage stock turns over in days. A secondhand sighting older than about **2 weeks** shows "May have sold · last seen 3 weeks ago". A new-stock sighting waits about **4 weeks** before it shows as "Seen here".

**Matching:** when someone adds the lamp at a second shop, "Add a place" should find the existing item, so the shop is added as a new row instead of creating a duplicate item.

**When an era deserves its own item** is a judgment call. "Levi's 501, 1990s" is worth separating from today's 501s, because people search for the era and it's priced differently. When the design hasn't really changed, a new copy and a secondhand copy can sit on the same item as separate rows.

### Brands and unknown makers

Every item has a maker, and the maker is a business:

- **Brands are businesses.** DWR and Levi's get business pages like any other maker. The community can start a page, and the business claims it later, using the provenance and claim fields planned in [Listings and ownership](DATA_MODEL.md#listings-and-ownership). Until a claim, Cove verifies any trust signals on the page, as it does for every listing.
- **Unknown makers share one fallback business, Other.** It exists today (cove-directory `000005_businesses`). Whoever adds the item picks "Other" as the maker when the brand isn't known. It has no page and stays out of business listings, vendor lists and trust scoring, and discovery returns no maker for its items. Item cards and Item Details show "Other" as plain text, with no link.
- **With no maker page**, there's no "More from" row and no {Maker} locations row: from anywhere but a place, the item view lists every place under "Also available at". Opened from a place, "More at this location" lists that place's other items, as for any item. Trust signals come from the place's operator, and the top verification level is "Verified by" a place that has the item.

Whether community-started pages cover individual makers is still open. Today an individual appears only as a name attached to a place until they opt in, because a maker can be one person working from home.

---

## The place list on Item Details

The item view's rows shipped in epic [#569](https://github.com/danicajiao/cove/issues/569) (December 2026), matching the Figma item views for Mango Tree Coffee. Item kinds, sightings, per-place prices and visit lists aren't built, so every item is laid out the same way for now. [Built](#built) describes what the app does today; [Planned](#planned) lists what's designed but waits on those.

### Built

- **Which layout opens:** the item's origin decides (`Path.item(id:fromPlaceId:)`). An item card on a place view ("Available here") or in the item view's "More at this location" passes that place, and the item opens in the place layout. From anywhere else (Home, a category, Favorites, a business view, "More from {maker}") it opens in the maker layout. A business view doesn't pass its business: the maker layout always uses the item's maker.
- **Maker layout**, after Rating & Reviews:
  1. **{Maker} locations:** the places with the item that its maker runs.
  2. **More from {maker}:** the maker's other items, newest first (`GET /items?business_id=`).
  3. **Also available at:** the places with the item that the maker doesn't run, such as stockists and markets.

  With an unknown maker (Other), or a maker that runs no places, the first two rows are hidden and every place is under Also available at.
- **Place layout:** the screen keeps the place you came from in view.
  1. **Viewing from:** only that place's card, with no Map link.
  2. **More at this location:** the place's other items, from `GET /places/{id}`. They open in the place layout too.
  3. **Also available at:** every other place with the item, the maker's own and others', nearest first. It's hidden when that place is the only one, as for a secondhand item.
- **Rows:** each scrolls sideways and shows up to 4 (`ItemDetailViewModel.rowLimit`). A row with nothing in it is hidden with its header. Place rows have a "Map" link and item rows "See all"; neither opens anything yet.
- **Nearest first:** the app sends where the person is with `GET /items/{id}` (`lat`/`lon`), or Home's fallback point, Denver Union Station, without location permission. Each place comes back with `distance_m`, nearest first.
- **Place cards:** every place is a compact place card: a photo with the distance badge (the place-type symbol until places have photos, #492), "Type · City, ST", the name and a bookmark that does nothing until visit lists ship (#479). The card has an availability line, but real places don't show it, because there's no availability data in v1 (see [Who confirms availability](#who-confirms-availability)).
- **Price line:** the item's price, with a note that names a place the way its card does ("at Mango Tree Coffee · Englewood, CO"). Opened from a place, it names that place. Otherwise an item on sale says "On sale · was $20", and an item that only one place has names that place, never "From". Prices are the item's own: per-place prices aren't in the data yet.
- **Where the places come from:** `catalog.availability`, the stored rows. Every-location house-made items need the [`catalog.item_places` view](#house-made-items-and-locations), which waits on item kinds.

### Planned

- **Far places:** places within 25 mi come first. Places farther away still show as cards after them, with their distance chip in the accent colour. There's no divider: place rows scroll sideways, where a divider would only peek in at the edge. A row shows up to 2 far places and ends in "See all" when there are more. Today rows show the nearest 4 wherever they are, with the usual badge.
- **Item kinds:** each kind changes the rows (see [Item kinds](#item-kinds)). An every-location house-made item sums up its maker's places in {Maker} locations, a one-of-a-kind item shows its one place, and an empty place list for goods asks people to add a place.
- **No list price and several places:** the price line starts from the cheapest place, "From $450". This needs per-place prices.
- **Availability line:** each card says who confirmed the item is there and how long ago ("Recently seen here · 2d ago"). See [Who confirms availability](#who-confirms-availability).
- **"Add to visit list"** saves the place the item was opened from (see [Buttons on each view](#buttons-on-each-view)).
- **Distances come from the area being browsed.** Onboarding asks for location services, and by default distances and ranking use where the person is. Someone can browse another area instead, like New York while planning a trip, and distances follow that area. Items, places and businesses don't show a "Local" tag: being local is expressed through distance and ranking, not a badge.

In v1 all places are in the Denver metro area, so far places mostly matter for places at its edges, like Boulder or Castle Rock. It matters more once Cove covers several cities, which is also when browsing another city becomes useful.

### Who confirms availability

An item's verification and its availability are separate. When a maker claims its page and verifies an item, it vouches for the item's details: name, price, description and signals. It doesn't vouch for what's on a stockist's shelf today. That's the availability line's job, on each place card, so a verified item can still show "Recently seen here" at a stockist.

The line is fixed per status, and the time always follows:

| Status | Line | Who confirmed it |
|---|---|---|
| Business verified | "Verified by owner · 1d ago" | The place's operator. "Owner" always means the business that runs the place, not the item's maker. They're the same business only at the maker's own places. |
| Recent | "Recently seen here · 2d ago" | People who visited, within the stale window: about 4 weeks for new stock, 2 for secondhand |
| Stale | "Seen here · 5w ago" | People who visited, but outside the stale window, or only one person |

The place's operator outranks a sighting, because they know what they stock. A card shows the strongest current source, and the time of that source.

**Makers don't list their stockists.** Onyx can't add Mango Tree as a place that carries Monarch: only Mango Tree's operator or people who visited can say an item is at Mango Tree. A maker's wholesale list says who ordered, not what's on the shelf, and none of the three lines would describe it honestly. This can be revisited if makers ask for it.

**In v1 there are no sightings.** Community contributions are planned for v3 ([Out of scope for v1](DATA_MODEL.md#out-of-scope-for-v1)), so until then only "Verified by owner" can appear. A place Cove added that its operator hasn't claimed shows no availability line. "Recently seen here" and "Seen here" appear once sightings ship.

**Sightings will come from reviews.** Planned for v3, with reviews themselves; the draft is in Figma ("Leave a Review"). Someone reviewing a place says when they went and what they got. Someone reviewing an item says when and where they got it. Each item they name is a sighting of that item at that place:

- **The date is when they went,** not when they posted. The form offers "This week", "This month" and "Earlier". A visit marked "Earlier", or with no answer, never counts as recent.
- **People are counted, not reviews.** Two or more people inside the stale window make the line "Recently seen here"; one person makes it "Seen here", however often they post.
- **Only the items count.** A rating, for the place or for an item, says nothing about whether something is there today.
- **New items show right away.** An item someone adds, in a review or on its own, is listed at once, like a place they add. If its maker or the place is claimed, it's a suggestion instead. During TestFlight Cove reviews both by hand afterwards ([How listings change hands](DATA_MODEL.md#how-listings-change-hands)).
- **Editing a review can add a visit.** Each person has one review per item and one per place ([Reviews](DATA_MODEL.md#reviews)). When they go back, they add the new visit to it, and the earlier visits keep their dates.
- **Deleting a review keeps its sightings.** The rating and the words go; the record that the item was seen there on that date stays. It ages like any other sighting, and never shows who it came from.

**Adding something missing is a sighting too.** The last card in an item grid or a place list asks people to add what isn't there. It says **Add an item** on a place or business page, **Add a location** in the list of locations on a business's own page (never on a place page), and **Add a place** in an item's "Also available at". Adding an item from a place's page records it as seen there that day. Adding a place to an item asks when they saw it, with the same three choices as a review. One-of-a-kind items don't get the card, since they're only in one place. An empty list keeps its empty state, which has the same button. Drafted in Figma ("Add Card", "Add an Item", "Add a Place", "Add a Location to Business"), not built.

Reviews and sightings never decide which places surface ([Out of scope for v1](DATA_MODEL.md#out-of-scope-for-v1)).

The line is built (`AvailabilityLine` on the compact place card, all three statuses), but there's no availability data yet, so the item view shows no line on any place.

---

## Visit lists

Visit lists hold places people want to go. People can make as many lists as they want, like one for a trip to San Francisco.

- Everyone starts with one list, **Want to visit**.
- **The bookmark always saves to Want to visit.** It's on place views and place cards, and it never opens a picker, so saving a place is one tap. Tapping it again removes the place.
- **"Add to visit list" picks the list.** It opens a picker of the person's lists and "+ New list". A list can have a city, and the list for the place's city is suggested first, so a San Francisco bakery suggests the San Francisco trip. A place can be in several lists.
- **Saving from Item Details remembers the item.** In the list, the place's card shows each item saved with it as a row inside the card (photo, name, maker, price), so the list says why. Saving the same place from another item adds that item under it. Places saved with the bookmark or from the place view have no rows.
- Favorites (`profile.favorites`) stay for items, and following a business or place (`profile.follows`) keeps you up to date with it.

### Buttons on each view

| View | Top right | Bottom bar |
|---|---|---|
| Business | Share | None |
| Place | Share | Bookmark, then "Add to visit list" |
| Item | Share | Favorite, then "Add to visit list" |

- Both bottom buttons are 44 pt tall, and "Add to visit list" fills the rest of the bar.
- On Item Details, "Add to visit list" saves the place you opened the item from, or the item's only place. When several places have the item and you didn't open it from one, it first asks which place, then shows the lists.
- **The place picker** is a sheet titled "Which location?" listing every place that has the item, nearest first, as the same compact place cards as the item view's place rows. Its header has a "Map" link that switches the sheet to a map of those places; tapping a pin picks that place. Picking a place opens the list picker.
- Directions are on the place's address under "More details": tapping the address opens directions in Maps, so the bottom bar has no directions button.

Lists work for any city, not only where someone is: browsing New York to plan a trip shows distances from New York, and the places save to the New York list.

Visit lists are user data, so they live in `cove-user`'s `profile` schema (see [Schema changes](#schema-changes)).

---

## Schema changes

### Already in the database

| Column or table | Used for |
|---|---|
| `directory.places.operated_by` (`NOT NULL`) | Which business runs a place. Thump runs 1, Call Your Mother 5, Onyx 8, and a gallery is run by its own business. |
| `directory.place_vendors` | Businesses that sell at a place without running it, such as market vendors, with an optional schedule and note |
| `directory.businesses` row `Other` (`f1000001-c0ff-0000-0000-000000000000`) | The shared maker for items whose maker isn't known. No page, no vendor rows, no follows, no trust. |
| `catalog.items.business_id` (`NOT NULL`) | Who makes the item: a business, a brand, a band or an artist, or Other when unknown (#522) |
| `catalog.items.price_cents` | The list price |
| `catalog.availability` (`item_id`, `place_id`, `listing_source`, `is_active`) | Which places have an item. `listing_source` already tells the maker's own listing (`business_listed`) apart from a stockist's (`place_listed`). |
| `catalog.entity_signals` | Trust signals like B Corp, on a business or an item. A place shows its operator's. |

### To add

The names are a starting point, to be settled in the migrations.

```sql
ALTER TABLE catalog.items
    ADD COLUMN kind              text    NOT NULL DEFAULT 'goods'
        CHECK (kind IN ('goods', 'house_made', 'original')),
    ADD COLUMN at_every_location boolean NOT NULL DEFAULT true,  -- read only for house_made
    ADD COLUMN sold_at           timestamptz;                    -- original only; the item stays viewable

ALTER TABLE catalog.availability
    ADD COLUMN price_cents  integer,                             -- this place's price; null falls back to items.price_cents
    ADD COLUMN condition    text    NOT NULL DEFAULT 'new'
        CHECK (condition IN ('new', 'secondhand')),
    ADD COLUMN quantity     integer,                             -- as reported, not tracked stock
    ADD COLUMN note         text,                                -- "W30–W34", "sold as a pair"
    ADD COLUMN last_seen_at timestamptz,
    ADD COLUMN seen_count   integer NOT NULL DEFAULT 0;

-- cove-catalog, after brands are backfilled as businesses and items with an
-- unknown maker point at the fallback business Other:
ALTER TABLE catalog.items ALTER COLUMN business_id SET NOT NULL;
ALTER TABLE catalog.items DROP COLUMN brand;

CREATE TABLE profile.visit_lists (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL REFERENCES profile.users(id) ON DELETE CASCADE,
    name       text        NOT NULL,
    city       text,                                             -- optional; drives the suggested list
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX ON profile.visit_lists (user_id);

CREATE TABLE profile.visit_list_places (
    list_id  uuid        NOT NULL REFERENCES profile.visit_lists(id) ON DELETE CASCADE,
    place_id uuid        NOT NULL REFERENCES directory.places(id)    ON DELETE CASCADE,
    added_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (list_id, place_id)
);

-- The items a place was saved from, shown as rows inside its card in the list.
CREATE TABLE profile.visit_list_items (
    list_id  uuid        NOT NULL,
    place_id uuid        NOT NULL,
    item_id  uuid        NOT NULL REFERENCES catalog.items(id) ON DELETE CASCADE,
    added_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (list_id, place_id, item_id),
    FOREIGN KEY (list_id, place_id) REFERENCES profile.visit_list_places (list_id, place_id) ON DELETE CASCADE
);
```

Rules that a column can't express:

- **House-made follows the maker.** The [`catalog.item_places` view](#house-made-items-and-locations) applies it on read.
- **One place for one of a kind.** An original has at most one active availability row. A partial unique index on `availability` can't see `items.kind`, so a trigger enforces this.
- **Stale windows** (about 14 days secondhand, 28 days new) are applied when the list is built, from `last_seen_at`.
- **`last_seen_at` and `seen_count` are totals.** Counting different people, and only their recent visits, needs a row per sighting behind them (who, which item and place, when they went). That table is designed with reviews in v3.

---

## Decisions and open questions

| Status | Topic | Notes |
|---|---|---|
| **Decided** | Every location by default | Every house item is at every place its maker runs unless it's turned off at one. "Only some" covers a location's own specials. |
| **Decided** | Far places still show | Item Details lists every place that has it, nearest first (built); places more than 25 mi away come last, with their distance chip in the accent colour (planned). Still open: the exact cutoff, and whether people can set it themselves. |
| **Decided** | Visit lists live in `cove-user`, as many as you want | See [Visit lists](#visit-lists). |
| **Decided** | Vintage isn't one of a kind | Secondhand copies of a design are Goods, with the condition on each shop's row. Still open: the exact stale window, and when an era deserves its own item. |
| **Decided** | Location-based, with no Local tag | Onboarding asks for location services. Distances and ranking use the area being browsed, which is where the person is by default, so trip planning works. No Local tag on items, places or businesses. See [The place list on Item Details](#the-place-list-on-item-details). |
| **Decided** | Every item has a maker | Brands get community-started business pages that the business can claim; unknown makers share one Other business with no page, and the item view shows no "More from" row for them. See [Brands and unknown makers](#brands-and-unknown-makers). |
| **Open** | Community pages for individual makers | Today an individual appears only as a name until they opt in. Decide whether the community can start a page for one. |
| **Open** | Browsing another area | How someone picks the area they're browsing, and whether a visit list's city sets it automatically. |
| **Open** | Seasonal and limited-time items | A special that runs for a month could be "Only some" with an end date, or switched off when it ends. Not modeled yet. |
| **Open** | Sharing visit lists | Whether friends on the same trip can share a list. |
| **Decided** | Reviews are where sightings come from | Naming an item in a review of a place, or saying where you got an item you review, is a sighting there, dated by the visit. Planned for v3. See [Who confirms availability](#who-confirms-availability). |
| **Decided** | New items show right away | Like places people add, unless the maker or the place is claimed. During TestFlight Cove reviews them by hand afterwards. See [Who confirms availability](#who-confirms-availability). |
| **Decided** | Lists ask for what's missing | An "Add" card comes last in item grids and place lists. See [Who confirms availability](#who-confirms-availability). |
| **Open** | Which date "This week" and "This month" stand for | The line shows how long ago ("2d ago"), and "This month" can be older than the 2-week window for secondhand. |
| **Decided** | Deleted reviews keep their sightings | Deleting a review removes the rating and the words, not the history of where an item was seen. See [Who confirms availability](#who-confirms-availability). |
| **Open** | Removing an item from a review | Whether that takes back its sighting. It may be a correction ("I didn't get that") rather than a change of opinion. |
| **Decided** | Which place an item's "Add to visit list" saves | The place it was opened from, or the only place. With several, a place picker (nearest first, with a Map link) comes before the list picker. Items open the maker layout from everywhere except a place's view. See [Buttons on each view](#buttons-on-each-view). |
| **Decided** | Item view sections follow the origin | From a place: Viewing from, More at this location, Also available at. From anywhere else: {Maker} locations, More from {maker}, Also available at. Up to 4 per row, nearest first, empty rows hidden. Built in epic #569. See [The place list on Item Details](#the-place-list-on-item-details). |
| **Decided** | Who confirms availability | Only the place's operator ("Verified by owner") or people who visited ("Recently seen here", "Seen here"). The operator outranks a sighting. An item's verification covers its details, not where it is, and makers don't list their stockists. See [Who confirms availability](#who-confirms-availability). |
