//
//  VerificationScroll.swift
//  Cove
//

import SwiftUI

/// Scrolling a business, place or item page to its Verification block, which
/// tapping the badge in the header does (Figma Verification Badge: "Tapping it
/// scrolls to Verification in More details").
///
/// The page's scroll view adopts `scrollsToVerification(room:)`, the block
/// adopts `verificationScrollTarget()`, and `BadgedTitle` makes its badge a
/// button when the action is in the environment.
enum VerificationScroll {
    /// The id the block is scrolled to.
    static let id = "verification"

    /// The room the floating top bar (back button, 44 pt) takes, with a gap
    /// under it, so the "Verification" heading isn't covered after the scroll.
    static let roomBelowTopBar: CGFloat = 44 + Spacing.lg
}

/// Scrolls the page to its Verification block.
struct ScrollToVerificationAction {
    fileprivate let action: () -> Void

    func callAsFunction() {
        action()
    }
}

extension EnvironmentValues {
    /// Set by `scrollsToVerification(room:)`; nil outside a page that has one.
    @Entry var scrollToVerification: ScrollToVerificationAction?
    /// How far above the block the scroll stops.
    @Entry fileprivate var verificationScrollRoom: CGFloat = 0
}

extension View {
    /// Lets the badge in this scroll view's title scroll it to the
    /// Verification block, stopping `room` above the block's top.
    func scrollsToVerification(room: CGFloat) -> some View {
        ScrollViewReader { proxy in
            environment(\.scrollToVerification, ScrollToVerificationAction {
                withAnimation {
                    proxy.scrollTo(VerificationScroll.id, anchor: .top)
                }
            })
            .environment(\.verificationScrollRoom, room)
        }
    }

    /// Marks this view as the Verification block the badge scrolls to.
    func verificationScrollTarget() -> some View {
        modifier(VerificationScrollTarget())
    }
}

/// An empty view, as tall as the room, that ends at the block's top and
/// carries the scroll id, so scrolling it to the top leaves that room above.
/// The block moves up by as much, so the page's layout doesn't change.
private struct VerificationScrollTarget: ViewModifier {
    @Environment(\.verificationScrollRoom) private var room

    func body(content: Content) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            Color.clear
                .frame(height: room)
                .id(VerificationScroll.id)
                .accessibilityHidden(true)
            content
        }
        .padding(.top, -room)
    }
}
