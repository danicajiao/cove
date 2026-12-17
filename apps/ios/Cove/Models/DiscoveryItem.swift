//
//  DiscoveryItem.swift
//
//  Created by Daniel Cajiao on 6/8/26.
//

import Foundation
import SwiftUI
import UIKit

/// An item as the app shows it on a card, built from the gateway's `ItemSummary`.
///
/// Every list of items returns an `ItemSummary`, extended with context fields
/// where the list needs them (a discovery result's places, a favorite's date).
/// Those context fields stay on the response; this model holds only the summary.
struct DiscoveryItem: Identifiable, Hashable {
    /// Shown as the maker when it is unknown. The API leaves out the fallback
    /// business Other, since it has no page.
    static let otherMaker = "Other"

    let summary: Components.Schemas.ItemSummary

    var id: String {
        summary.id
    }

    var name: String {
        summary.name
    }

    var categoryId: String {
        summary.category_id
    }

    /// The maker, or `nil` for the fallback business "Other", which has no page.
    var business: Components.Schemas.BusinessRef? {
        summary.business
    }

    /// The "Made by" line: the maker's name, or "Other" when it is unknown.
    var madeBy: String {
        summary.business?.name ?? Self.otherMaker
    }

    /// `price_cents / 100`, or `0` when the API omits `price_cents`.
    var price: Float {
        Float(summary.price_cents ?? 0) / 100
    }

    /// The price while the item is on sale, in dollars; nil when it isn't.
    var salePrice: Float? {
        summary.sale_price_cents.map { Float($0) / 100 }
    }

    /// Signed imgproxy URLs for the primary photo; nil without one.
    var image: Components.Schemas.ImageVariants? {
        summary.image
    }
}

// MARK: - PlaceType labels

extension Components.Schemas.PlaceType {
    /// Display label, e.g. `dessert_shop` → "Dessert shop".
    var label: String {
        let words = rawValue.replacingOccurrences(of: "_", with: " ")
        return words.prefix(1).uppercased() + words.dropFirst()
    }
}

// MARK: - Image sizes and fit

/// Picks an image size for a slot. Every size keeps the image's shape and fits
/// a square box (200, 400, 800, 1600 and 3200 px), so the size a slot needs
/// depends on the image's shape and on whether it fills the slot or fits in
/// it. See `docs/MEDIA_ARCHITECTURE.md` § Picking variants on iOS.
enum ImageSizing {
    /// The long side, in pixels, an image of `width` × `height` needs to fill
    /// (`.fill`) or fit in (`.fit`) a slot of `slot` points. Without a known
    /// size, the slot's long side.
    static func longSide(for slot: CGSize, width: Int, height: Int, mode: ContentMode, scale: CGFloat) -> CGFloat {
        let target = CGSize(width: slot.width * scale, height: slot.height * scale)
        guard width > 0, height > 0 else { return max(target.width, target.height) }
        let imageWidth = CGFloat(width)
        let imageHeight = CGFloat(height)
        let ratio = mode == .fill
            ? max(target.width / imageWidth, target.height / imageHeight)
            : min(target.width / imageWidth, target.height / imageHeight)
        return ratio * max(imageWidth, imageHeight)
    }

    /// The first size whose box is at least `longSide` pixels, or the largest.
    static func pick(_ sizes: [(box: CGFloat, url: String)], longSide: CGFloat) -> URL? {
        let chosen = sizes.first { $0.box >= longSide } ?? sizes.last
        return chosen.flatMap { URL(string: $0.url) }
    }
}

extension Components.Schemas.ImageVariants {
    /// How to draw the image in a slot of another shape: the whole image for
    /// `contain` (logos and cutouts), filling the slot for `cover` (photos).
    var contentMode: ContentMode {
        fit == .contain ? .fit : .fill
    }

    /// The smallest size that covers a slot of `slot` points drawn with `mode`,
    /// which defaults to the image's own `contentMode`.
    func url(
        forSlot slot: CGSize,
        mode: ContentMode? = nil,
        scale: CGFloat = UITraitCollection.current.displayScale
    ) -> URL? {
        let longSide = ImageSizing.longSide(for: slot, width: width, height: height, mode: mode ?? contentMode, scale: scale)
        return ImageSizing.pick([(200, thumb), (400, sm), (800, md), (1600, lg)], longSide: longSide)
    }
}
