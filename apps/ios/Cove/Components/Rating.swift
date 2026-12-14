//
//  Rating.swift
//  Cove
//
//  Created by Daniel Cajiao on 5/9/22.
//

import SwiftUI

/// Five stars filled up to `rating` (whole stars), matching the Figma Star
/// Rating: 16 pt stars 4 pt apart, `brand/amber` when filled and
/// `fills/quinary` when not.
struct Rating: View {
    let rating: Int
    var maximumRating = 5

    var body: some View {
        HStack(spacing: Spacing.xs) {
            ForEach(1 ... maximumRating, id: \.self) { number in
                Image(systemName: "star.fill")
                    .resizable()
                    .scaledToFit()
                    .frame(width: 16, height: 16)
                    .foregroundStyle(number > rating ? Color.Colors.Fills.quinary : Color.Colors.Brand.amber)
            }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(rating) out of \(maximumRating) stars")
    }
}

#Preview {
    VStack(spacing: Spacing.md) {
        Rating(rating: 4)
        Rating(rating: 2)
    }
}
