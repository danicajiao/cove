//
//  RotatingCityBadge.swift
//  Cove
//

import SwiftUI
import UIKit

/// The Home header's city badge from Figma: the text, e.g. "DENVER, CO •",
/// repeated three times around a circle that slowly turns counterclockwise.
/// The letters are spaced to fill the circle, and shrink for long city names.
/// Holds still with Reduce Motion on.
struct RotatingCityBadge: View {
    /// One repetition, e.g. "DENVER, CO •".
    let text: String
    var diameter: CGFloat = 143
    /// Seconds per full turn.
    var period: Double = 20

    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        TimelineView(.animation(paused: reduceMotion)) { context in
            CircularText(text: String(repeating: "\(text) ", count: 3), diameter: diameter)
                .rotationEffect(.degrees(reduceMotion ? 0 : -angle(at: context.date)))
        }
        .frame(width: diameter, height: diameter)
        .accessibilityElement()
        .accessibilityLabel(text.replacingOccurrences(of: " •", with: ""))
    }

    private func angle(at date: Date) -> Double {
        date.timeIntervalSinceReferenceDate.truncatingRemainder(dividingBy: period) / period * 360
    }
}

/// Text laid out clockwise around a circle, starting at the top.
private struct CircularText: View {
    let text: String
    let diameter: CGFloat

    private static let fontName = "Lato-Bold"
    private static let maxFontSize: CGFloat = 16

    private struct Glyph: Identifiable {
        let id: Int
        let character: String
        /// Angle of the glyph's center from the top, in degrees.
        let angle: Double
    }

    private var layout: (fontSize: CGFloat, glyphs: [Glyph]) {
        let characters = text.map(String.init)
        let naturalWidths = characters.map { width(of: $0, size: Self.maxFontSize) }
        let natural = naturalWidths.reduce(0, +)
        // The baseline sits a cap height inside the edge.
        let radius = diameter / 2 - Self.maxFontSize * 0.75
        let circumference = 2 * .pi * radius
        // Shrink long names to fit; spread short ones to fill the circle.
        let scale = min(1, circumference / max(natural, 1))
        let widths = naturalWidths.map { $0 * scale }
        let tracking = (circumference - widths.reduce(0, +)) / CGFloat(max(characters.count, 1))

        var offset: CGFloat = 0
        var glyphs: [Glyph] = []
        for (index, character) in characters.enumerated() {
            let center = offset + widths[index] / 2
            glyphs.append(Glyph(id: index, character: character, angle: Double(center / circumference) * 360))
            offset += widths[index] + tracking
        }
        return (Self.maxFontSize * scale, glyphs)
    }

    var body: some View {
        let layout = layout
        let radius = diameter / 2 - layout.fontSize * 0.75
        ZStack {
            ForEach(layout.glyphs) { glyph in
                Text(glyph.character)
                    .font(.custom(Self.fontName, size: layout.fontSize))
                    .foregroundStyle(Color.Colors.Text.inverse)
                    .offset(y: -radius)
                    .rotationEffect(.degrees(glyph.angle))
            }
        }
        .frame(width: diameter, height: diameter)
    }

    private func width(of character: String, size: CGFloat) -> CGFloat {
        let font = UIFont(name: Self.fontName, size: size) ?? .boldSystemFont(ofSize: size)
        return (character as NSString).size(withAttributes: [.font: font]).width
    }
}

#Preview {
    VStack(spacing: Spacing.xl) {
        RotatingCityBadge(text: "DENVER, CO •")
        RotatingCityBadge(text: "SALT LAKE CITY, UT •")
    }
    .padding()
    .background(Color.Colors.Fills.primary)
}
