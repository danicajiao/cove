//
//  BusinessView.swift
//  Cove
//

import SwiftUI

/// A business's page: the places it runs ("Their locations"), the places
/// where it sells as a vendor ("Also available at"), and its website and
/// home city. Matches the Figma Business View (Jarman and Co), and the
/// "Also available at" section of the Mango Tree Coffee and Bonfire Burritos
/// business views.
///
/// `GET /businesses/{id}` returns no items, so the item sections ("From
/// {business}") aren't shown: a business that only runs places, like Jarman
/// and Co, shows its locations and More details.
struct BusinessView: View {
    @StateObject private var viewModel: BusinessViewModel

    init(businessId: String, businessRepository: BusinessRepository = CoveAPIBusinessRepository()) {
        _viewModel = StateObject(
            wrappedValue: BusinessViewModel(businessId: businessId, businessRepository: businessRepository)
        )
    }

    var body: some View {
        Group {
            if let business = viewModel.business {
                BusinessContent(business: business)
            } else {
                DetailLoadState(isLoading: viewModel.isLoading || viewModel.errorMessage == nil, errorMessage: viewModel.errorMessage) {
                    await viewModel.fetchBusiness(forceRefresh: true)
                }
            }
        }
        .task { await viewModel.fetchBusiness() }
    }
}

private struct BusinessContent: View {
    let business: Components.Schemas.BusinessDetail

    private var area: String? {
        [business.city, business.state].compactMap { $0?.nilIfEmpty }.joined(separator: ", ").nilIfEmpty
    }

    var body: some View {
        DetailScreen(coverSymbol: "storefront") {
            BusinessHeader(business: business, area: area)

            if !business.places.isEmpty {
                SectionRule()
                placeRow(title: "Their locations", places: business.places.map {
                    PlaceCard(id: $0.id, name: $0.name, type: $0._type)
                })
            }

            if !business.sells_at.isEmpty {
                SectionRule()
                placeRow(title: "Also available at", places: business.sells_at.map {
                    PlaceCard(id: $0.id, name: $0.name, type: $0._type, detail: $0.schedule?.nilIfEmpty)
                })
            }

            if !detailRows.isEmpty {
                SectionRule()
                MoreDetailsSection(rows: detailRows)
            }
        }
    }

    /// A section of place cards. One place fills the width; more scroll
    /// sideways, each as wide as the section.
    private func placeRow(title: String, places: [PlaceCard]) -> some View {
        VStack(spacing: Spacing.lg) {
            SectionHeader(title: title, navigationText: "Map")
                .padding(.horizontal, Spacing.xl)

            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: Spacing.md) {
                    ForEach(Array(places.enumerated()), id: \.offset) { _, card in
                        card.containerRelativeFrame(.horizontal) { width, _ in
                            width - Spacing.xl * 2
                        }
                    }
                }
                .padding(.horizontal, Spacing.xl)
            }
            .scrollClipDisabled()
            .scrollDisabled(places.count < 2)
        }
    }

    private var detailRows: [MoreDetailsSection.Row] {
        var rows: [MoreDetailsSection.Row] = []
        if let website = MoreDetailsSection.Row.website(business.website_url) {
            rows.append(website)
        }
        if let area {
            rows.append(.init(label: "Based in", value: area))
        }
        return rows
    }
}

/// Top of the business page (Figma Business Header): logo, name, area,
/// description and up to three signals.
private struct BusinessHeader: View {
    let business: Components.Schemas.BusinessDetail
    let area: String?

    var body: some View {
        VStack(alignment: .leading, spacing: Spacing.md) {
            BusinessLogo(name: business.name)

            VStack(alignment: .leading, spacing: Spacing.xs) {
                Text(business.name)
                    .textStyle(.headingXL)
                    .foregroundStyle(Color.Colors.Text.primary)
                    .frame(maxWidth: .infinity, alignment: .leading)

                if let area {
                    Text(area)
                        .textStyle(.bodySM)
                        .foregroundStyle(Color.Colors.Text.tertiary)
                }
            }

            if let description = business.description?.nilIfEmpty {
                Text(description)
                    .textStyle(.bodyMD)
                    .foregroundStyle(Color.Colors.Text.secondary)
                    .fixedSize(horizontal: false, vertical: true)
            }

            if !business.signals.isEmpty {
                SignalChipRow(signals: business.signals)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, Spacing.xl)
    }
}

#if DEBUG
    #Preview("Jarman and Co") {
        TabNavigationStack {
            BusinessView(businessId: PreviewDirectory.IDs.jarman, businessRepository: PreviewBusinessRepository())
        }
    }

    #Preview("Mango Tree Coffee") {
        TabNavigationStack {
            BusinessView(businessId: PreviewDirectory.IDs.mangoTree, businessRepository: PreviewBusinessRepository())
        }
    }
#endif
