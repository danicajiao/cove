# Design System

This document is the authoritative reference for Cove's design system. It maps Figma design tokens and components to their Swift equivalents so that all UI work — by humans or agents — stays consistent.

**Figma file:** [Cove](https://www.figma.com/design/PQWPBacMcEeXzDyi7aalZY/Cove)

## Contents

- [Figma File Structure](#figma-file-structure)
- [Design Handoff](#design-handoff)
- [Color System](#color-system)
- [Typography](#typography)
- [Spacing](#spacing)
- [Corner Radius](#corner-radius)
- [Shadow](#shadow)
- [Components](#components)
- [Rules & Anti-Patterns](#rules--anti-patterns)
- [Roadmap & Known Gaps](#roadmap--known-gaps)

---

## Figma File Structure

| Page | Purpose |
|---|---|
| Cover | Title page |
| Views | Full screen mockups using component instances. One section per flow or demo business; each screen is a frame inside it |
| Components | All component definitions (source of truth for UI components) |
| Catalog | Demo item artwork, one section per demo business |
| Directory | Demo business and place artwork |
| Typography | Type scale reference sheet |
| Color | Color token reference sheet |
| Spacing & Radius | Spacing and corner radius token reference sheet |
| Playground | Experimental / scratch area |

### Variable Collections

| Collection | Purpose |
|---|---|
| `Primitives` | Raw values — hex colors, not used directly in UI |
| `Color` | Semantic color tokens aliased from Primitives |
| `Spacing` | 4pt-grid spacing tokens |
| `Radius` | Corner radius tokens |

---

## Design Handoff

Figma's Dev Mode statuses say which designs are ready to build and which are built. They are the handoff between design and code: issues link to a node with a status, agents check it before building, and it's updated when the code merges.

### Statuses

| Status | Meaning | Set by |
|---|---|---|
| **Ready for dev** | The design is final: it uses tokens and Components-page instances, and has no open questions. It can be built as drawn | The designer, in Figma |
| **Completed** | The SwiftUI view or component that implements it is merged, and its issue is closed | The designer, in Figma, after the post-merge AC steps |
| **Changed** | Figma sets this when a node marked Ready for dev or Completed is edited. The code may no longer match | Figma (can't be set by hand) |
| (none) | Work in progress. Don't build from it | — |

Edits that don't set Changed: updating a library component that the node uses, changing the value of a variable or style the node is already bound to. So a component change doesn't flag the views that use it; the component's own node is what shows Changed.

### Where to mark

- **Views:** mark each screen frame inside its section on the Views page (e.g. `Home View` inside the Home section), not the section. Variants of a screen (`Onboarding - Username · Error`) get their own status.
- **Components:** mark the component set, or the component when it has no variants. Figma only offers a status on top-level frames, sections and frames directly inside a section, so where the Components page wraps a component in a documentation frame (`Place Card`, `Buttons`), mark that frame. Agents read a node's status from the nearest marked parent, so the component set counts as marked through it.
- **Business, place and item views:** the **Mango Tree Coffee** section on the Views page is the main design for these screens; mark its frames. The other demo-business sections (Bonfire Burritos, Garage Sale Vintage, Denver Plant Club, Onyx Coffee Lab, Jarman and Co, Patagonia) show the same screens with different data, as references. Leave them unmarked, except a frame that shows a state Mango Tree doesn't, such as a market place view with vendors.
- Groups and text layers can't carry a status.
- Issues for UI work link to the exact node that carries the status (`?node-id=` in the Figma URL).

### Lifecycle

1. **Design** the view or component. No status yet.
2. **Mark Ready for dev.** Then file or update the issue with the node's URL.
3. **Build.** The agent (or person) implementing it checks the status first; see below.
4. **Merge.** In the post-merge AC steps, mark the node **Completed**.
5. **Change later.** When Figma shows **Changed** on a Completed node, decide whether the code needs updating. If it does, file an issue for the change. Then clear the flag with *Ready for dev → Done with changes*; the optional note shows in version history.

### What agents can and can't do

The Figma Plugin API can **read** a node's status but **not set it**: setting `devStatus` fails with "set node.devStatus is not yet supported" (checked 2026-12-10). So:

- **Agents read** the status with `use_figma`:
  ```js
  // The status of the node, or of the nearest parent that has one: a component set
  // inside a documentation frame is marked through that frame.
  let node = await figma.getNodeByIdAsync('<node-id>');
  while (node && node.type !== 'PAGE' && !node.devStatus) node = node.parent;
  return node && node.devStatus ? { marked: node.name, status: node.devStatus } : null;
  // status: { type: 'READY_FOR_DEV' } or { type: 'COMPLETED' }, sometimes with a description
  ```
  How Changed appears through the API hasn't been checked yet.
- **The designer sets** every status in Figma. After a UI PR merges, the agent lists the nodes to mark Completed instead of marking them.
- **The Completed status depends on the Figma plan.** Ready for dev is on every plan with Dev Mode; Completed needs a higher plan (see Figma's help article on Dev Mode statuses). Setting either needs a Full or Dev seat.

---

## Color System

Colors live in two places that must stay in sync:

- **Figma:** `Color` variable collection (semantic tokens aliased from `Primitives`)
- **Swift:** Asset catalog at `apps/ios/Cove/Resources/Assets.xcassets/Colors/`

The asset catalog folder structure maps directly to Swift: `Colors/Fills/primary.colorset` → `Color.Colors.Fills.primary`.

> **Rule:** Always use semantic tokens. Never hardcode hex values or use `Color(.black)` / `Color(.white)`.

> **Dark mode note:** All color tokens have light and dark variants in the asset catalog. Dark mode values are currently placeholders — they will be updated once the dark palette is defined in Figma. The semantic token structure means no Swift code changes will be needed when that happens.

> **Open question — `Fills.inverse` vs `Fills.surface`:** `Fills.inverse` currently serves two roles: (1) the elevated component surface on a light background (input fields, cards), and (2) white foreground elements on dark fills (white text/icons on a brown button). These are semantically different and may need to be split into separate tokens (`Fills.surface` and `Fills.inverse`) when the dark palette is designed — in dark mode they would require different values. Defer this decision until dark mode is defined in Figma, as the right split will be obvious then.

### Fills

Surface colors for UI components (buttons, cards, chips, sheets, overlays) that sit on top of a background. Use `Fills.*` when coloring the surface of an element, not the canvas behind it.

| Figma variable | Swift | Value / Meaning |
|---|---|---|
| `fills/primary` | `Color.Colors.Fills.primary` | `#52331F` — dark brown, primary surface |
| `fills/secondary` | `Color.Colors.Fills.secondary` | `#2B2627` — charcoal, secondary surface |
| `fills/inverse` | `Color.Colors.Fills.inverse` | `#FFFFFF` — white, on-dark surfaces |
| `fills/tertiary` | `Color.Colors.Fills.tertiary` | Charcoal 60% opacity |
| `fills/quaternary` | `Color.Colors.Fills.quaternary` | Charcoal 30% opacity |
| `fills/quinary` | `Color.Colors.Fills.quinary` | Charcoal 10% opacity |
| `fills/senary` | `Color.Colors.Fills.senary` | Charcoal 5% opacity — Business Logo and Place Card surfaces |
| `fills/image` | `Color.Colors.Fills.image` | `#F0F6FF` (`sky/50`) — behind item photos on the Item card and the item view, showing through transparent backgrounds and around cutouts shown whole |

### Text

Used for foreground text colors.

| Figma variable | Swift | Value / Meaning |
|---|---|---|
| `text/primary` | `Color.Colors.Text.primary` | `#52331F` — dark brown, primary text |
| `text/secondary` | `Color.Colors.Text.secondary` | `#2B2627` — charcoal text |
| `text/inverse` | `Color.Colors.Text.inverse` | `#FFFFFF` — white text on dark backgrounds |
| `text/tertiary` | `Color.Colors.Text.tertiary` | Charcoal 60% opacity |
| `text/quaternary` | `Color.Colors.Text.quaternary` | Charcoal 30% opacity |
| `text/quinary` | `Color.Colors.Text.quinary` | Charcoal 10% opacity |

### Strokes

Used for borders and dividers.

Borders sit inside the element and never change its size. In Figma, set the stroke to **Inside** and keep strokes excluded from the auto layout. In SwiftUI, use `.strokeBorder()` in an overlay or background; `.stroke()` draws half the line outside the shape.

| Figma variable | Swift | Value / Meaning |
|---|---|---|
| `strokes/primary` | `Color.Colors.Strokes.primary` | `#52331F` — dark brown border |
| `strokes/secondary` | `Color.Colors.Strokes.secondary` | `#2B2627` — charcoal border |

### Brand

Brand palette colors used for identity, accents, and category expression.

| Figma variable | Swift | Value / Meaning |
|---|---|---|
| `brand/primary` | `Color.Colors.Brand.primary` | `#52331F` — dark brown |
| `brand/secondary` | `Color.Colors.Brand.secondary` | `#FFFFFF` — white |
| `brand/accent` | `Color.Colors.Brand.accent` | `#E29547` — amber, interactive accent |
| `brand/coral` | `Color.Colors.Brand.coral` | `#FF8181` — coral |
| `brand/amber` | `Color.Colors.Brand.amber` | `#FFB557` — amber |
| `brand/lemon` | `Color.Colors.Brand.lemon` | `#FFFAA0` — pale yellow |
| `brand/sage` | `Color.Colors.Brand.sage` | `#8BA96A` — sage green |
| `brand/sky` | `Color.Colors.Brand.sky` | `#6CA8D0` — blue |
| `brand/iris` | `Color.Colors.Brand.iris` | `#7D8BDB` — indigo |
| `brand/lilac` | `Color.Colors.Brand.lilac` | `#D3C6FF` — pale violet |

The Spectrum divider runs through seven of these in rainbow order: coral, amber, lemon, sage, sky, iris, lilac. The app's `SpectrumDivider` repeats the list so the gradient can move, which also blends lilac back into coral.

### Blend

Supporting colors halfway between two neighboring colors in the spectrum. Use them when a brand color is needed but the seven above don't fit. The Color Map on Figma's Color page shows where each one sits.

| Figma variable | Swift | Value / Meaning |
|---|---|---|
| `blend/peach` | `Color.Colors.Blend.peach` | `#FF9B6C` — coral + amber |
| `blend/gold` | `Color.Colors.Blend.gold` | `#FFD87C` — amber + lemon |
| `blend/lime` | `Color.Colors.Blend.lime` | `#C5D285` — lemon + sage |
| `blend/teal` | `Color.Colors.Blend.teal` | `#7BA99D` — sage + sky |
| `blend/cornflower` | `Color.Colors.Blend.cornflower` | `#759AD5` — sky + iris |
| `blend/periwinkle` | `Color.Colors.Blend.periwinkle` | `#A8A9ED` — iris + lilac |
| `blend/pink` | `Color.Colors.Blend.pink` | `#E9A3C0` — lilac + coral |

These are fixed values: each is the average of its two brand colors' red, green and blue. If a brand color changes, recalculate the blends on either side of it in both Figma and the asset catalog.

### Backgrounds

Page-level canvas colors. Use for the outermost `.background()` of a screen or major section — the surface everything else sits on. If you're coloring a component rather than the canvas behind it, use `Fills.*` instead.

| Figma variable | Swift | Value / Meaning |
|---|---|---|
| `backgrounds/primary` | `Color.Colors.Backgrounds.primary` | Off-white warm background |
| `backgrounds/secondary` | `Color.Colors.Backgrounds.secondary` | `#FFFFFF` — white, used as a secondary canvas surface |

### Category

Used to tint the coffee category tiles.

| Figma variable | Swift | Value / Meaning |
|---|---|---|
| `category/fruity` | `Color.Colors.Category.fruity` | Warm pink-red |
| `category/choco` | `Color.Colors.Category.choco` | Warm brown |
| `category/citrus` | `Color.Colors.Category.citrus` | Golden yellow |
| `category/earthy` | `Color.Colors.Category.earthy` | Muted green-grey |
| `category/floral` | `Color.Colors.Category.floral` | Soft lavender |

### Feedback

| Figma variable | Swift | Value / Meaning |
|---|---|---|
| `feedback/star` | `Color.Colors.Feedback.star` | `#FFC107` — star rating yellow. No view uses it since the Star Rating moved to `brand/amber` (#579) |

### Support

Used for alerts, banners, and status indicators. Each state has three roles:

- **`fill`** — the solid indicator color itself (icon fill, badge background, border highlight)
- **`fg`** — foreground text or icon color used *on top of* the surface, darker for contrast
- **`surface`** — a light tinted background for the alert container or banner

> **Naming note:** The Figma variable is named `support/*/default` but Swift's `default` is a reserved keyword. The Swift colorset uses `fill` instead.

| Figma variable | Swift | Value |
|---|---|---|
| `support/success/default` | `Color.Colors.Support.Success.fill` | `#8BA96A` — sage |
| `support/success/fg` | `Color.Colors.Support.Success.fg` | `#4A6B35` — dark sage |
| `support/success/surface` | `Color.Colors.Support.Success.surface` | `#EEF5E8` — light sage |
| `support/warning/default` | `Color.Colors.Support.Warning.fill` | `#FFB557` — amber |
| `support/warning/fg` | `Color.Colors.Support.Warning.fg` | `#8C5E00` — dark amber |
| `support/warning/surface` | `Color.Colors.Support.Warning.surface` | `#FFF4E0` — light amber |
| `support/error/default` | `Color.Colors.Support.Error.fill` | `#FF8181` — coral |
| `support/error/fg` | `Color.Colors.Support.Error.fg` | `#B83232` — dark coral |
| `support/error/surface` | `Color.Colors.Support.Error.surface` | `#FFF0F0` — light coral |

### Shadow color

| Swift | Value |
|---|---|
| `Color.Colors.shadow` | `#1F1F1F` at 10% opacity |

---

## Typography

Font files live in `apps/ios/Cove/Resources/`. Always use `Font.custom()` — never use system fonts for content text.

### Type Scale

| Figma style | Font | Size | Line height | Letter spacing | Swift |
|---|---|---|---|---|---|
| Gazpacho/Display | Gazpacho-Black | 40pt | 44 | -4.2% | `.textStyle(.display)` |
| Gazpacho/Heading XL | Gazpacho-Black | 32pt | 38 | -4.2% | `.textStyle(.headingXL)` |
| Gazpacho/Heading LG | Gazpacho-Black | 28pt | 34 | -4.2% | `.textStyle(.headingLG)` |
| Gazpacho/Heading MD | Gazpacho-Black | 24pt | 30 | -4.2% | `.textStyle(.headingMD)` |
| Gazpacho/Heading SM | Gazpacho-Black | 20pt | 26 | -4.2% | `.textStyle(.headingSM)` |
| Gazpacho/Heading XS | Gazpacho-Black | 12pt | 16 | -4.2% | `.textStyle(.headingXS)` |
| Lato/Body LG | Lato-Bold | 18pt | 28 | 0 | `.textStyle(.bodyLG)` |
| Lato/Body MD | Lato-Regular | 16pt | 24 | 0 | `.textStyle(.bodyMD)` |
| Lato/Body SM | Lato-Regular | 14pt | 20 | 0 | `.textStyle(.bodySM)` |
| Lato/Body SM Bold | Lato-Bold | 14pt | 20 | 0 | `.textStyle(.bodySMBold)` |
| Lato/Caption | Lato-Regular | 12pt | 16 | 0 | `.textStyle(.caption)` |
| Lato/Caption Bold | Lato-Bold | 12pt | 16 | 0 | `.textStyle(.captionBold)` |
| Lato/Caption SM | Lato-Regular | 10pt | 12 | 0 | `.textStyle(.captionSM)` |

`TextStyle` (`Constants/TextStyle.swift`) mirrors these styles. `.textStyle(_:)` sets the font, letter spacing and line height. Figma's percentage letter spacing is relative to the font size, so the SwiftUI tracking is `size × letterSpacing`. When a Figma style changes, update its case there.

**Line heights** follow Figma's model: every line is exactly the style's line height, with the font's own line (ascent plus descent, which is what SwiftUI lays out) centered in it. `.textStyle(_:)` applies them with the private `FigmaLineHeight` modifier:

- `.lineSpacing` adds the line height less the font's line between lines;
- vertical padding of half that difference goes above the first line and below the last, so one line of Body MD is 24 pt and three wrapped lines are 72 pt.

SwiftUI rounds a text's height up to whole pixels, so the padding is worked out from the rounded line and split on whole pixels (the top rounds down, the bottom takes the rest). Both values grow with Dynamic Type: they're scaled through the font (`UIFontMetrics.scaledFont`), because `UIFontMetrics.scaledValue(for:)` rounds to pixels and throws the sum off by one. Every style's font line is shorter than its Figma line height, from Caption SM (equal) to Body LG (6.4 pt shorter); if a font's line were taller, text would keep its own height rather than clip. iOS 26's `.lineHeight(.exact(points:))` gets the height right but puts all the extra space on one side of the line (below Lato, above Gazpacho), so it isn't used.

Line height is a view modifier, so `.textStyle(_:)` returns a view, not `Text`. For text that goes inside other text (`Text("\(name)\(badge)")`, as in `BadgedTitle`), style the pieces with `.textStyleFont(_:)` (font and letter spacing, as `Text`) and apply `.textStyle(_:)` to the combined text.

### Rules

- **Use `.textStyle(_:)`** for any text that matches a style above, instead of `Font.custom` with a size
- **Headings / display text:** Gazpacho-Black
- **Body / UI text:** Lato-Regular (default); Body SM Bold for button labels, tabs, links and row titles; Caption Bold for field labels
- **Poppins is removed** — do not use `Poppins-Regular` or `Poppins-SemiBold` anywhere

---

## Spacing

Based on a **4pt grid**. Defined in `apps/ios/Cove/Constants/Spacing.swift` — use the named constants instead of raw values.

| Figma token | Swift constant | Value | Primary use |
|---|---|---|---|
| `spacing/xs` | `Spacing.xs` | 4pt | Icon/label gap, tight component internals |
| `spacing/sm` | `Spacing.sm` | 8pt | Label → input gap, icon margins, badge padding |
| `spacing/md` | `Spacing.md` | 12pt | Between components in a group, cell padding |
| `spacing/lg` | `Spacing.lg` | 16pt | Screen edge inset, row vertical padding, card internals |
| `spacing/xl` | `Spacing.xl` | 20pt | Between form fields, button vertical padding |
| `spacing/2xl` | `Spacing.xxl` | 24pt | Card-to-card gap, section breathing room |
| `spacing/3xl` | `Spacing.xxxl` | 32pt | Major section separators, modal padding |
| `spacing/4xl` | `Spacing.xxxxl` | 48pt | Hero spacing, top-of-screen clearance |

```swift
.padding(.horizontal, Spacing.lg)
.padding(.bottom, Spacing.xxl)
VStack(spacing: Spacing.md) { ... }
```

---

## Corner Radius

Based on a **2pt step** at smaller sizes. Defined in `apps/ios/Cove/Constants/Radius.swift` — use the named constants instead of raw values.

| Figma token | Swift constant | Value | Primary use |
|---|---|---|---|
| `radius/none` | `Radius.none` | 0pt | Dividers, full-width elements |
| `radius/xs` | `Radius.xs` | 2pt | Tags, badges, small chips |
| `radius/sm` | `Radius.sm` | 4pt | Input fields, tooltips |
| `radius/md` | `Radius.md` | 8pt | Buttons, list rows, image thumbnails |
| `radius/lg` | `Radius.lg` | 10pt | Cards, sheets, action menus |
| `radius/xl` | `Radius.xl` | 16pt | Large cards, modals, featured banners |
| `radius/full` | `Radius.full` | 9999pt | Pills, avatar chips, toggle tracks |

```swift
.cornerRadius(Radius.md)  // buttons, list rows
.cornerRadius(Radius.lg)  // cards, sheets
```

---

## Shadow

A 5-layer compound shadow defined in `apps/ios/Cove/Styles/CustomShadow.swift`. Apply with the `.customShadow()` modifier.

**Figma:** Effect style `Shadow/Custom`

```swift
SomeView()
    .customShadow()
```

The shadow layers (outermost to innermost):

| Opacity | Radius | Y offset |
|---|---|---|
| 0% | 5 | 16 |
| 1% | 4 | 10 |
| 2% | 3 | 6 |
| 3% | 3 | 3 |
| 4% | 1 | 1 |

---

## Components

All components are defined in the **Components page** of the Figma file. Views should use instances of these components, not detached copies.

| Figma component | Swift file(s) | Notes |
|---|---|---|
| Buttons / Primary | `apps/ios/Cove/Styles/PrimaryButton.swift` | `PrimitiveButtonStyle`, uses `fills/primary` + `fills/inverse`. Dims to 40% when disabled (Large Button `State=Disabled`) |
| Buttons / Secondary | `apps/ios/Cove/Styles/SecondaryButton.swift` | Outlined style, uses `strokes/primary`. Dims to 40% when disabled |
| Buttons / Social Login | `apps/ios/Cove/Components/SmallSocialButton.swift` | Google, Facebook, Apple variants. Each starts its provider's sign-in and shows failures in an alert |
| Text Field | `apps/ios/Cove/Components/CustomTextField.swift` | `State` Empty (placeholder) or Filled (`Value` in `text/primary`); Label, Placeholder, Leading Icon (off by default), Secure (eye toggle), Helper. Helper text lives in the view |
| Section Header | `apps/ios/Cove/Components/SectionHeader.swift` | Title (Body LG) + optional link (Body MD) in `brand/accent`: "See all →" or "Map →". See [Section header links](#section-header-links) |
| Wordmark | `apps/ios/Cove/Components/Wordmark.swift` | The "Cove." logo in Gazpacho Heavy: `.large` (60/66) on Welcome and `.regular` (40/44) above the auth and onboarding forms, both at -4.2%. Not a text style |
| Divider | `apps/ios/Cove/Components/OrDivider.swift` | Plain line and "OR" variants. `OrDivider` is the "OR" variant (Caption in `text/quaternary` between two `fills/quaternary` rules), used in the sign-up sheet |
| Item | `apps/ios/Cove/Components/ItemCard.swift` | Photo over `fills/image`, filling its slot or shown whole as its `fit` says (photos fill, cutouts are shown whole), then name (Heading XS), maker (Caption), price (Body SM Bold). `On Sale=Yes` when the item has a sale price: the regular price struck through in `text/quaternary`, then the sale price in `brand/sage` |
| Category Card | `apps/ios/Cove/Components/CategoryCard.swift` | Home shelf card, 130×60: parent (Caption SM), name (Heading XS). One variant per category image |
| Interest Category Card | `apps/ios/Cove/Components/InterestCategoryCard.swift` | Onboarding card: name (Heading MD), selected badge |
| Chip | `apps/ios/Cove/Components/Chip.swift` | Onboarding interest pill (Body SM) |
| Signal chips (Place Header, Business Header, Place Card, Business Card) | `apps/ios/Cove/Components/SignalChip.swift` | `SignalChip` (Caption in `support/success/fg` on `support/success/surface`); `SignalChipRow` shows a signal's short label when it has one, up to three, wrapping in headers (cards show two in one row) |
| Business Logo | `apps/ios/Cove/Components/BusinessLogo.swift` | `.large` (64) on the business header, `.small` (48) on the Business Card. Logo image, or a monogram when there is none |
| Business Card | `apps/ios/Cove/Components/BusinessCard.swift` | Home's Businesses with purpose and the place view's Vendors row: cover (placeholder without one), logo, name, "Kind · City, ST", description, two signal chips. A vendor shows its schedule and note at the place in the description's slot. A small Follow button ends the logo row; VoiceOver reads the card as one button, so Follow is offered as an action on it (`followAccessibilityAction(_:)`) and the card reads "Following" when followed |
| Place Card | `apps/ios/Cove/Components/PlaceCard.swift` | `.large` on Home's Places near you (photo, distance badge, meta, name, description, two signal chips); `.compact` for the item view's place rows, the business view's Their locations and Also available at, and the place view's Other {business} locations (photo with the distance badge, "Type · City, ST", name, optional Availability Line, Bookmark Button). Without a photo the slot shows a place-type symbol; without a distance there's no badge. The distance badge uses `fills/quaternary` (Figma has an untokenized 12% black with a glass effect and a drop shadow). The compact bookmark has no action until visit lists ship; the large card leaves it out |
| Place Row | `apps/ios/Cove/Components/PlaceRow.swift` | A Section Header ("Map →" by default, or none) over a sideways row of compact Place Cards, for the business view's Their locations and Also available at, the place view's Other {business} locations and the item view's place rows. **Card width:** every card is as wide as the section, the screen less its 20pt (`spacing/xl`) margins, with 12pt (`spacing/md`) between cards, as in the Figma rows (362pt on a 402pt frame). With several places the row snaps a card at a time; one place doesn't scroll. The header stays inside the margins while the cards scroll to the screen's edges. An empty row draws nothing; the Section Rule above it is the caller's |
| Availability Line | `apps/ios/Cove/Components/AvailabilityLine.swift` | Caption line on compact place cards: icon, wording, dot, time. Recent (`support/success/fg`, "Recently seen here"), Stale (`text/tertiary`, "Seen here"), Business verified (`brand/accent`, "Verified by owner"). Shown only in previews until availability data exists |
| Bookmark Button - Small | `apps/ios/Cove/Components/BookmarkButton.swift` | 26pt `fills/inverse` circle with a `bookmark` glyph in `fills/primary`. Default variant only; the action is empty until visit lists ship |
| Item Header | `apps/ios/Cove/Components/ItemHeader.swift` | Top of the item view: name (Heading LG) with a Verification Badge after its last word, maker (Body MD, a link to the business view when it has one), category path (Body SM), price (Body LG: `brand/accent`, or `brand/sage` for `Price=Sale`) with a Caption note ("On sale · was $20", "at Mango Tree Coffee · Englewood, CO"), description (Body MD). The badge is the item's verification level, drawn by `BadgedTitle` |
| Title | `apps/ios/Cove/Components/BadgedTitle.swift` | The name in the business, place and item headers with its Verification Badge 8pt (`spacing/sm`) after the last word, centered on the last line; the two wrap together. Tapping the badge scrolls the page to its Verification Section (`VerificationScroll.swift`) |
| Verification Badge | `apps/ios/Cove/Components/VerificationBadge.swift` | 24×20 slot: Community added (`person.2`, `fills/tertiary`), Community verified (`checkmark.seal`, `support/success/fg`), Business verified (`checkmark.seal.fill`, `brand/accent`) |
| Verification Section, Confirm Prompt, Claim Prompt | `apps/ios/Cove/Components/VerificationSection.swift`, `apps/ios/Cove/Components/PageVerificationSection.swift` | Top of More details on the business, place and item views: "Verification" (Body SM, `text/tertiary`), the level with its badge, a detail line ("Confirmed by 23 people · 2 days ago"), then the prompts. Unclaimed pages: Confirm Prompt ("Confirm details"), then a quieter Claim Prompt ("Claim this page", businesses and places only). Claimed pages: "Suggest an edit" only. Links are Body SM Bold in `brand/accent`. "You confirmed these details" (after confirming) has no Figma design yet. Claim and Suggest an edit show a "Coming soon" alert. See [Data Model: Verification levels](DATA_MODEL.md#verification-levels) |
| Rating & Reviews, Star Rating | `apps/ios/Cove/Components/RatingReviews.swift`, `apps/ios/Cove/Components/Rating.swift` | Score (Body SM Bold), five 16pt stars (`brand/amber`, unfilled `fills/quinary`), review count (Caption) with a chevron, four overlapping reviewer avatars, on a `fills/senary` card with a `strokes/primary` border. Mock values and an empty action until reviews ship; the avatars are bundled mock images (`Review Avatars` in the asset catalog) |
| Follow Button | `apps/ios/Cove/Components/FollowButton.swift` | Pill: `.large` (Body SM Bold, 8×20 padding) in the business and place headers, `.small` (Caption, 4×8) at the end of the Business Card's logo row. Follow is outlined in `strokes/primary`; Following is filled `fills/quinary`. Takes a `FollowTarget` and reads its state from `FollowStore`; a guest's tap opens the sign-up sheet |
| Business Header, Place Header | `BusinessHeader` in `apps/ios/Cove/Views/Business/BusinessView.swift`, `PlaceHeader` in `apps/ios/Cove/Views/Place/PlaceView.swift` | Logo and Follow (business) or meta and Follow (place), name, type · area (· distance on a place), followers (`FollowerCountLabel`: Caption, `text/tertiary`; the page's `follower_count`, moved by one on follow or unfollow), description, signals |
| Share Button - Large | `apps/ios/Cove/Components/ShareButton.swift` | 44pt circle like `BackButton` with `square.and.arrow.up`; opens the system share sheet. The item view's top bar, opposite the back button |
| Indicator | `PageDots` in `apps/ios/Cove/Views/ItemDetailView.swift` | Page dots on the item view's photo carousel, shown with more than one photo: 4pt dots 4pt apart, the current page in `fills/primary` and the others at 20% |
| Home Header | `HomeHeader` and `HeaderPhoto` in `apps/ios/Cove/Views/HomeView.swift`, `apps/ios/Cove/Components/FilmGrain.swift` | The greeting (Heading LG, `text/inverse`) over the covering city's photo, which runs from the top of the screen to the search field's vertical center. `HomeView` reads the field's bounds with an anchor preference (`SearchFieldBoundsKey`) and clips the photo to that height, so every photo ends at the same place whatever its shape. While the city is looked up and its photo loads, a flat `fills/tertiary` shows instead, without the effects (pinned to the light appearance so the white greeting stays readable in Dark Mode). Cities without a photo, and photos that fail to load, show the bundled `HomeHeaderFallback` image. Figma's effects are on by default and can be switched off per photo with `HeaderPhotoEffects`: a gradient to 60% `brand/primary` (pinned to the light appearance so it stays brown in Dark Mode) and film grain at 15%. The photo stretches upward when Home is pulled down past the top, keeping its bottom edge on the field. Home has no pull to refresh |
| City Badge | `apps/ios/Cove/Components/RotatingCityBadge.swift` | "DENVER, CO •" (Lato Bold, `text/inverse`) repeated around a 143pt circle that turns counterclockwise every 20 seconds, overlapping the header's trailing edge. The text comes from reverse geocoding where the person is, so it shows outside covered cities too. Hidden without a location; holds still with Reduce Motion |
| Tab Bar | `apps/ios/Cove/Views/MainView.swift` | System `TabView` with labels: Home, Browse, Favorites, Profile. No Bag tab |
| Divider (Thin), More details | `apps/ios/Cove/Components/DetailScreen.swift` | `SectionRule` and `MoreDetailsSection` (a row can link to a website or to a page in the app; on a place, "Run by" is the first row under Verification), with `DetailScreen`, the cover and content sheet shared by the place and business views |
| Bag Item | `apps/ios/Cove/Components/` | Quantity stepper in `brand/accent`, price in `text/primary` |
| Store Card | `apps/ios/Cove/Components/` | Circular logo + store name |
| Promotional Banner | `apps/ios/Cove/Components/PromotionalBanner.swift` | `.promo1` (image with card) and `.promo2` (compact) |
| Hero Art | `apps/ios/Cove/Resources/` | Illustrative identity tiles — fixed colors by design |
| Tiles | `apps/ios/Cove/Resources/` | Decorative loading indicator tiles — fixed colors by design |
| Icons | `apps/ios/Cove/Resources/` | Social auth icons — third-party brand colors, intentionally fixed |

### Section header links

Whether a section header shows a link depends on what the section holds:

| Section holds | Link | Examples |
|---|---|---|
| A list of places | Always "Map", even for one place. The one exception is the item view's Viewing from, which holds only the place the item was opened from and has no link | Their locations, {Business} locations, Other {business} locations, Also available at |
| A grid of items | "See all" when there are more items than it shows. No link when it shows everything or is empty | Available here, From {business} |
| A horizontal scroll row | Always "See all", since the row shows only the first few | More from {business}, More at this location |

---

## Rules & Anti-Patterns

### Always

- Use `Color.Colors.*` for all colors
- Use `.textStyle(_:)` for text; fall back to `Font.custom` only for text outside the Figma styles
- Use `.customShadow()` for card/sheet elevation
- Use spacing values from the 4pt grid
- Use corner radius values from the token scale
- Use component instances from the Figma Components page, not detached copies

### Never

- Hardcode hex values: `Color(hex: "#52331F")` ✗
- Use system fonts for content: `.font(.body)` or `.font(.headline)` ✗
- Use Poppins: `Font.custom("Poppins-Regular", ...)` ✗
- Use pure black or white: `Color.black` / `Color.white` ✗ — use `fills/primary` and `fills/inverse`
- Detach Figma component instances before implementing

---

## Roadmap & Known Gaps

| Area | Status | Notes |
|---|---|---|
| Spacing constants | ✅ Done | `apps/ios/Cove/Constants/Spacing.swift` |
| Radius constants | ✅ Done | `apps/ios/Cove/Constants/Radius.swift` |
| Support colors | ✅ Done | `apps/ios/Cove/Resources/Assets.xcassets/Colors/Support/` |
| Color naming drift | ✅ Done | Asset catalog renamed to match Figma variable names |
| Codebase realignment | ✅ Done | All Views and Components use `Color.Colors.*`, `Spacing.*`, `Radius.*`, and `Lato` fonts |
| `BagView` realignment | ⏳ Pending | Excluded from realignment pass — scheduled for full rework |
