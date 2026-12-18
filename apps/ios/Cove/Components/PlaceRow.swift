//
//  PlaceRow.swift
//  Cove
//

import SwiftUI

/// A titled row of compact place cards that scrolls sideways, as on the
/// business, place and item views ("Their locations", "Other {business}
/// locations", "Viewing from", "Also available at").
///
/// Every card is as wide as the section (the screen less its margins), as in
/// the Figma rows. With several places the row snaps a card at a time; with
/// one it doesn't scroll. The header sits inside the margins and the cards
/// scroll to the screen's edges. An empty row shows nothing.
///
/// The rule above a section stays with the caller, which decides where it goes.
struct PlaceRow: View {
    /// A card in the row: a place and its distance, when the request had a location.
    struct Entry: Identifiable {
        let place: Components.Schemas.PlaceSummary
        var distanceM: Double?

        var id: String {
            place.id
        }
    }

    let title: String
    /// The header's link label. `nil` hides it. "Map" does nothing until the map is built.
    var link: String? = "Map"
    let entries: [Entry]

    init(title: String, link: String? = "Map", entries: [Entry]) {
        self.title = title
        self.link = link
        self.entries = entries
    }

    /// A row of the places of any response that pairs a `PlaceSummary` with
    /// its distance (`BusinessPlace`, `VendorPlace`, `OtherLocation`, `ItemPlace`).
    init(title: String, link: String? = "Map", places: some Sequence<some PlaceRowPlace>) {
        self.init(title: title, link: link, entries: places.map { Entry(place: $0.value1, distanceM: $0.distanceM) })
    }

    var body: some View {
        if !entries.isEmpty {
            VStack(spacing: Spacing.lg) {
                SectionHeader(title: title, navigationText: link)
                    .padding(.horizontal, Spacing.xl)

                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: Spacing.md) {
                        ForEach(entries) { entry in
                            PlaceCard(place: entry.place, distanceM: entry.distanceM)
                                .containerRelativeFrame(.horizontal) { width, _ in
                                    width - Spacing.xl * 2
                                }
                        }
                    }
                    .scrollTargetLayout()
                    .padding(.horizontal, Spacing.xl)
                }
                .scrollTargetBehavior(.viewAligned)
                .scrollClipDisabled()
                .scrollDisabled(entries.count < 2)
            }
        }
    }
}

/// A response's place in a `PlaceRow`: its summary (`value1`) and distance.
protocol PlaceRowPlace {
    var value1: Components.Schemas.PlaceSummary { get }
    var distanceM: Double? { get }
}

extension Components.Schemas.BusinessPlace: PlaceRowPlace {
    var distanceM: Double? {
        value2.distance_m
    }
}

extension Components.Schemas.VendorPlace: PlaceRowPlace {
    var distanceM: Double? {
        value2.distance_m
    }
}

extension Components.Schemas.OtherLocation: PlaceRowPlace {
    var distanceM: Double? {
        value2.distance_m
    }
}

extension Components.Schemas.ItemPlace: PlaceRowPlace {
    var distanceM: Double? {
        value2.distance_m
    }
}

#if DEBUG
    #Preview("One place") {
        NavigationStack {
            ScrollView {
                PlaceRow(
                    title: "Other Mango Tree Coffee locations",
                    entries: [.init(place: PreviewDirectory.mangoTreeLittletonSummary, distanceM: 15450)]
                )
                .padding(.vertical, Spacing.xl)
            }
            .background(Color.Colors.Backgrounds.primary)
        }
    }

    #Preview("Several places") {
        NavigationStack {
            ScrollView {
                VStack(spacing: Spacing.xxxl) {
                    PlaceRow(title: "Their locations", entries: [
                        .init(place: PreviewCatalog.garageSaleVintage, distanceM: 640),
                        .init(place: PreviewDirectory.southPearlSummary, distanceM: 7240),
                        .init(place: PreviewCatalog.englewood, distanceM: 11100)
                    ])
                    // Without a location: no distance badges, and no link.
                    PlaceRow(title: "Viewing from", link: nil, entries: [
                        .init(place: PreviewCatalog.englewood),
                        .init(place: PreviewCatalog.littleton)
                    ])
                }
                .padding(.vertical, Spacing.xl)
            }
            .background(Color.Colors.Backgrounds.primary)
        }
    }
#endif
