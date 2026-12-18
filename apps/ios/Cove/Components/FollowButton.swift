//
//  FollowButton.swift
//  Cove
//

import SwiftUI

/// The Figma Follow Button: an outlined "Follow" pill that becomes a quieter
/// filled "Following" one. Large sits in the business and place headers,
/// small on Business Cards.
///
/// The state comes from `FollowStore`, so following on one screen shows on all
/// of them. A guest's tap opens the sign-up sheet and follows once they have
/// an account.
struct FollowButton: View {
    enum Size {
        case large
        case small
    }

    let target: FollowTarget
    var size: Size = .large

    @EnvironmentObject private var followStore: FollowStore
    @EnvironmentObject private var appState: AppState

    private var isFollowing: Bool {
        followStore.isFollowing(target)
    }

    var body: some View {
        Button {
            if appState.authState == .guest {
                appState.requireAccount(.follow) { [followStore, target] in
                    await followStore.follow(target)
                }
            } else {
                Task { await followStore.toggle(target) }
            }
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
        .disabled(followStore.isPending(target))
        .accessibilityAddTraits(isFollowing ? .isSelected : [])
    }
}

#Preview {
    VStack(spacing: Spacing.lg) {
        FollowButton(target: .business(id: "1"))
        FollowButton(target: .place(id: "2"), size: .small)
    }
    .padding()
    .environmentObject(AppState())
    .environmentObject(FollowStore())
}
