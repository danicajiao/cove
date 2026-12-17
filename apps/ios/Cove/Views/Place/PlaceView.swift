//
//  PlaceView.swift
//  Cove
//

import SwiftUI

/// A place's page: who runs it, its vendors (for a market), the items
/// available there, the operator's other locations, and its website and
/// address. Matches the Figma Place View (South Pearl Street Market), and the
/// Locations row of the Mango Tree Coffee place views.
///
/// The header's badge and the Verification Section at the top of More
/// details show the place's verification level, with "Confirm details". The
/// rest of the page predates the Figma place redesign, which comes later.
struct PlaceView: View {
    @StateObject private var viewModel: PlaceViewModel

    init(
        placeId: String,
        placeRepository: PlaceRepository = CoveAPIPlaceRepository(),
        locate: (@MainActor () async -> HomeLocation?)? = nil
    ) {
        _viewModel = StateObject(
            wrappedValue: PlaceViewModel(placeId: placeId, placeRepository: placeRepository, locate: locate)
        )
    }

    var body: some View {
        Group {
            if let place = viewModel.place {
                PlaceContent(place: place, items: viewModel.items, otherLocations: viewModel.otherLocations, viewModel: viewModel)
            } else {
                DetailLoadState(isLoading: viewModel.isLoading || viewModel.errorMessage == nil, errorMessage: viewModel.errorMessage) {
                    await viewModel.fetchPlace(forceRefresh: true)
                }
            }
        }
        .task { await viewModel.fetchPlace() }
    }
}

private struct PlaceContent: View {
    let place: Components.Schemas.PlaceDetail
    let items: [DiscoveryItem]
    let otherLocations: [Components.Schemas.OtherLocation]
    @ObservedObject var viewModel: PlaceViewModel

    /// "Add hours" under a place without hours. Suggesting hours isn't built yet.
    @State private var showsAddHoursAlert = false

    /// "Available here" shows up to four items; "See all" appears when there are more.
    private static let itemLimit = 4

    private let columns = Array(repeating: GridItem(.flexible(), spacing: Spacing.md), count: 2)

    var body: some View {
        DetailScreen(cover: place.value1.image, coverSymbol: PlaceTypeSymbol.name(for: place.value1._type)) {
            PlaceHeader(place: place.value1, distanceM: place.value2.distance_m, badge: viewModel.verification?.badgeLevel)

            if !place.value2.vendors.isEmpty {
                SectionRule()
                vendors
            }

            if !items.isEmpty {
                SectionRule()
                availableHere
            }

            if let operatedBy = place.value1.operated_by, !otherLocations.isEmpty {
                SectionRule()
                otherLocationsSection(operatorName: operatedBy.name)
            }

            if !detailRows.isEmpty || viewModel.verification != nil {
                SectionRule()
                MoreDetailsSection(
                    rows: detailRows,
                    leading: viewModel.verification.map { _ in
                        PageVerificationSection(
                            page: .place(name: place.value1.name, operatorName: place.value1.operated_by?.name),
                            viewModel: viewModel
                        )
                    }
                )
            }
        }
        .alert("Coming soon", isPresented: $showsAddHoursAlert) {
            Button("OK", role: .cancel) {}
        } message: {
            Text("Adding hours isn't available yet.")
        }
    }

    // MARK: - Vendors

    private var vendors: some View {
        VStack(spacing: Spacing.lg) {
            SectionHeader(title: "Vendors")
                .padding(.horizontal, Spacing.xl)

            ScrollView(.horizontal, showsIndicators: false) {
                HStack(alignment: .top, spacing: Spacing.md) {
                    ForEach(place.value2.vendors, id: \.value1.id) { vendor in
                        BusinessCard(vendor: vendor)
                            .frame(width: 330)
                    }
                }
                .padding(.horizontal, Spacing.xl)
            }
            .scrollClipDisabled()
        }
    }

    // MARK: - Available here

    private var availableHere: some View {
        VStack(spacing: Spacing.lg) {
            SectionHeader(title: "Available here", navigationText: items.count > Self.itemLimit ? "See all" : nil)

            LazyVGrid(columns: columns, spacing: Spacing.lg) {
                ForEach(items.prefix(Self.itemLimit), id: \.id) { item in
                    ItemCard(item: item, fromPlaceId: place.value1.id)
                }
            }
        }
        .padding(.horizontal, Spacing.xl)
    }

    // MARK: - Other locations

