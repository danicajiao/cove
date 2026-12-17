//
//  PlaceCard.swift
//  Cove
//

import SwiftUI

/// A place, matching the Figma Place Card. Opens the place view.
///
/// - `.large`: photo on top with a distance badge, then the meta line, name,
///   description and signal chips. Home's "Places near you" row.
/// - `.compact`: photo on the left with the distance badge on it, then the
///   meta line ("Type · City, ST"), the name and an optional availability
///   line, and a bookmark button on the trailing side. The place lists on
///   item views, and a business view's "Their locations" and "Also available
///   at" rows.
///
/// Without a photo the slot shows the place type's symbol on `fills/quinary`,
/// never a spinner. Without a distance there's no badge. The compact bookmark
/// does nothing until visit lists ship (#479); the large card leaves it out.
struct PlaceCard: View {
    enum Size {
        case large
        case compact
    }

    let place: Components.Schemas.PlaceSummary
    /// Straight-line distance from the user, in metres. No badge when nil.
    var distanceM: Double?
    /// Text after the type on the meta line. The place's area ("City, ST")
    /// when nil; the meta line shows only the type when neither is set.
    var detail: String?
    var size: Size = .compact
    /// The sighting line under the name on compact cards. Leave it nil for
    /// real places: there's no availability data yet.
    var availability: AvailabilityLine?

    /// The place's `kind` when it has one, e.g. "Vintage & Bar"; otherwise its type's label.
    private var typeLabel: String {
        place.kind ?? place._type.label
    }

    /// What follows the type on the meta line.
    private var metaDetail: String? {
        detail?.nilIfEmpty ?? place.area
    }

    private var meta: String {
        [typeLabel, metaDetail].compactMap(\.self).joined(separator: " · ")
    }

    var body: some View {
        NavigationLink(value: Path.place(id: place.id)) {
            switch size {
            case .large: large
            case .compact: compact
            }
        }
        .buttonStyle(.plain)
    }

    // MARK: - Large

