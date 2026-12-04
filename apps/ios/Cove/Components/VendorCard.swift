//
//  VendorCard.swift
//  Cove
//

import SwiftUI

/// A market vendor in the place view's Vendors row. Matches the Figma
/// Business Card: logo, name and area, then a detail line and signal chips.
/// Opens the vendor's business view.
///
/// The API has no cover photo, business type or description for a vendor
/// yet, so the card leaves out the cover and shows the vendor's schedule and
/// note at the place in the description slot.
struct VendorCard: View {
    let vendor: Components.Schemas.PlaceVendor

    static let width: CGFloat = 330

    private var area: String? {
        [vendor.city, vendor.state].compactMap(\.self).joined(separator: ", ").nilIfEmpty
    }

    /// When and where the vendor sells here, e.g. "Sundays · Booth 12".
    private var detail: String? {
        [vendor.schedule, vendor.note].compactMap(\.self).joined(separator: " · ").nilIfEmpty
    }

    var body: some View {
        NavigationLink(value: Path.business(id: vendor.id)) {
            VStack(alignment: .leading, spacing: Spacing.sm) {
                HStack(spacing: Spacing.sm) {
                    BusinessLogo(name: vendor.name, logo: vendor.logo, size: .small)

                    VStack(alignment: .leading, spacing: 0) {
                        Text(vendor.name)
                            .textStyle(.headingSM)
                            .foregroundStyle(Color.Colors.Text.primary)
                            .lineLimit(1)
                        if let area {
                            Text(area)
                                .textStyle(.caption)
                                .foregroundStyle(Color.Colors.Text.tertiary)
                                .lineLimit(1)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }

                if let detail {
                    Text(detail)
                        .textStyle(.bodySM)
                        .foregroundStyle(Color.Colors.Text.secondary)
                        .lineLimit(2)
                }

                if !vendor.signals.isEmpty {
                    SignalChipRow(signals: vendor.signals, wraps: false)
                }
            }
            .padding(Spacing.md)
            .frame(width: Self.width, alignment: .leading)
            .background(Color.Colors.Fills.inverse, in: RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
            .customShadow()
        }
        .buttonStyle(.plain)
    }
}

extension String {
    /// `nil` when the string is empty, so optional chains can drop empty labels.
    var nilIfEmpty: String? {
        isEmpty ? nil : self
    }
}

#if DEBUG
    #Preview {
        NavigationStack {
            VStack(spacing: Spacing.md) {
                ForEach(PreviewDirectory.southPearl.vendors, id: \.id) { vendor in
                    VendorCard(vendor: vendor)
                }
            }
            .padding()
        }
    }
#endif