    /// "Other {business} locations": the operator's other places as compact
    /// cards. One place fills the width; more scroll sideways a card at a
    /// time, each as wide as the section. "Map" does nothing until the map is built.
    private func otherLocationsSection(operatorName: String) -> some View {
        VStack(spacing: Spacing.lg) {
            SectionHeader(title: "Other \(operatorName) locations", navigationText: "Map")
                .padding(.horizontal, Spacing.xl)

            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: Spacing.md) {
                    ForEach(otherLocations, id: \.value1.id) { location in
                        PlaceCard(place: location.value1, distanceM: location.value2.distance_m)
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
            .scrollDisabled(otherLocations.count < 2)
        }
    }

    // MARK: - More details

    private var detailRows: [MoreDetailsRow] {
        var rows: [MoreDetailsRow] = []
        if let website = MoreDetailsRow.website(place.value2.website_url) {
            rows.append(website)
        }
        if let address = fullAddress {
            rows.append(.init(label: "Address", value: address))
        }
        if let hours = place.value2.hours?.displayText {
            rows.append(.init(label: "Hours", value: hours))
        } else {
            rows.append(.init(
                label: "Hours",
                value: "Not added yet",
                isPlaceholder: true,
                action: .init(title: "Add hours") { showsAddHoursAlert = true }
            ))
        }
        return rows
    }

    /// The street address followed by the city and state, e.g.
    /// "S Pearl St, Denver, CO".
    private var fullAddress: String? {
        [place.value2.address, place.value1.city, place.value1.state].compactMap { $0?.nilIfEmpty }.joined(separator: ", ").nilIfEmpty
    }
}

/// Top of the place page (Figma Place Header): name with its Verification
/// Badge; type, area and distance, "Run by" the operator and followers, with
/// Follow beside them; description and up to three of the operator's signals.
private struct PlaceHeader: View {
    let place: Components.Schemas.PlaceSummary
    /// Metres from the viewer; no distance when nil.
    var distanceM: Double?
    /// The badge after the name; none when nil.
    var badge: VerificationBadge.Level?

    private var meta: String {
        [place.kind ?? place._type.label, place.area, distanceM.map(DistanceLabel.miles(fromMeters:))]
            .compactMap(\.self).joined(separator: " · ")
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Spacing.md) {
            BadgedTitle(name: place.name, style: .headingXL, badge: badge)

            HStack(spacing: Spacing.md) {
                VStack(alignment: .leading, spacing: Spacing.xs) {
                    Text(meta)
                        .textStyle(.bodySM)
                        .foregroundStyle(Color.Colors.Text.tertiary)

                    if let operatedBy = place.operated_by {
                        NavigationLink(value: Path.business(id: operatedBy.id)) {
                            Text("Run by \(operatedBy.name)")
                                .textStyle(.bodySMBold)
                                .foregroundStyle(Color.Colors.Brand.accent)
                        }
                        .buttonStyle(.plain)
                    }

                    Text(FollowerCount.label(FollowerCount.mock(for: place.id)))
                        .textStyle(.caption)
                        .foregroundStyle(Color.Colors.Text.tertiary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)

                FollowButton()
            }

            if let description = place.description?.nilIfEmpty {
                Text(description)
                    .textStyle(.bodyMD)
                    .foregroundStyle(Color.Colors.Text.secondary)
                    .fixedSize(horizontal: false, vertical: true)
            }

            if !place.signals.isEmpty {
                SignalChipRow(signals: place.signals)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, Spacing.xl)
    }
}

#if DEBUG
    /// Previews send no location: the preview repository's distances are fixed.
    @MainActor
    private func placePreview(_ placeId: String, repository: PlaceRepository = PreviewPlaceRepository()) -> some View {
        TabNavigationStack {
            PlaceView(placeId: placeId, placeRepository: repository, locate: { nil })
        }
        .environmentObject(AppState())
        .environmentObject(FavoritesStore())
    }

    /// Mango Tree's Englewood café with two more locations, for the scrolling
    /// row. The Denver café is preview-only; the seed has two Mango Tree places.
    private struct SeveralLocationsPlaceRepository: PlaceRepository {
        func fetchPlace(id _: String, lat _: Double?, lon _: Double?) async throws -> Components.Schemas.PlaceDetail {
            let englewood = PreviewDirectory.mangoTreeEnglewood
            let denver = Components.Schemas.PlaceSummary(
                id: "f2000001-cafe-0000-0000-0000000000ff", name: "Mango Tree Coffee", _type: .cafe,
                city: "Denver", state: "CO", operated_by: englewood.value1.operated_by, signals: []
            )
            var details = englewood.value2
            details.other_locations = [.init(value1: denver, value2: .init(distance_m: 4800))] + (details.other_locations ?? [])
            return .init(value1: englewood.value1, value2: details)
        }

        func confirmPlace(id: String) async throws -> Components.Schemas.Verification {
            try await PreviewPlaceRepository().confirmPlace(id: id)
        }
    }

    #Preview("South Pearl Street Market") {
        placePreview(PreviewDirectory.IDs.southPearl)
    }

    #Preview("Mango Tree Coffee Englewood") {
        placePreview(PreviewDirectory.IDs.mangoTreeEnglewood)
    }

    #Preview("Mango Tree Coffee Littleton") {
        placePreview(PreviewDirectory.IDs.mangoTreeLittleton)
    }

    #Preview("Several other locations") {
        placePreview(PreviewDirectory.IDs.mangoTreeEnglewood, repository: SeveralLocationsPlaceRepository())
    }
#endif
