//
//  FollowerCountLabel.swift
//  Cove
//

import SwiftUI

/// "1.6k followers" under a business or place name. Starts from the page's
/// `follower_count` and moves by one when someone follows or unfollows it in
/// the app, on this page or anywhere else, so it agrees with the Follow button.
struct FollowerCountLabel: View {
    let target: FollowTarget
    /// The count the page loaded with.
    let count: Int

    @EnvironmentObject private var followStore: FollowStore
    /// `FollowStore.countChange(for:)` when `count` was read.
    @State private var changeAtLoad: Int?

    private var shown: Int {
        max(0, count + followStore.countChange(for: target) - (changeAtLoad ?? followStore.countChange(for: target)))
    }

    var body: some View {
        Text(FollowerCount.label(shown))
            .textStyle(.caption)
            .foregroundStyle(Color.Colors.Text.tertiary)
            .onAppear {
                if changeAtLoad == nil { changeAtLoad = followStore.countChange(for: target) }
            }
            .onChange(of: count) {
                changeAtLoad = followStore.countChange(for: target)
            }
    }
}

#Preview {
    VStack(alignment: .leading, spacing: Spacing.md) {
        FollowerCountLabel(target: .business(id: "1"), count: 1342)
        HStack {
            FollowerCountLabel(target: .place(id: "2"), count: 0)
            FollowButton(target: .place(id: "2"), size: .small)
        }
    }
    .padding()
    .environmentObject(AppState())
    .environmentObject(FollowStore())
}
