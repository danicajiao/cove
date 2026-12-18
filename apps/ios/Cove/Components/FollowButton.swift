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
///
/// Inside a card that VoiceOver reads as one button, the button can't be
/// reached on its own: give the card `followAccessibilityAction(_:)` too.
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
            toggleFollow(target, store: followStore, appState: appState)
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

/// Adds a Follow (or Unfollow) action for VoiceOver, and reads "Following"
/// when followed. For a card whose Follow button VoiceOver can't reach
/// because it reads the whole card as one button.
private struct FollowAccessibilityAction: ViewModifier {
    let target: FollowTarget

    @EnvironmentObject private var followStore: FollowStore
    @EnvironmentObject private var appState: AppState

    func body(content: Content) -> some View {
        let isFollowing = followStore.isFollowing(target)
        content
            .accessibilityValue(isFollowing ? "Following" : "")
            .accessibilityAction(named: isFollowing ? "Unfollow" : "Follow") {
                guard !followStore.isPending(target) else { return }
                toggleFollow(target, store: followStore, appState: appState)
            }
    }
}

extension View {
    /// Lets VoiceOver follow `target` from this view; see `FollowAccessibilityAction`.
    func followAccessibilityAction(_ target: FollowTarget) -> some View {
        modifier(FollowAccessibilityAction(target: target))
    }
}

/// Follows or unfollows `target`. A guest is asked to sign up first, and the
/// follow is made once they have an account.
@MainActor
private func toggleFollow(_ target: FollowTarget, store: FollowStore, appState: AppState) {
    if appState.authState == .guest {
        appState.requireAccount(.follow) { [store, target] in
            await store.follow(target)
        }
    } else {
        Task { await store.toggle(target) }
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
