//
//  ItemImagePlaceholder.swift
//  Cove
//

import SwiftUI

/// Stands in for an item's photo when it has none, or when the photo fails to
/// load. Items can start without photos until the business or a user adds
/// one, so this is a normal state, not an error. Matches the place and
/// business covers: `fills/quinary` with a symbol in `fills/quaternary`.
struct ItemImagePlaceholder: View {
    var symbolSize: CGFloat = 40

    var body: some View {
        Color.Colors.Fills.quinary
            .overlay {
                Image(systemName: "photo")
                    .font(.system(size: symbolSize))
                    .foregroundStyle(Color.Colors.Fills.quaternary)
            }
            .accessibilityHidden(true)
    }
}

#Preview {
    VStack(spacing: Spacing.lg) {
        ItemImagePlaceholder()
            .frame(width: 171, height: 160)
        ItemImagePlaceholder(symbolSize: 56)
            .frame(height: 300)
    }
}
