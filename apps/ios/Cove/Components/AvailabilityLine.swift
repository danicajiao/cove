//
//  AvailabilityLine.swift
//  Cove
//

import SwiftUI

/// The sighting line on a place card in an item's place list, matching the
/// Figma Availability Line: an icon, the status wording, a dot and a short
/// time ("Recently seen here · 2d ago"). The wording and color are fixed per
/// status; only the time changes. The time truncates first.
///
/// There's no availability data yet, so real places don't show it. See
/// `docs/ITEM_AVAILABILITY.md`.
struct AvailabilityLine: View {
    enum Status {
        /// Seen recently by people (green).
        case recent
        /// Seen by one person, or not for a while (gray).
        case stale
        /// Confirmed by the owner of a claimed place (orange).
        case verifiedByOwner
    }

    let status: Status
    /// Short form, such as "2d ago" or "5w ago".
    let time: String

    private var symbol: String {
        switch status {
        case .recent, .stale: "person.2"
        case .verifiedByOwner: "checkmark.seal.fill"
        }
    }

    private var wording: String {
        switch status {
        case .recent: "Recently seen here"
        case .stale: "Seen here"
        case .verifiedByOwner: "Verified by owner"
        }
    }

    private var color: Color {
        switch status {
        case .recent: Color.Colors.Support.Success.fg
        case .stale: Color.Colors.Text.tertiary
        case .verifiedByOwner: Color.Colors.Brand.accent
        }
    }

    var body: some View {
        HStack(spacing: Spacing.xs) {
            Image(systemName: symbol)
                .font(.system(size: 12))
                .accessibilityHidden(true)
            Text(wording)
                .fixedSize()
            Text("·")
                .fixedSize()
                .accessibilityHidden(true)
            Text(time)
                .truncationMode(.tail)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
        .textStyle(.caption)
        .lineLimit(1)
        .foregroundStyle(color)
        .accessibilityElement(children: .combine)
    }
}

#Preview {
    VStack(alignment: .leading, spacing: Spacing.md) {
        AvailabilityLine(status: .recent, time: "2d ago")
        AvailabilityLine(status: .stale, time: "2d ago")
        AvailabilityLine(status: .verifiedByOwner, time: "2d ago")
    }
    .padding()
}
