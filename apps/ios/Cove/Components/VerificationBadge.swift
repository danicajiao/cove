//
//  VerificationBadge.swift
//  Cove
//

import SwiftUI

/// The icon after the name in business, place and item headers and in the
/// Verification Section, matching the Figma Verification Badge: a 24×20 slot
/// with the level's symbol.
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
        Image(systemName: level.symbol)
            .resizable()
            .scaledToFit()
            .frame(width: 20, height: 20)
            .foregroundStyle(level.color)
            .frame(width: 24, height: 20)
            .accessibilityLabel(level.label)
    }
}

#Preview {
    HStack(spacing: Spacing.md) {
        VerificationBadge(level: .communityAdded)
        VerificationBadge(level: .communityVerified)
        VerificationBadge(level: .businessVerified)
    }
}
