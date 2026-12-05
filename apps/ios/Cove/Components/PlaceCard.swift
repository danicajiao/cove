//
//  PlaceCard.swift
//  Cove
//

import SwiftUI

/// A place, matching the Figma Place Card. Opens the place view.
///
/// - `.large`: photo on top with a distance badge, then the meta line, name,
///   description and signal chips. Home's "Places near you" row.
/// - `.compact`: photo on the left, then the meta line and the name. A business
///   view's "Their locations" and "Also available at" rows.
///
/// Without a photo the slot shows the place type's symbol on `fills/quinary`,
/// never a spinner. The bookmark waits for visit lists (#471), so it's left out.
struct PlaceCard: View {
    enum Size {
        case large
        case compact
    }

    let id: String
    let name: String
    /// Place type code, e.g. `market` or `dessert_shop`.
    let type: String
    /// A label that replaces the type's on the meta line, e.g. "Vintage & Bar".
    var kind: String?
    /// Text after the type on the meta line, such as an area or a schedule.
    var detail: String?
    var description: String?
    /// Straight-line distance from the user, in metres. No badge when nil.
    var distanceM: Double?
    var signals: [Components.Schemas.Signal] = []
    var image: Components.Schemas.ImageVariants?
    var size: Size = .compact

    private var typeLabel: String {
        kind ?? DiscoveryItem.Place(id: id, name: name, type: type).typeLabel
    }

    private var meta: String {
        [typeLabel, detail].compactMap(\.self).joined(separator: " · ")
    }

    var body: some View {
        NavigationLink(value: Path.place(id: id)) {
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
                    Text(name)
                        .textStyle(.headingSM)
                        .foregroundStyle(Color.Colors.Text.primary)
                        .lineLimit(1)
                    if let description, !description.isEmpty {
                        Text(description)
                            .textStyle(.bodySM)
                            .foregroundStyle(Color.Colors.Text.secondary)
                            .lineLimit(2)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)

                if !signals.isEmpty {
                    SignalChipRow(signals: signals, limit: 2, wraps: false)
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
                Text(meta)
                    .textStyle(.caption)
                    .foregroundStyle(Color.Colors.Text.tertiary)
                    .lineLimit(1)
                Text(name)
                    .textStyle(.headingSM)
                    .foregroundStyle(Color.Colors.Text.primary)
                    .lineLimit(1)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding(Spacing.md)
        .background(Color.Colors.Fills.senary, in: RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
        .overlay {
            RoundedRectangle(cornerRadius: Radius.lg, style: .continuous)
                .strokeBorder(Color.Colors.Strokes.primary, lineWidth: 1)
        }
        .contentShape(RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
    }

    // MARK: - Parts

    /// The place's photo, or its type's symbol when it has none or it fails to load.
    private func photo(symbolSize: CGFloat) -> some View {
        Color.Colors.Fills.quinary
            .overlay {
                if let url = image?.url(forTargetPointSize: size == .large ? 280 : 64) {
                    AsyncImage(url: url) { phase in
                        if let loaded = phase.image {
                            loaded
                                .resizable()
                                .scaledToFill()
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

    private func typeSymbol(size: CGFloat) -> some View {
        Image(systemName: PlaceTypeSymbol.name(for: type))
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
    init(nearby place: Components.Schemas.NearbyPlace) {
        self.init(
            id: place.id,
            name: place.name,
            type: place._type.rawValue,
            kind: place.kind,
            detail: [place.city, place.state].compactMap(\.self).joined(separator: ", ").nilIfEmpty,
            description: place.description,
            distanceM: place.distance_m,
            signals: place.signals,
            image: place.image,
            size: .large
        )
    }
}

/// SF Symbol standing in for a place's photo, by place type.
enum PlaceTypeSymbol {
    static func name(for type: String) -> String {
        switch type {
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
                    id: "1", name: "South Pearl Street Market", type: "market",
                    detail: "Denver", description: "Sunday farmers market on South Pearl Street, May to November.",
                    distanceM: 6400, signals: [.init(code: "b_corp", name: "B Corp Certified", short_name: "B Corp", weight: 3, status: .verified)],
                    size: .large
                )
                .frame(width: 280)
                PlaceCard(id: "2", name: "Rocky Mountain Vintage", type: "shop", kind: "Vintage & Bar", detail: "Englewood", size: .large)
                    .frame(width: 280)
            }
            .padding()
        }
    }
}

#Preview("Compact") {
    NavigationStack {
        VStack(spacing: Spacing.md) {
            PlaceCard(id: "1", name: "South Pearl Street Market", type: "market")
            PlaceCard(id: "1", name: "South Pearl Street Market", type: "market", detail: "Sundays", distanceM: 1200)
        }
        .padding()
    }
}
