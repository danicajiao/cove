//
//  ItemHeader.swift
//  Cove
//

import SwiftUI

/// The top of the item view, matching the Figma Item Header: the name with a
/// Verification Badge, the maker (a link to its page when it has one), the
/// category path, the price with an optional note, and the description.
///
/// `Price=Sale` shows the sale price in `brand/sage`; the regular price is in
/// `brand/accent`. The note is a Caption in `text/tertiary`, such as "On sale ·
/// was $20" or "at Mango Tree Coffee · Englewood, CO".
struct ItemHeader: View {
    let name: String
    /// The badge after the name; none when nil.
    var badge: VerificationBadge.Level?
    /// The maker's name, or "Other" when it's unknown.
    let business: String
    /// The maker's ID, which makes its name a link to the business view.
    var businessId: String?
    /// "Parent · Category", e.g. "Coffee · Whole Bean".
    var category: String?
    /// The price shown, e.g. "$18": the sale price when it's on sale.
    let price: String
    var isOnSale = false
    var priceNote: String?
    var description: String?

    var body: some View {
        VStack(alignment: .leading, spacing: Spacing.md) {
            VStack(alignment: .leading, spacing: 0) {
                title

                businessLine

                if let category {
                    Text(category)
                        .textStyle(.bodySM)
                        .foregroundStyle(Color.Colors.Text.tertiary)
                }
            }

            HStack(alignment: .firstTextBaseline, spacing: Spacing.sm) {
                Text(price)
                    .textStyle(.bodyLG)
                    .foregroundStyle(isOnSale ? Color.Colors.Brand.sage : Color.Colors.Brand.accent)
                if let priceNote {
                    Text(priceNote)
                        .textStyle(.caption)
                        .foregroundStyle(Color.Colors.Text.tertiary)
                        .lineLimit(1)
                }
            }

            if let description = description?.nilIfEmpty {
                Text(description)
                    .textStyle(.bodyMD)
                    .foregroundStyle(Color.Colors.Text.primary)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    /// The name, with the badge after its last word so it wraps with the text.
    private var title: some View {
        Group {
            if let badge {
                let badgeText = Text(Image(systemName: badge.symbol))
                    .font(.system(size: 20))
                    .foregroundStyle(badge.color)
                    .baselineOffset(-2)
                Text("\(Text(name).foregroundStyle(Color.Colors.Text.primary)) \(badgeText)")
                    .accessibilityLabel("\(name), \(badge.label)")
            } else {
                Text(name)
                    .foregroundStyle(Color.Colors.Text.primary)
            }
        }
        .textStyle(.headingLG)
        .fixedSize(horizontal: false, vertical: true)
    }

    @ViewBuilder
    private var businessLine: some View {
        let label = Text(business)
            .textStyle(.bodyMD)
            .foregroundStyle(Color.Colors.Text.tertiary)
        if let businessId {
            NavigationLink(value: Path.business(id: businessId)) {
                label
            }
            .buttonStyle(.plain)
        } else {
            label
        }
    }
}

#Preview {
    NavigationStack {
        VStack(spacing: Spacing.xxxl) {
            ItemHeader(
                name: "Mafafas, Mexico",
                badge: .businessVerified,
                business: "Mango Tree Coffee",
                businessId: "b1",
                category: "Coffee · Whole Bean",
                price: "$18",
                isOnSale: true,
                priceNote: "On sale · was $20",
                description: "Grown by smallholder farmers around Mafafas, a small town in Veracruz, Mexico, at about 1,350 meters. Roasted in Englewood."
            )
            ItemHeader(
                name: "Serena Lace Trim Cami",
                business: "Other",
                category: "Women's · Tops",
                price: "$39",
                priceNote: "at Garage Sale Vintage · Denver, CO"
            )
        }
        .padding(Spacing.xl)
    }
}
