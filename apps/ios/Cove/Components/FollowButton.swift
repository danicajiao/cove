//
//  FollowButton.swift
//  Cove
//

import SwiftUI

/// The Figma Follow Button: an outlined "Follow" pill that becomes a quieter
/// filled "Following" one. Large sits in the business and place headers.
///
/// Following isn't wired to the API yet (danicajiao/cove#491): a tap only
/// switches the look, and the page forgets it when it closes.
struct FollowButton: View {
    enum Size {
        case large
        case small
    }

    var size: Size = .large

    @State private var isFollowing = false

    var body: some View {
        Button {
            isFollowing.toggle()
        } label: {
            Text(isFollowing ? "Following" : "Follow")
                .textStyle(size == .large ? .bodySMBold : .caption)
                .foregroundStyle(Color.Colors.Text.primary)
                .padding(.vertical, size == .large ? Spacing.sm : Spacing.xs)
                .padding(.horizontal, size == .large ? Spacing.xl : Spacing.sm)
                .background {
                    if isFollowing {
                        Capsule().fill(Color.Colors.Fills.quinary)
                    } else {
                        Capsule().strokeBorder(Color.Colors.Strokes.primary, lineWidth: 1)
                    }
                }
                .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(isFollowing ? .isSelected : [])
    }
}

#Preview {
    VStack(spacing: Spacing.lg) {
        FollowButton()
        FollowButton(size: .small)
    }
    .padding()
}
