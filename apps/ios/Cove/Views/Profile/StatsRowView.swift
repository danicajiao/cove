//
//  StatsRowView.swift
//  Cove
//
//  Created by Daniel Cajiao on 3/15/26.
//

import SwiftUI

struct StatsRowView: View {
    var orders: Int = 0
    var followers: Int = 0
    var following: Int = 0

    var body: some View {
        HStack(spacing: Spacing.md) {
            StatBox(count: orders, label: "Orders")
            StatBox(count: followers, label: "Followers")
            StatBox(count: following, label: "Following")
        }
    }
}

private struct StatBox: View {
    let count: Int
    let label: String

    var body: some View {
        VStack(spacing: 0) {
            Text("\(count)")
                .textStyle(.bodyLG)
                .foregroundStyle(Color.Colors.Text.primary)

            Text(label)
                .textStyle(.caption)
                .foregroundStyle(Color.Colors.Text.tertiary)
        }
        .padding(Spacing.md)
        .frame(width: 88)
        .background(Color.Colors.Fills.inverse, in: RoundedRectangle(cornerRadius: Radius.lg))
        .overlay {
            RoundedRectangle(cornerRadius: Radius.lg)
                .strokeBorder(Color.Colors.Strokes.primary, lineWidth: 1)
        }
    }
}

struct StatsRowView_Previews: PreviewProvider {
    static var previews: some View {
        StatsRowView(orders: 0, followers: 0, following: 0)
            .padding(.horizontal, Spacing.xl)
            .background(Color.Colors.Backgrounds.primary)
    }
}
