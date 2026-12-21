//
//  ItemCard.swift
//
//  Created by Daniel Cajiao on 3/6/22.
//

import SwiftUI

/// An item, matching the Figma Item card: photo, name, the maker (or
/// "Other"), and the price or sale price. Opens the item view.
struct ItemCard: View {
    let item: DiscoveryItem
    /// The place whose page lists this card, so the item view opens in the
    /// place layout. `nil` everywhere else.
    var fromPlaceId: String?

    @State private var uiImage: UIImage?
    /// True once loading finished without a photo: the item has none, or it failed to load.
    @State private var hasNoImage = false

    /// The photo slot, which is about square: 171 to 175 pt wide.
    private static let photoSlot = CGSize(width: 175, height: 175)

    var body: some View {
        ZStack(alignment: .topTrailing) {
            NavigationLink(value: Path.item(id: item.id, fromPlaceId: fromPlaceId)) {
                cardContent
            }
            .buttonStyle(PlainButtonStyle())

            LikeButton(itemId: item.id, categoryId: item.categoryId)
                .padding(Spacing.sm)
        }
    }

    private var cardContent: some View {
        VStack(spacing: 0) {
            if let uiImage {
                // Over `fills/image`, a photo fills its slot and a cutout is shown
                // whole, as the image's fit says; the colour shows around it.
                Color.Colors.Fills.image
                    .overlay {
                        Image(uiImage: uiImage)
                            .resizable()
                            .aspectRatio(contentMode: item.image?.contentMode ?? .fill)
                    }
                    .clipped()
                    .frame(maxHeight: .infinity)
            } else if hasNoImage || item.image == nil {
                ItemImagePlaceholder()
                    .frame(maxHeight: .infinity)
            } else {
                ProgressView()
                    .frame(maxHeight: .infinity)
                    .task {
                        await fetchImage()
                        if uiImage == nil, !Task.isCancelled { hasNoImage = true }
                    }
            }

            VStack(spacing: Spacing.sm) {
                VStack(spacing: 0) {
                    Text(item.name)
                        .textStyle(.headingXS)
                        .foregroundStyle(Color.Colors.Text.primary)
                        .lineLimit(1)
                        .truncationMode(.tail)
                        .frame(maxWidth: .infinity, alignment: .leading)

                    Text(item.madeBy)
                        .textStyle(.caption)
                        .foregroundStyle(Color.Colors.Text.tertiary)
                        .lineLimit(1)
                        .truncationMode(.tail)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }

                priceRow
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
            .padding(Spacing.sm)
            .background(.white)
        }
        .frame(maxWidth: .infinity) // Take up the full width of the column
        .frame(minWidth: 171)
        .frame(height: 239)
        .background(Color.Colors.Fills.image)
        .clipShape(RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
        .customShadow()
    }

    /// The price, or on sale the regular price struck through in
    /// `text/quaternary` next to the sale price in `brand/sage`, as in the
    /// Figma Item `On Sale=Yes`.
    @ViewBuilder
    private var priceRow: some View {
        let price = item.price
        if let salePrice = item.salePrice {
            HStack(spacing: Spacing.sm) {
                Text("$\(Int(price))")
                    .strikethrough()
                    .foregroundStyle(Color.Colors.Text.quaternary)
                Text("$\(Int(salePrice))")
                    .foregroundStyle(Color.Colors.Brand.sage)
            }
            .textStyle(.bodySMBold)
            .lineLimit(1)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel("On sale, $\(Int(salePrice)), was $\(Int(price))")
        } else {
            Text("$\(Int(price))")
                .textStyle(.bodySMBold)
                .foregroundStyle(Color.Colors.Text.primary)
                .lineLimit(1)
                .truncationMode(.tail)
        }
    }

    private func fetchImage() async {
        guard let url = item.image?.url(forSlot: Self.photoSlot) else { return }
        await loadImage(from: url)
    }

    private func loadImage(from url: URL) async {
        do {
            let (data, _) = try await URLSession.shared.data(from: url)
            if let image = UIImage(data: data) {
                uiImage = image
            }
        } catch {
            print("Error loading image: \(error.localizedDescription)")
        }
    }
}

#Preview {
    let item = DiscoveryItem(summary: .init(
        id: "12345aaa",
        name: "Southern Weather Blend",
        category_id: "",
        business: .init(id: "b1", name: "Onyx Coffee Lab"),
        price_cents: 2300
    ))
    let onSale = DiscoveryItem(summary: .init(
        id: "12345bbb",
        name: "Southern Weather Blend",
        category_id: "",
        price_cents: 2300,
        sale_price_cents: 1800
    ))

    return HStack(spacing: Spacing.md) {
        ItemCard(item: onSale)
        ItemCard(item: item)
    }
    .padding()
}
