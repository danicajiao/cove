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
///
/// The header's badge and the Verification Section at the top of More
/// details show the business's verification level, with "Confirm details".
struct BusinessView: View {
    @StateObject private var viewModel: BusinessViewModel

    init(
        businessId: String,
        businessRepository: BusinessRepository = CoveAPIBusinessRepository(),
        locate: (@MainActor () async -> HomeLocation?)? = nil
    ) {
        _viewModel = StateObject(
            wrappedValue: BusinessViewModel(businessId: businessId, businessRepository: businessRepository, locate: locate)
        )
    }

    var body: some View {
        Group {
            if let business = viewModel.business {
                BusinessContent(business: business, viewModel: viewModel)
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
    @ObservedObject var viewModel: BusinessViewModel

    private var area: String? {
        business.value1.area
    }

    var body: some View {
        DetailScreen(cover: business.value1.cover, coverSymbol: "storefront") {
            BusinessHeader(business: business.value1, area: area, badge: viewModel.verification?.badgeLevel)

            if !business.value2.places.isEmpty {
                SectionRule()
                placeRow(title: "Their locations", places: business.value2.places.map {
                    PlaceCard(place: $0.value1, distanceM: $0.value2.distance_m)
                })
            }

            if !business.value2.sells_at.isEmpty {
                SectionRule()
                placeRow(title: "Also available at", places: business.value2.sells_at.map {
                    PlaceCard(place: $0.value1, distanceM: $0.value2.distance_m)
                })
            }

            if !detailRows.isEmpty || viewModel.verification != nil {
                SectionRule()
                MoreDetailsSection(
                    rows: detailRows,
                    leading: viewModel.verification.map { _ in
                        PageVerificationSection(page: .business(name: business.value1.name), viewModel: viewModel)
                    }
                )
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

    private var detailRows: [MoreDetailsRow] {
        var rows: [MoreDetailsRow] = []
        if let website = MoreDetailsRow.website(business.value2.website_url) {
            rows.append(website)
        }
        if let area {
            rows.append(.init(label: "Based in", value: area))
        }
        return rows
    }
}

/// Top of the business page (Figma Business Header): logo and Follow, name
/// with its Verification Badge, area, followers, description and up to three
/// signals.
private struct BusinessHeader: View {
    let business: Components.Schemas.BusinessSummary
    let area: String?
    /// The badge after the name; none when nil.
    var badge: VerificationBadge.Level?

    var body: some View {
        VStack(alignment: .leading, spacing: Spacing.md) {
            HStack {
                BusinessLogo(name: business.name, logo: business.logo)
                Spacer()
                FollowButton()
            }

            VStack(alignment: .leading, spacing: Spacing.xs) {
                BadgedTitle(name: business.name, style: .headingXL, badge: badge)

                if let area {
                    Text(area)
                        .textStyle(.bodySM)
                        .foregroundStyle(Color.Colors.Text.tertiary)
                }

                Text(FollowerCount.label(FollowerCount.mock(for: business.id)))
                    .textStyle(.caption)
                    .foregroundStyle(Color.Colors.Text.tertiary)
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
            BusinessView(businessId: PreviewDirectory.IDs.jarman, businessRepository: PreviewBusinessRepository(), locate: { nil })
        }
        .environmentObject(AppState())
    }

    #Preview("Mango Tree Coffee") {
        TabNavigationStack {
            BusinessView(businessId: PreviewDirectory.IDs.mangoTree, businessRepository: PreviewBusinessRepository(), locate: { nil })
        }
        .environmentObject(AppState())
    }

    #Preview("Bonfire Burritos") {
        TabNavigationStack {
            BusinessView(businessId: PreviewDirectory.IDs.bonfire, businessRepository: PreviewBusinessRepository(), locate: { nil })
        }
        .environmentObject(AppState())
    }
#endif
