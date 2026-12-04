//
//  PlaceCard.swift
//  Cove
//

import SwiftUI

/// A place in a business view's "Their locations" or "Also available at" row.
/// Matches the Figma Place Card, Size=Compact: photo on the left, then the
/// meta line and the name. Opens the place view.
///
/// The API has no place photo or distance yet, so the photo slot shows the
/// place type's symbol on `fills/quinary` and there is no distance badge. The
/// bookmark waits for visit lists.
struct PlaceCard: View {
    let id: String
    let name: String
    /// Place type code, e.g. `market` or `dessert_shop`.
    let type: String
    /// Text after the type on the meta line, such as an area or a schedule.
    var detail: String?

    private var typeLabel: String {
        DiscoveryItem.Place(id: id, name: name, type: type).typeLabel
    }

    private var meta: String {
        [typeLabel, detail].compactMap(\.self).joined(separator: " · ")
    }

    var body: some View {
        NavigationLink(value: Path.place(id: id)) {
            HStack(spacing: Spacing.md) {
                RoundedRectangle(cornerRadius: Radius.sm, style: .continuous)
                    .fill(Color.Colors.Fills.quinary)
                    .frame(width: 64, height: 64)
                    .overlay {
                        Image(systemName: PlaceTypeSymbol.name(for: type))
                            .font(.system(size: 24))
                            .foregroundStyle(Color.Colors.Fills.tertiary)
                    }
                    .accessibilityHidden(true)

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
        .buttonStyle(.plain)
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

#Preview {
    NavigationStack {
        VStack(spacing: Spacing.md) {
            PlaceCard(id: "1", name: "South Pearl Street Market", type: "market")
            PlaceCard(id: "1", name: "South Pearl Street Market", type: "market", detail: "Sundays")
        }
        .padding()
    }
}
