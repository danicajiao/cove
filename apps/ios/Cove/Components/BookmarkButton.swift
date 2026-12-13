//
//  BookmarkButton.swift
//  Cove
//

import SwiftUI

/// The 26pt round bookmark toggle on place cards, matching the Figma
/// Bookmark Button - Small (`Variant=Default`): a `bookmark` glyph in
/// `fills/primary` on a `fills/inverse` circle.
///
/// It will save a place to a visit list (#479). Until then it's drawn
/// with an empty action, so tapping it does nothing.
struct BookmarkButton: View {
    var action: () -> Void = {}

    var body: some View {
        Button(action: action) {
            Image(systemName: "bookmark")
                .resizable()
                .scaledToFit()
                .frame(width: 8, height: 13)
                .foregroundStyle(Color.Colors.Fills.primary)
                .frame(width: 26, height: 26)
                .background(Color.Colors.Fills.inverse, in: Circle())
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel("Save")
    }
}

#Preview {
    BookmarkButton()
        .padding()
        .background(Color.Colors.Fills.senary)
}
