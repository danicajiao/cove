//
//  RotatingCityBadge.swift
//  Cove
//

import SwiftUI
import UIKit

/// The Home header's city badge from Figma: the text, e.g. "DENVER, CO •",
/// repeated around a circle that slowly turns counterclockwise. Figma's wide
/// letter spacing sets how many repetitions fit; long city names shrink to
/// fit once. Holds still with Reduce Motion on.
struct RotatingCityBadge: View {
    /// One repetition, e.g. "DENVER, CO •".
    let text: String
    var diameter: CGFloat = 143
    /// Seconds per full turn.
    var period: Double = 20

    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        TimelineView(.animation(paused: reduceMotion)) { context in
            CircularText(text: text, diameter: diameter)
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

/// `text` repeated clockwise around a circle, starting at the top, with as
/// many repetitions as fit at Figma's letter spacing. The leftover space is
/// shared out evenly so the ring closes without a gap.
private struct CircularText: View {
    let text: String
    let diameter: CGFloat

    private static let fontName = "Lato-Bold"
    private static let maxFontSize: CGFloat = 14
    /// Figma's tracking, as a fraction of the font size.
    private static let tracking: CGFloat = 0.3

    private struct Glyph: Identifiable {
        let id: Int
        let character: String
        /// Angle of the glyph's center from the top, in degrees.
        let angle: Double
    }

    private var layout: (fontSize: CGFloat, glyphs: [Glyph]) {
        let unit = "\(text) ".map(String.init)
        let unitWidths = unit.map { width(of: $0, size: Self.maxFontSize) }
        let unitWidth = unitWidths.reduce(0, +) + CGFloat(unit.count) * Self.maxFontSize * Self.tracking
        // The baseline sits a cap height inside the edge.
        let radius = diameter / 2 - Self.maxFontSize * 0.75
        let circumference = 2 * .pi * radius
        let repetitions = max(1, Int(circumference / max(unitWidth, 1)))
        // A name too long to fit once shrinks until it does.
        let scale = min(1, circumference / max(unitWidth, 1))

        let characters = Array(repeating: unit, count: repetitions).flatMap(\.self)
        let widths = Array(repeating: unitWidths, count: repetitions).flatMap(\.self).map { $0 * scale }
        let spacing = (circumference - widths.reduce(0, +)) / CGFloat(max(characters.count, 1))

        var offset: CGFloat = 0
        var glyphs: [Glyph] = []
        for (index, character) in characters.enumerated() {
            let center = offset + widths[index] / 2
            glyphs.append(Glyph(id: index, character: character, angle: Double(center / circumference) * 360))
            offset += widths[index] + spacing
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
