//
//  BusinessCard.swift
//  Cove
//

import SwiftUI

/// A business, matching the Figma Business Card: cover image, then the logo,
/// name and "Kind · City, ST", a short description and signal chips. Home's
/// "Businesses with purpose" row and a place view's Vendors row. Opens the
/// business view.
///
/// A vendor passes its schedule and note at the place as `detail`, which
/// takes the description's slot.
///
/// Without a cover the slot is a `fills/quinary` placeholder, and without a
/// logo `BusinessLogo` shows the name's first letter. A small Follow button
/// sits at the end of the logo row; VoiceOver offers it as an action on the
/// card.
struct BusinessCard: View {
    let business: Components.Schemas.BusinessSummary
    /// Shown in place of the description, e.g. a vendor's "Sundays · Booth 12".
    var detail: String?

    private var subtitle: String? {
        [business.kind, business.area].compactMap(\.self).joined(separator: " · ").nilIfEmpty
    }

    private var bodyText: String? {
        detail ?? business.description?.nilIfEmpty
    }

    var body: some View {
        NavigationLink(value: Path.business(id: business.id)) {
            VStack(alignment: .leading, spacing: 0) {
                coverImage
                    .frame(height: 140)
                    .frame(maxWidth: .infinity)
                    .clipped()

                VStack(alignment: .leading, spacing: Spacing.sm) {
                    HStack(spacing: Spacing.sm) {
                        BusinessLogo(name: business.name, logo: business.logo, size: .small)
                        VStack(alignment: .leading, spacing: 0) {
                            Text(business.name)
                                .textStyle(.headingSM)
                                .foregroundStyle(Color.Colors.Text.primary)
                                .lineLimit(1)
                            if let subtitle {
                                Text(subtitle)
                                    .textStyle(.caption)
                                    .foregroundStyle(Color.Colors.Text.tertiary)
                                    .lineLimit(1)
                            }
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)

                        FollowButton(target: .business(id: business.id), size: .small)
                    }

                    if let bodyText {
                        Text(bodyText)
                            .textStyle(.bodySM)
                            .foregroundStyle(Color.Colors.Text.secondary)
                            .lineLimit(2)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }

                    if !business.signals.isEmpty {
                        SignalChipRow(signals: business.signals, limit: 2, wraps: false)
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
        .buttonStyle(.plain)
        // VoiceOver reads the card as one button, so the Follow button in it
        // is offered as an action on the card.
        .followAccessibilityAction(.business(id: business.id))
    }

    /// The cover photo, or the placeholder when there's none or it fails to load.
    @ViewBuilder
    private var coverImage: some View {
        if let cover = business.cover, let url = cover.url(forSlot: CGSize(width: 330, height: 140)) {
            AsyncImage(url: url) { phase in
                if let loaded = phase.image {
                    loaded
                        .resizable()
                        .aspectRatio(contentMode: cover.contentMode)
                } else {
                    ItemImagePlaceholder()
                }
            }
            .accessibilityHidden(true)
        } else {
            ItemImagePlaceholder()
        }
    }
}

extension BusinessCard {
    /// A business from `GET /businesses` (Home's "Businesses with purpose").
    init(featured: Components.Schemas.FeaturedBusiness) {
        self.init(business: featured.value1)
    }

    /// A vendor in a place view's Vendors row, with its schedule and note there.
    init(vendor: Components.Schemas.PlaceVendor) {
        self.init(
            business: vendor.value1,
            detail: [vendor.value2.schedule, vendor.value2.note].compactMap { $0?.nilIfEmpty }.joined(separator: " · ").nilIfEmpty
        )
    }
}

extension Components.Schemas.BusinessSummary {
    /// "City, ST", or nil when the business has neither.
    var area: String? {
        [city, state].compactMap { $0?.nilIfEmpty }.joined(separator: ", ").nilIfEmpty
    }
}

#Preview {
    NavigationStack {
        ScrollView(.horizontal) {
            HStack(spacing: Spacing.md) {
                BusinessCard(business: .init(
                    id: "1", name: "Jarman and Co", _type: .organization, kind: "Events", tier: .verified_business,
                    city: "Denver", state: "CO",
                    description: "Denver events company that runs South Pearl Street Market.",
                    signals: [
                        .init(code: "colorado_grown", name: "Colorado-grown", weight: 2, status: .verified),
                        .init(code: "b_corp", name: "B Corp Certified", short_name: "B Corp", weight: 3, status: .verified)
                    ]
                ))
                .frame(width: 330)
                BusinessCard(
                    business: .init(id: "2", name: "Onyx Coffee Lab", _type: .organization, kind: "Roaster", tier: .individual_lister, signals: []),
                    detail: "Sundays · Booth 12"
                )
                .frame(width: 330)
            }
            .padding()
        }
    }
    .environmentObject(AppState())
    .environmentObject(FollowStore())
}
