//
//  DiscoveryItem.swift
//
//  Created by Daniel Cajiao on 6/8/26.
//

import Foundation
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

// MARK: - ImageVariants variant selection

extension Components.Schemas.ImageVariants {
    /// Picks the smallest variant whose pixel width meets or exceeds the target.
    ///
    /// Based on `docs/MEDIA_ARCHITECTURE.md § Picking variants on iOS`.
    ///
    /// - Parameters:
    ///   - size: Target render size in SwiftUI points.
    ///   - scale: Device pixel scale (defaults to the main screen scale).
    /// - Returns: A signed URL, or `nil` when no variant string is a valid URL.
    func url(forTargetPointSize size: CGFloat, scale: CGFloat = UITraitCollection.current.displayScale) -> URL? {
        let target = size * scale
        let candidate: String = switch target {
        case ..<300: thumb
        case ..<600: sm
        default: md
        }
        return URL(string: candidate)
    }
}
