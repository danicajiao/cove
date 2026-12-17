//
//  TextStyle.swift
//  Cove
//

import SwiftUI
import UIKit

/// The text styles from the Figma Typography page. Keep each case in sync with
/// its Figma style.
///
/// Apply one with `.textStyle(_:)`, which sets the font, letter spacing and
/// Figma line height (see `FigmaLineHeight`).
enum TextStyle: CaseIterable {
    /// Gazpacho/Display
    case display
    /// Gazpacho/Heading XL
    case headingXL
    /// Gazpacho/Heading LG
    case headingLG
    /// Gazpacho/Heading MD
    case headingMD
    /// Gazpacho/Heading SM
    case headingSM
    /// Gazpacho/Heading XS
    case headingXS
    /// Lato/Body LG
    case bodyLG
    /// Lato/Body MD
    case bodyMD
    /// Lato/Body SM
    case bodySM
    /// Lato/Body SM Bold
    case bodySMBold
    /// Lato/Caption
    case caption
    /// Lato/Caption Bold
    case captionBold
    /// Lato/Caption SM
    case captionSM

    /// PostScript name of the font file.
    var fontName: String {
        switch self {
        case .display, .headingXL, .headingLG, .headingMD, .headingSM, .headingXS: "Gazpacho-Black"
        case .bodyLG, .bodySMBold, .captionBold: "Lato-Bold"
        case .bodyMD, .bodySM, .caption, .captionSM: "Lato-Regular"
        }
    }

    var size: CGFloat {
        switch self {
        case .display: 40
        case .headingXL: 32
        case .headingLG: 28
        case .headingMD: 24
        case .headingSM: 20
        case .headingXS: 12
        case .bodyLG: 18
        case .bodyMD: 16
        case .bodySM, .bodySMBold: 14
        case .caption, .captionBold: 12
        case .captionSM: 10
        }
    }

    /// Figma line height in points.
    var lineHeight: CGFloat {
        switch self {
        case .display: 44
        case .headingXL: 38
        case .headingLG: 34
        case .headingMD: 30
        case .headingSM: 26
        case .headingXS: 16
        case .bodyLG: 28
        case .bodyMD: 24
        case .bodySM, .bodySMBold: 20
        case .caption, .captionBold: 16
        case .captionSM: 12
        }
    }

    /// Figma letter spacing as a fraction of the font size (-4.2% is -0.042).
    var letterSpacing: CGFloat {
        switch self {
        case .display, .headingXL, .headingLG, .headingMD, .headingSM, .headingXS: -0.042
        case .bodyLG, .bodyMD, .bodySM, .bodySMBold, .caption, .captionBold, .captionSM: 0
        }
    }

    /// Letter spacing in points, for SwiftUI's `tracking`.
    var tracking: CGFloat {
        size * letterSpacing
    }

    var font: Font {
        .custom(fontName, size: size)
    }

    /// The font as UIKit sees it, for its metrics.
    var uiFont: UIFont {
        UIFont(name: fontName, size: size) ?? .systemFont(ofSize: size)
    }
}

extension View {
    /// Applies a Figma text style to all text in this view, such as a label,
    /// a button title or a text field: its font, letter spacing and line
    /// height.
    func textStyle(_ style: TextStyle) -> some View {
        font(style.font).tracking(style.tracking).modifier(FigmaLineHeight(style: style))
    }
}

extension Text {
    /// A text style's font and letter spacing only, as `Text`, for text that
    /// goes inside other text (`Text("\(name)\(badge)")`). Apply the line
    /// height to the combined text with `.textStyle(_:)`.
    func textStyleFont(_ style: TextStyle) -> Text {
        font(style.font).tracking(style.tracking)
    }
}

/// Lays text out on Figma's line height. Figma gives every line exactly the
/// line height and centers the font's own line in it, half the extra space
/// above and half below. So:
///
/// - the space between lines is the line height less the font's;
/// - half the difference pads the top of the first line and the bottom of
///   the last, so one line is exactly the line height.
///
/// SwiftUI rounds a text's height up to whole pixels, so the padding comes
/// from the rounded line, the spacing from the exact one, and the padding is
/// split on whole pixels. Both grow with Dynamic Type, like the font. If the
/// font's line is ever taller than the line height, text keeps its own height
/// rather than clipping.
///
/// iOS 26's `.lineHeight(.exact(points:))` gets the height right, but puts
/// all the extra space on one side of the line (below Lato, above Gazpacho).
private struct FigmaLineHeight: ViewModifier {
    let style: TextStyle

    @Environment(\.dynamicTypeSize) private var dynamicTypeSize
    @Environment(\.displayScale) private var displayScale

    func body(content: Content) -> some View {
        // Scale through the font, as `Font.custom` does: `scaledValue(for:)`
        // rounds to pixels, which throws the arithmetic off by one.
        let traits = UITraitCollection(preferredContentSizeCategory: UIContentSizeCategory(dynamicTypeSize))
        let font = UIFontMetrics(forTextStyle: .body).scaledFont(for: style.uiFont, compatibleWith: traits)
        let lineHeight = style.lineHeight * font.pointSize / style.size
        // The font's own line: ascent plus descent. SwiftUI lays out one line
        // of text this tall, without the font's line gap.
        let natural = font.ascender - font.descender
        // Half the extra space above and half below, in whole pixels: the
        // top rounds down and the bottom takes the rest.
        let extra = max(0, lineHeight - (natural * displayScale).rounded(.up) / displayScale)
        let top = (extra / 2 * displayScale).rounded(.down) / displayScale
        return content
            .lineSpacing(max(0, lineHeight - natural))
            .padding(.top, top)
            .padding(.bottom, extra - top)
    }
}
