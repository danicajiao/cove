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

/// `text` repeated clockwise around a circle, starting at the top. The
/// letter spacing stays the same for every city: the font size gives a
/// little so a whole number of repetitions closes the ring, and long names
/// get smaller text rather than wider gaps.
private struct CircularText: View {
    let text: String
    let diameter: CGFloat

    private static let fontName = "Lato-Bold"
    private static let fontSizes: ClosedRange<CGFloat> = 10 ... 15
    /// Space between letters, as a fraction of the font size.
    private static let tracking: CGFloat = 0.36

    private struct Fit {
        let repetitions: Int
        let fontSize: CGFloat
        /// Room added to each separator gap to close the ring.
        let extraPerGap: CGFloat
    }

    private struct Glyph: Identifiable {
        let id: Int
        let character: String
        /// Angle of the glyph's center from the top, in degrees.
        let angle: Double
    }

    private var layout: (fontSize: CGFloat, glyphs: [Glyph]) {
        let unit = "\(text) ".map(String.init)
        // Glyph widths at 1pt; they scale with the font size.
        let unitWidths = unit.map { width(of: $0, size: 1) }
        let emsPerUnit = unitWidths.reduce(0, +) + CGFloat(unit.count) * Self.tracking

        // The trailing space, and the one before "•" when there is one. When
        // the size hits a bound the letters keep their spacing and these gaps
        // take up the difference.
        let separatorGaps = Set(unit.indices.filter { index in
            index == unit.count - 1 || (unit[index] == " " && unit[index + 1] == "•")
        })

        // Use the largest size that closes the ring without stretching the
        // separator gaps past twice the letter spacing; a name too long for
        // that gets another repetition at a smaller size.
        let candidates = (1 ... 4).map { repetitions in
            Self.fit(repetitions: repetitions, emsPerUnit: emsPerUnit, gaps: separatorGaps.count, diameter: diameter)
        }
        let best = candidates.first { $0.extraPerGap <= 2 * $0.fontSize * Self.tracking } ?? candidates[candidates.count - 1]
        let fontSize = best.fontSize
        let repetitions = best.repetitions
        let circumference = 2 * .pi * Self.radius(diameter: diameter, fontSize: fontSize)
        let spacing = fontSize * Self.tracking
        let unitAdvances = unit.indices.map {
            unitWidths[$0] * fontSize + spacing + (separatorGaps.contains($0) ? best.extraPerGap : 0)
        }

        var offset: CGFloat = 0
        var glyphs: [Glyph] = []
        for repetition in 0 ..< repetitions {
            for index in unit.indices {
                let center = offset + unitWidths[index] * fontSize / 2
                glyphs.append(Glyph(
                    id: repetition * unit.count + index,
                    character: unit[index],
                    angle: Double(center / circumference) * 360
                ))
                offset += unitAdvances[index]
            }
        }
        return (fontSize, glyphs)
    }

    /// The size that fills the ring with `repetitions`, held to `fontSizes`,
    /// and the room left over for each separator gap.
    private static func fit(
        repetitions: Int,
        emsPerUnit: CGFloat,
        gaps: Int,
        diameter: CGFloat
    ) -> Fit {
        // Two passes, since the radius moves with the size.
        var fontSize = fontSizes.upperBound
        for _ in 0 ..< 2 {
            let circumference = 2 * .pi * radius(diameter: diameter, fontSize: fontSize)
            let fitted = circumference / (CGFloat(repetitions) * emsPerUnit)
            fontSize = min(max(fitted, fontSizes.lowerBound), fontSizes.upperBound)
        }
        let circumference = 2 * .pi * radius(diameter: diameter, fontSize: fontSize)
        let leftover = circumference - CGFloat(repetitions) * emsPerUnit * fontSize
        return Fit(repetitions: repetitions, fontSize: fontSize, extraPerGap: gaps == 0 ? 0 : leftover / CGFloat(gaps * repetitions))
    }

    /// The baseline sits a cap height inside the edge.
    private static func radius(diameter: CGFloat, fontSize: CGFloat) -> CGFloat {
        diameter / 2 - fontSize * 0.75
    }

    var body: some View {
        let layout = layout
        let radius = Self.radius(diameter: diameter, fontSize: layout.fontSize)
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
