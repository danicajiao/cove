//
//  SignalChip.swift
//  Cove
//

import SwiftUI

/// A trust signal pill, such as "Colorado-grown". Matches the Signal chips in
/// the Figma Place Header, Business Header, Place Card and Business Card.
/// `SignalChipRow` shows a signal's short label when it has one.
struct SignalChip: View {
    let name: String

    var body: some View {
        Text(name)
            .textStyle(.caption)
            .foregroundStyle(Color.Colors.Support.Success.fg)
            .lineLimit(1)
            .padding(.horizontal, Spacing.sm)
            .padding(.vertical, Spacing.xs)
            .background(Color.Colors.Support.Success.surface, in: Capsule())
    }
}

/// Up to `limit` signal chips. Headers wrap them onto more lines (`wraps`);
/// cards keep a single row.
struct SignalChipRow: View {
    let signals: [Components.Schemas.Signal]
    var limit = 3
    var wraps = true

    private var shown: [Components.Schemas.Signal] {
        Array(signals.prefix(limit))
    }

    var body: some View {
        if wraps {
            FlowLayout(spacing: Spacing.xs) {
                chips
            }
        } else {
            HStack(spacing: Spacing.xs) {
                chips
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .clipped()
        }
    }

    private var chips: some View {
        ForEach(shown, id: \.code) { signal in
            SignalChip(name: signal.short_name ?? signal.name)
        }
    }
}

/// Lays subviews out left to right, wrapping onto a new line when a row is full.
struct FlowLayout: Layout {
    var spacing: CGFloat

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache _: inout ()) -> CGSize {
        let rows = rows(for: subviews, maxWidth: proposal.width ?? .infinity)
        let height = rows.map(\.height).reduce(0, +) + spacing * CGFloat(max(rows.count - 1, 0))
        let width = rows.map(\.width).max() ?? 0
        return CGSize(width: proposal.width ?? width, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal _: ProposedViewSize, subviews: Subviews, cache _: inout ()) {
        var originY = bounds.minY
        for row in rows(for: subviews, maxWidth: bounds.width) {
            var originX = bounds.minX
            for index in row.indices {
                let size = subviews[index].sizeThatFits(.unspecified)
                subviews[index].place(at: CGPoint(x: originX, y: originY), proposal: ProposedViewSize(size))
                originX += size.width + spacing
            }
            originY += row.height + spacing
        }
    }

    private struct Row {
        var indices: [Int] = []
        var width: CGFloat = 0
        var height: CGFloat = 0
    }

    private func rows(for subviews: Subviews, maxWidth: CGFloat) -> [Row] {
        var rows: [Row] = []
        var current = Row()
        for index in subviews.indices {
            let size = subviews[index].sizeThatFits(.unspecified)
            let needed = current.indices.isEmpty ? size.width : current.width + spacing + size.width
            if needed > maxWidth, !current.indices.isEmpty {
                rows.append(current)
                current = Row()
            }
            current.width = current.indices.isEmpty ? size.width : current.width + spacing + size.width
            current.height = max(current.height, size.height)
            current.indices.append(index)
        }
        if !current.indices.isEmpty { rows.append(current) }
        return rows
    }
}

#Preview {
    VStack(alignment: .leading, spacing: Spacing.lg) {
        SignalChip(name: "Colorado-grown")
        SignalChipRow(signals: [
            .init(code: "a", name: "Nonprofit Owned", weight: 3, status: .verified),
            .init(code: "b", name: "Profits to Charity", weight: 2, status: .verified),
            .init(code: "c", name: "Colorado-grown", weight: 2, status: .verified)
        ])
    }
    .padding()
}
