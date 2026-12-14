//
//  ShareButton.swift
//  Cove
//

import SwiftUI

/// The 44 pt round share button for screen overlays, matching the Figma
/// Share Button - Large: a `square.and.arrow.up` glyph in `fills/primary` on a
/// `fills/inverse` circle with a `strokes/primary` border, like `BackButton`.
/// Opens the system share sheet with `text`.
struct ShareButton: View {
    let text: String

    var body: some View {
        ShareLink(item: text) {
            Circle()
                .fill(Color.Colors.Fills.inverse)
                .strokeBorder(Color.Colors.Strokes.primary, lineWidth: 1)
                .frame(width: 44, height: 44)
                .overlay {
                    Image(systemName: "square.and.arrow.up")
                        .resizable()
                        .scaledToFit()
                        .frame(width: 14, height: 18)
                        .foregroundStyle(Color.Colors.Fills.primary)
                        .offset(y: -1)
                }
        }
        .buttonStyle(.plain)
        .accessibilityLabel("Share")
    }
}

#Preview {
    ShareButton(text: "Mafafas, Mexico")
}
