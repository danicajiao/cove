//
//  RatingReviews.swift
//  Cove
//

import SwiftUI

/// The rating summary on the item view, matching the Figma Rating & Reviews:
/// the average score and stars, the review count with a chevron, and the
/// avatars of recent reviewers, on a `fills/senary` card.
///
/// Reviews are planned for v3. Until then it's drawn with mock values and its
/// button does nothing.
struct RatingReviews: View {
    var score = "4.6"
    var stars = 4
    var reviewCount = "98 reviews"
    var avatars = ["review-avatar-1", "review-avatar-2", "review-avatar-3", "review-avatar-4"]
    var action: () -> Void = {}

    var body: some View {
        Button(action: action) {
            HStack {
                VStack(alignment: .leading, spacing: Spacing.sm) {
                    HStack(spacing: Spacing.sm) {
                        Text(score)
                            .textStyle(.bodySMBold)
                            .foregroundStyle(Color.Colors.Text.primary)
                        Rating(rating: stars)
                    }
                    HStack(spacing: Spacing.xs) {
                        Text(reviewCount)
                            .textStyle(.caption)
                            .foregroundStyle(Color.Colors.Text.tertiary)
                        Image(systemName: "chevron.right")
                            .resizable()
                            .scaledToFit()
                            .frame(width: 4, height: 6)
                            .fontWeight(.bold)
                            .foregroundStyle(Color.Colors.Fills.tertiary)
                    }
                }

                Spacer(minLength: Spacing.md)

                HStack(spacing: -12) {
                    ForEach(avatars, id: \.self) { avatar in
                        Image(avatar)
                            .resizable()
                            .scaledToFill()
                            .frame(width: 33.5, height: 33.5)
                            .clipShape(Circle())
                    }
                }
                .accessibilityHidden(true)
            }
            .padding(Spacing.lg)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Color.Colors.Fills.senary, in: RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: Radius.lg, style: .continuous)
                    .strokeBorder(Color.Colors.Strokes.primary, lineWidth: 1)
            }
            .contentShape(RoundedRectangle(cornerRadius: Radius.lg, style: .continuous))
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Rated \(score) out of 5, \(reviewCount)")
        .accessibilityAddTraits(.isButton)
    }
}

#Preview {
    RatingReviews()
        .padding()
}
