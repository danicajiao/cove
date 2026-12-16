//
//  VerificationBadge.swift
//  Cove
//

import SwiftUI

/// The icon after the name in business, place and item headers and in the
/// Verification Section, matching the Figma Verification Badge: the level's
/// symbol fitted to a 24×20 slot. The people symbol fills its width (Figma's
/// 24×16 vector); the seals are 20×20, centered.
struct VerificationBadge: View {
    enum Level {
        /// Added by a Cove member (gray people).
        case communityAdded
        /// Confirmed by people (green seal outline).
        case communityVerified
        /// Confirmed by the business (filled accent seal).
        case businessVerified

        var label: String {
            switch self {
            case .communityAdded: "Community added"
            case .communityVerified: "Community verified"
            case .businessVerified: "Business verified"
            }
        }

        var symbol: String {
            switch self {
            case .communityAdded: "person.2"
            case .communityVerified: "checkmark.seal"
            case .businessVerified: "checkmark.seal.fill"
            }
        }

        var color: Color {
            switch self {
            case .communityAdded: Color.Colors.Fills.tertiary
            case .communityVerified: Color.Colors.Support.Success.fg
            case .businessVerified: Color.Colors.Brand.accent
            }
        }

        /// The level's name in the Verification Section.
        var labelColor: Color {
            switch self {
            case .communityAdded: Color.Colors.Text.tertiary
            case .communityVerified: Color.Colors.Support.Success.fg
            case .businessVerified: Color.Colors.Brand.accent
            }
        }
    }

    let level: Level

    var body: some View {
        Self.symbol(for: level)
            .foregroundStyle(level.color)
            .accessibilityLabel(level.label)
    }

    /// The level's symbol fitted to the 24×20 slot, uncolored. `BadgedTitle`
    /// draws the same symbol into its inline image.
    static func symbol(for level: Level) -> some View {
        Image(systemName: level.symbol)
            .resizable()
            .scaledToFit()
            .frame(width: 24, height: 20)
    }
}

#Preview {
    HStack(spacing: Spacing.md) {
        VerificationBadge(level: .communityAdded)
        VerificationBadge(level: .communityVerified)
        VerificationBadge(level: .businessVerified)
    }
}
