//
//  PlaceView.swift
//  Cove
//

import SwiftUI

/// A place's page: who runs it, its vendors (for a market), the items
/// available there, and its website and address. Matches the Figma Place
/// View (South Pearl Street Market).
struct PlaceView: View {
    @StateObject private var viewModel: PlaceViewModel

    init(placeId: String, placeRepository: PlaceRepository = CoveAPIPlaceRepository()) {
        _viewModel = StateObject(wrappedValue: PlaceViewModel(placeId: placeId, placeRepository: placeRepository))
    }

    var body: some View {
        Group {
            if let place = viewModel.place {
                PlaceContent(place: place, items: viewModel.items)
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

    /// "Available here" shows up to four items; "See all" appears when there are more.
    private static let itemLimit = 4

    private let columns = Array(repeating: GridItem(.flexible(), spacing: Spacing.md), count: 2)

    var body: some View {
        DetailScreen(coverSymbol: PlaceTypeSymbol.name(for: place._type.rawValue)) {
            PlaceHeader(place: place)

            if !place.vendors.isEmpty {
                SectionRule()
                vendors
            }

            if !items.isEmpty {
                SectionRule()
                availableHere
            }

            if !detailRows.isEmpty {
                SectionRule()
                MoreDetailsSection(rows: detailRows)
            }
        }
    }

    // MARK: - Vendors

    private var vendors: some View {
        VStack(spacing: Spacing.lg) {
            SectionHeader(title: "Vendors")
                .padding(.horizontal, Spacing.xl)

            ScrollView(.horizontal, showsIndicators: false) {
                HStack(alignment: .top, spacing: Spacing.md) {
                    ForEach(place.vendors, id: \.id) { vendor in
                        VendorCard(vendor: vendor)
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
                    ItemCard(item: item)
                }
            }
        }
        .padding(.horizontal, Spacing.xl)
    }

    // MARK: - More details

    private var detailRows: [MoreDetailsSection.Row] {
        var rows: [MoreDetailsSection.Row] = []
        if let website = MoreDetailsSection.Row.website(place.website_url) {
            rows.append(website)
        }
        if let address = fullAddress {
            rows.append(.init(label: "Address", value: address))
        }
        return rows
    }

    /// The street address followed by the city and state, e.g.
    /// "S Pearl St, Denver, CO".
    private var fullAddress: String? {
        [place.address, place.city, place.state].compactMap { $0?.nilIfEmpty }.joined(separator: ", ").nilIfEmpty
    }
}

/// Top of the place page (Figma Place Header): name, type and area, "Run by"
/// the operator, description and up to three of the operator's signals.
private struct PlaceHeader: View {
    let place: Components.Schemas.PlaceDetail

    private var meta: String {
        let typeLabel = DiscoveryItem.Place(id: place.id, name: place.name, type: place._type.rawValue).typeLabel
        let area = [place.city, place.state].compactMap(\.self).joined(separator: ", ").nilIfEmpty
        return [typeLabel, area].compactMap(\.self).joined(separator: " · ")
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Spacing.md) {
            Text(place.name)
                .textStyle(.headingXL)
                .foregroundStyle(Color.Colors.Text.primary)
                .frame(maxWidth: .infinity, alignment: .leading)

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
    #Preview("South Pearl Street Market") {
        TabNavigationStack {
            PlaceView(placeId: PreviewDirectory.IDs.southPearl, placeRepository: PreviewPlaceRepository())
        }
        .environmentObject(AppState())
        .environmentObject(FavoritesStore())
    }
#endif
