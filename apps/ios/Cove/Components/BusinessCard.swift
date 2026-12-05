//
//  BusinessCard.swift
//  Cove
//

import SwiftUI

/// A business, matching the Figma Business Card: cover image, then the logo,
/// name and "Kind · City, ST", a short description and signal chips. Home's
/// "Businesses with purpose" row. Opens the business view.
///
/// Without a cover the slot is a `fills/quinary` placeholder, and without a
/// logo `BusinessLogo` shows the name's first letter. Follow waits for #491,
/// so it's left out.
struct BusinessCard: View {
    let id: String
    let name: String
    /// The business's label, e.g. "Roaster" or "Events".
    var kind: String?
    /// Where it's based, e.g. "Denver, CO".
    var location: String?
    var description: String?
    var signals: [Components.Schemas.Signal] = []
    var logo: Components.Schemas.ImageVariants?
    var cover: Components.Schemas.ImageVariants?

    private var subtitle: String? {
        [kind, location].compactMap(\.self).joined(separator: " · ").nilIfEmpty
    }

    var body: some View {
        NavigationLink(value: Path.business(id: id)) {
            VStack(alignment: .leading, spacing: 0) {
                coverImage
                    .frame(height: 140)
                    .frame(maxWidth: .infinity)
                    .clipped()

                VStack(alignment: .leading, spacing: Spacing.sm) {
                    HStack(spacing: Spacing.sm) {
                        BusinessLogo(name: name, logo: logo, size: .small)
                        VStack(alignment: .leading, spacing: 0) {
                            Text(name)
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
                    }

                    if let description, !description.isEmpty {
                        Text(description)
                            .textStyle(.bodySM)
                            .foregroundStyle(Color.Colors.Text.secondary)
                            .lineLimit(2)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }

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
        .buttonStyle(.plain)
    }

    /// The cover photo, or the placeholder when there's none or it fails to load.
    @ViewBuilder
    private var coverImage: some View {
        if let url = cover?.url(forTargetPointSize: 330) {
            AsyncImage(url: url) { phase in
                if let loaded = phase.image {
                    loaded
                        .resizable()
                        .scaledToFill()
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
    init(featured business: Components.Schemas.FeaturedBusiness) {
        self.init(
            id: business.id,
            name: business.name,
            kind: business.kind,
            location: [business.city, business.state].compactMap(\.self).joined(separator: ", ").nilIfEmpty,
            description: business.description,
            signals: business.signals,
            logo: business.logo,
            cover: business.cover
        )
    }
}

#Preview {
    NavigationStack {
        ScrollView(.horizontal) {
            HStack(spacing: Spacing.md) {
                BusinessCard(
                    id: "1", name: "Jarman and Co", kind: "Events", location: "Denver, CO",
                    description: "Denver events company that runs South Pearl Street Market.",
                    signals: [
                        .init(code: "colorado_grown", name: "Colorado-grown", weight: 2, status: .verified),
                        .init(code: "b_corp", name: "B Corp Certified", short_name: "B Corp", weight: 3, status: .verified)
                    ]
                )
                .frame(width: 330)
                BusinessCard(id: "2", name: "Onyx Coffee Lab", kind: "Roaster")
                    .frame(width: 330)
            }
            .padding()
        }
    }
}
