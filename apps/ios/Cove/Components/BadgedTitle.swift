//
//  BadgedTitle.swift
//  Cove
//

import SwiftUI
import UIKit

/// A page title with its Verification Badge, matching the Figma Title in the
/// business, place and item headers: the badge 8 pt after the name and
/// centered on its line. When the name wraps, the badge follows the last word
/// and is centered on the last line; the two move to a new line together.
///
/// The badge is drawn inline, as part of the text, so it can follow the last
/// word. It's the same 24×20 slot as `VerificationBadge`.
///
/// On a page that adopts `scrollsToVerification(room:)`, the badge is a button
/// that scrolls to the Verification block; the name isn't. Because the badge
/// is part of the text, `BadgeLocator` reads where it was laid out and a
/// 44 pt button is placed over it. VoiceOver reads the name, then the badge
/// as a button.
struct BadgedTitle: View {
    let name: String
    let style: TextStyle
    /// The badge after the name; none when nil.
    var badge: VerificationBadge.Level?

    @Environment(\.scrollToVerification) private var scrollToVerification
    /// Where the badge sits in the text, once it has been laid out.
    @State private var badgeFrame: CGRect?

    var body: some View {
        Group {
            if let badge, let scrollToVerification {
                text(with: badge)
                    .textRenderer(BadgeLocator { frame in
                        // Read during drawing: store it on the next turn.
                        Task { @MainActor in
                            if badgeFrame != frame { badgeFrame = frame }
                        }
                    })
                    .accessibilityLabel(name)
                    .overlay(alignment: .topLeading) {
                        if let badgeFrame {
                            badgeButton(badge, at: badgeFrame, action: scrollToVerification)
                        }
                    }
            } else if let badge {
                text(with: badge)
                    .accessibilityLabel("\(name), \(badge.label)")
            } else {
                nameText
            }
        }
        .textStyle(style)
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    /// A 44 pt target centered on the badge, which reads as its level.
    /// `run` is the badge's run, which starts with the gap before it.
    private func badgeButton(
        _ badge: VerificationBadge.Level,
        at run: CGRect,
        action: ScrollToVerificationAction
    ) -> some View {
        let frame = CGRect(x: run.minX + InlineBadge.gap, y: run.minY, width: run.width - InlineBadge.gap, height: run.height)
        return Button {
            action()
        } label: {
            Color.clear
                .frame(width: max(frame.width, 44), height: max(frame.height, 44))
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .position(x: frame.midX, y: frame.midY)
        .accessibilityLabel(badge.label)
        .accessibilityHint("Shows verification details")
    }

    private var nameText: Text {
        Text(name)
            .textStyleFont(style)
            .foregroundStyle(Color.Colors.Text.primary)
    }

    private func text(with badge: VerificationBadge.Level) -> Text {
        let badgeText = Text(Image(uiImage: InlineBadge.image(for: badge)))
            .customAttribute(BadgeRun())
            .foregroundStyle(badge.color)
            .baselineOffset(InlineBadge.baselineOffset(centeringOn: style))
        // No space between them: the image carries the 8 pt gap, so the badge
        // never wraps onto a line by itself.
        return Text("\(nameText)\(badgeText)")
    }
}

/// Marks the badge's run in the title so `BadgeLocator` can find it.
private struct BadgeRun: TextAttribute {}

/// Draws the title unchanged and reports the badge's frame in the text: its
/// run's width, and the height of its line, on which it's centered.
private struct BadgeLocator: TextRenderer {
    let onLocate: (CGRect) -> Void

    func draw(layout: Text.Layout, in context: inout GraphicsContext) {
        for line in layout {
            for run in line where run[BadgeRun.self] != nil {
                let runBounds = run.typographicBounds.rect
                let lineBounds = line.typographicBounds.rect
                onLocate(CGRect(x: runBounds.minX, y: lineBounds.minY, width: runBounds.width, height: lineBounds.height))
            }
            context.draw(line)
        }
    }
}

/// The Verification Badge as an image that sits in a line of text.
@MainActor
private enum InlineBadge {
    /// The gap before the badge (Figma Title, `spacing/sm`).
    static let gap = Spacing.sm
    /// The badge's slot (Figma Verification Badge).
    static let slot = CGSize(width: 24, height: 20)

    private static var cache: [VerificationBadge.Level: UIImage] = [:]

    /// The level's symbol drawn as `VerificationBadge` draws it (fitted to
    /// the 24×20 slot), after the gap. A template, so `foregroundStyle` colors it.
    static func image(for level: VerificationBadge.Level) -> UIImage {
        if let cached = cache[level] { return cached }
        let renderer = ImageRenderer(content:
            VerificationBadge.symbol(for: level)
                .padding(.leading, gap))
        renderer.scale = UITraitCollection.current.displayScale
        let image = (renderer.uiImage ?? UIImage()).withRenderingMode(.alwaysTemplate)
        cache[level] = image
        return image
    }

    /// How far to raise the image, whose bottom sits on the baseline, so its
    /// middle is at the middle of a line in `style` (Figma's counter-axis CENTER).
    static func baselineOffset(centeringOn style: TextStyle) -> CGFloat {
        let font = UIFont(name: style.fontName, size: style.size) ?? .systemFont(ofSize: style.size)
        let lineMiddle = (font.ascender + font.descender) / 2
        return lineMiddle - slot.height / 2
    }
}

#Preview {
    VStack(alignment: .leading, spacing: Spacing.xl) {
        BadgedTitle(name: "Garage Sale", style: .headingXL, badge: .communityAdded)
        BadgedTitle(name: "South Pearl Street Market", style: .headingXL, badge: .communityVerified)
        BadgedTitle(name: "Fringe Out Vegan Suede Jacket", style: .headingLG, badge: .businessVerified)
        BadgedTitle(name: "Mango Tree Coffee", style: .headingXL)
    }
    .padding(Spacing.xl)
}