    private var large: some View {
        VStack(alignment: .leading, spacing: 0) {
            photo(symbolSize: 40)
                .frame(height: 160)
                .frame(maxWidth: .infinity)
                .clipped()
                .overlay(alignment: .bottomLeading) {
                    distanceBadge
                        .padding(Spacing.sm)
                }

            VStack(alignment: .leading, spacing: Spacing.sm) {
                VStack(alignment: .leading, spacing: Spacing.xs) {
                    Text(meta)
                        .textStyle(.caption)
                        .foregroundStyle(Color.Colors.Text.tertiary)
                        .lineLimit(1)
                    Text(place.name)
                        .textStyle(.headingSM)
                        .foregroundStyle(Color.Colors.Text.primary)
                        .lineLimit(1)
                    if let description = place.description, !description.isEmpty {
                        Text(description)
                            .textStyle(.bodySM)
                            .foregroundStyle(Color.Colors.Text.secondary)
                            .lineLimit(2)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)

                if !place.signals.isEmpty {
                    SignalChipRow(signals: place.signals, limit: 2, wraps: false)
                }
            }
            .padding(Spacing.md)
        }
        .frame(maxHeight: .infinity, alignment: .top)
        .background(Color.Colors.Fills.inverse)
        .clipShape(RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
        .customShadow()
        .contentShape(RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
    }

    // MARK: - Compact

    private var compact: some View {
        HStack(spacing: Spacing.md) {
            photo(symbolSize: 24)
                .frame(width: 64, height: 64)
                .clipShape(RoundedRectangle(cornerRadius: Radius.sm, style: .continuous))
                .overlay(alignment: .bottom) {
                    distanceBadge
                        .padding(.bottom, Spacing.xs)
                }

            VStack(alignment: .leading, spacing: 2) {
                compactMeta
                Text(place.name)
                    .textStyle(.headingSM)
                    .foregroundStyle(Color.Colors.Text.primary)
                    .lineLimit(1)
                availability
            }
            .frame(maxWidth: .infinity, alignment: .leading)

            BookmarkButton()
        }
        .padding(Spacing.md)
        .background(Color.Colors.Fills.senary, in: RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
        .overlay {
            RoundedRectangle(cornerRadius: Radius.lg, style: .continuous)
                .strokeBorder(Color.Colors.Strokes.primary, lineWidth: 1)
        }
        .contentShape(RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
    }

    /// "Type · City, ST": the type stays whole and the area truncates.
    private var compactMeta: some View {
        HStack(spacing: Spacing.xs) {
            Text(typeLabel)
                .layoutPriority(1)
            if let metaDetail {
                Text("·")
                    .accessibilityHidden(true)
                Text(metaDetail)
            }
        }
        .textStyle(.caption)
        .foregroundStyle(Color.Colors.Text.tertiary)
        .lineLimit(1)
    }

    // MARK: - Parts

    /// The place's photo, or its type's symbol when it has none or it fails to load.
    private func photo(symbolSize: CGFloat) -> some View {
        Color.Colors.Fills.quinary
            .overlay {
                if let image = place.image, let url = image.url(forSlot: photoSlot) {
                    AsyncImage(url: url) { phase in
                        if let loaded = phase.image {
                            loaded
                                .resizable()
                                .aspectRatio(contentMode: image.contentMode)
                        } else {
                            typeSymbol(size: symbolSize)
                        }
                    }
                } else {
                    typeSymbol(size: symbolSize)
                }
            }
            .accessibilityHidden(true)
    }

    /// The photo's slot: 280 × 160 on the large card, 64 pt square on the compact one.
    private var photoSlot: CGSize {
        size == .large ? CGSize(width: 280, height: 160) : CGSize(width: 64, height: 64)
    }

    private func typeSymbol(size: CGFloat) -> some View {
        Image(systemName: PlaceTypeSymbol.name(for: place._type))
            .font(.system(size: size))
            .foregroundStyle(Color.Colors.Fills.tertiary)
    }

    @ViewBuilder
    private var distanceBadge: some View {
        if let distanceM {
            Text(DistanceLabel.miles(fromMeters: distanceM))
                .textStyle(.captionBold)
                .foregroundStyle(Color.Colors.Text.inverse)
                .lineLimit(1)
                .padding(.horizontal, size == .large ? Spacing.sm : 5)
                .padding(.vertical, size == .large ? 3 : 1)
                .background(Color.Colors.Fills.quaternary, in: Capsule())
        }
    }
}

extension PlaceCard {
    /// A place from `GET /places` (Home's "Places near you"), as a large card.
    init(nearby: Components.Schemas.NearbyPlace) {
        self.init(
            place: nearby.value1,
            distanceM: nearby.value2.distance_m,
            detail: nearby.value1.area,
            size: .large
        )
    }
}

extension Components.Schemas.PlaceSummary {
    /// "City, ST", or nil when the place has neither.
    var area: String? {
        [city, state].compactMap { $0?.nilIfEmpty }.joined(separator: ", ").nilIfEmpty
    }
}

/// SF Symbol standing in for a place's photo, by place type.
enum PlaceTypeSymbol {
    static func name(for type: Components.Schemas.PlaceType) -> String {
        switch type.rawValue {
        case "cafe": "cup.and.saucer"
        case "restaurant": "fork.knife"
        case "bar", "taproom": "wineglass"
        case "bakery", "dessert_shop": "birthday.cake"
        case "gallery", "studio": "paintpalette"
        case "market": "basket"
        case "venue": "music.mic"
        case "online": "globe"
        default: "storefront"
        }
    }
}

/// Short distance labels for cards, as in the Figma mock-ups: tenths of a mile
/// under 10 mi, whole miles to 100 mi, then the nearest 5 mi.
enum DistanceLabel {
    static func miles(fromMeters meters: Double) -> String {
        let miles = meters / 1609.344
        switch miles {
        case ..<10:
            return String(format: "%.1f mi", (miles * 10).rounded() / 10)
        case ..<100:
            return "\(Int(miles.rounded())) mi"
        default:
            return "\(Int((miles / 5).rounded()) * 5) mi"
        }
    }
}

#Preview("Large") {
    NavigationStack {
        ScrollView(.horizontal) {
            HStack(spacing: Spacing.md) {
                PlaceCard(
                    place: .init(
                        id: "1", name: "South Pearl Street Market", _type: .market, city: "Denver",
                        description: "Sunday farmers market on South Pearl Street, May to November.",
                        signals: [.init(code: "b_corp", name: "B Corp Certified", short_name: "B Corp", weight: 3, status: .verified)]
                    ),
                    distanceM: 6400, detail: "Denver", size: .large
                )
                .frame(width: 280)
                PlaceCard(
                    place: .init(id: "2", name: "Rocky Mountain Vintage", _type: .shop, kind: "Vintage & Bar", signals: []),
                    detail: "Englewood", size: .large
                )
                .frame(width: 280)
            }
            .padding()
        }
    }
}

/// A bundled photo from `Preview Content` (development-only, not shipped), as image variants.
private let previewPhoto: Components.Schemas.ImageVariants? = Bundle.main
    .url(forResource: "category-preview-food", withExtension: "jpg")
    .map { .init(width: 390, height: 180, fit: .cover, thumb: $0.absoluteString, sm: $0.absoluteString, md: $0.absoluteString, lg: $0.absoluteString)
    }

#Preview("Compact") {
    let cafe = Components.Schemas.PlaceSummary(
        id: "1", name: "Mango Tree Coffee", _type: .cafe, city: "Englewood", state: "CO", image: previewPhoto, signals: []
    )
    let cafeWithoutPhoto = Components.Schemas.PlaceSummary(
        id: "4", name: "Mango Tree Coffee", _type: .cafe, city: "Littleton", state: "CO", signals: []
    )
    let market = Components.Schemas.PlaceSummary(
        id: "2", name: "South Pearl Street Market", _type: .market, city: "Denver", state: "CO", signals: []
    )
    let online = Components.Schemas.PlaceSummary(id: "3", name: "Garage Sale Vintage", _type: .online, signals: [])
    NavigationStack {
        ScrollView {
            VStack(spacing: Spacing.md) {
                // With a photo.
                PlaceCard(place: cafe, distanceM: 11100)
                // Without a photo: the type symbol.
                PlaceCard(place: cafeWithoutPhoto, distanceM: 15400)
                // Without a distance: no badge.
                PlaceCard(place: market)
                // Without an area: only the type on the meta line.
                PlaceCard(place: online)
                // With the availability line.
                PlaceCard(place: cafeWithoutPhoto, distanceM: 15400, availability: .init(status: .recent, time: "2d ago"))
                PlaceCard(place: market, distanceM: 7200, availability: .init(status: .stale, time: "5w ago"))
                PlaceCard(place: cafe, distanceM: 11100, availability: .init(status: .verifiedByOwner, time: "1d ago"))
            }
            .padding()
        }
    }
}
