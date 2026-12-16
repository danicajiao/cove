//
//  VerificationSection.swift
//  Cove
//

import SwiftUI

/// The verification block at the top of More details on business, place and
/// item views, matching the Figma Verification Section: the level with its
/// badge, a detail line, and what the page asks for.
///
/// - Unclaimed (Community added or verified): "Confirm details", and on
///   business and place pages a quieter "Claim this page" after it. Once the
///   person has confirmed, the link says so.
/// - Claimed (Business verified): "Suggest an edit".
///
/// The prompts follow "What the Verification section asks for" in
/// `docs/DATA_MODEL.md`, with the wording settled on #475: "Know about
/// {business}?", "Been to {place}?" and "Bought or seen this lately?", each
/// followed by "Help others by confirming the details." Claimed pages offer
/// only "Suggest an edit". Claiming and suggested edits aren't built yet, so
/// their links show a "Coming soon" alert.
struct VerificationSection: View {
    /// The kind of page, with the names its copy uses.
    enum Page {
        case business(name: String)
        /// A place, with the business that runs it: claiming a place claims its operator.
        case place(name: String, operatorName: String?)
        /// An item, with its maker. Items are claimed through their maker, so
        /// they have no claim prompt.
        case item(makerName: String?)
    }

    let page: Page
    let verification: Components.Schemas.Verification
    /// A confirmation is on its way; the link shows that and can't be tapped.
    var isConfirming = false
    var onConfirm: () -> Void = {}
    /// When the detail line's "2 days ago" is measured from.
    var now: Date = .now

    @State private var comingSoon: ComingSoon?

    private var level: VerificationBadge.Level {
        verification.badgeLevel
    }

    var body: some View {
        VStack(alignment: .leading, spacing: Spacing.xs) {
            Text("Verification")
                .textStyle(.bodySM)
                .foregroundStyle(Color.Colors.Text.tertiary)

            HStack(spacing: Spacing.sm) {
                VerificationBadge(level: level)
                    .accessibilityHidden(true)
                Text(level.label)
                    .textStyle(.bodySMBold)
                    .foregroundStyle(level.labelColor)
            }

            Text(Self.detail(for: page, verification: verification, now: now))
                .textStyle(.bodySM)
                .foregroundStyle(Color.Colors.Text.tertiary)
                .fixedSize(horizontal: false, vertical: true)

            prompt(Self.prompt(for: page, verification: verification), color: Color.Colors.Text.primary) {
                primaryLink
            }

            if let claimPrompt = Self.claimPrompt(for: page, verification: verification) {
                prompt(claimPrompt, color: Color.Colors.Text.tertiary) {
                    link("Claim this page") { comingSoon = .claim }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.vertical, 14)
        .alert(
            "Coming soon",
            isPresented: Binding(get: { comingSoon != nil }, set: { if !$0 { comingSoon = nil } }),
            presenting: comingSoon
        ) { _ in
            Button("OK", role: .cancel) {}
        } message: { comingSoon in
            Text(comingSoon.message)
        }
    }

    /// A line of copy with its link under it (Figma Confirm Prompt and Claim Prompt).
    private func prompt(_ text: String, color: Color, @ViewBuilder link: () -> some View) -> some View {
        VStack(alignment: .leading, spacing: Spacing.xs) {
            Text(text)
                .textStyle(.bodySM)
                .foregroundStyle(color)
                .fixedSize(horizontal: false, vertical: true)
            link()
        }
        .padding(.top, Spacing.xs)
    }

    /// "Suggest an edit" on a claimed page; otherwise "Confirm details", or
    /// where that stands while confirming and once confirmed.
    @ViewBuilder
    private var primaryLink: some View {
        if verification.level == .business_verified {
            link("Suggest an edit") { comingSoon = .suggestEdit }
        } else if verification.confirmed_by_me {
            Label {
                Text("You confirmed these details")
                    .textStyle(.bodySMBold)
                    .foregroundStyle(Color.Colors.Text.tertiary)
            } icon: {
                Image(systemName: "checkmark")
                    .font(.system(size: 12, weight: .bold))
                    .foregroundStyle(Color.Colors.Fills.tertiary)
            }
            .labelStyle(TightLabelStyle())
        } else if isConfirming {
            Text("Confirming…")
                .textStyle(.bodySMBold)
                .foregroundStyle(Color.Colors.Text.tertiary)
        } else {
            link("Confirm details", action: onConfirm)
        }
    }

    private func link(_ title: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Text(title)
                .textStyle(.bodySMBold)
                .foregroundStyle(Color.Colors.Brand.accent)
        }
        .buttonStyle(.plain)
    }
}

// MARK: - Copy

extension VerificationSection {
    /// The line under the level.
    ///
    /// - Claimed: who manages the page, e.g. "Claimed by Mango Tree Coffee".
    ///   The API has no claim date yet, so there's no "· Nov 2026".
    /// - Below the bar (3 counted confirmations): progress, e.g. "Added by a
    ///   Cove member · Confirmed by 2 people".
    /// - At or above it: the count and the latest, e.g. "Confirmed by 23 people · 2 days ago".
    static func detail(for page: Page, verification: Components.Schemas.Verification, now: Date = .now) -> String {
        let count = verification.confirmation_count
        switch verification.level {
        case .business_verified:
            return switch page {
            case let .business(name): "Claimed by \(name)"
            case let .place(_, operatorName): "Managed by \(operatorName ?? "its business")"
            case let .item(makerName): "Listed by \(makerName ?? "its maker")"
            }
        case .community_verified:
            let ago = verification.last_confirmed_at.map { relativeTime($0, now: now) }
            return [confirmedBy(count), ago].compactMap(\.self).joined(separator: " · ")
        case .community_added:
            guard count > 0 else { return "Added by a Cove member" }
            return "Added by a Cove member · \(confirmedBy(count))"
        }
    }

    /// The line above the first link.
    static func prompt(for page: Page, verification: Components.Schemas.Verification) -> String {
        if verification.level == .business_verified {
            return switch page {
            case let .business(name): "\(name) manages this page. See something out of date?"
            case let .place(_, operatorName): "\(operatorName ?? "Its business") manages this page. See something out of date?"
            case let .item(makerName): "\(makerName ?? "Its maker") manages this listing. See something out of date?"
            }
        }
        return switch page {
        case let .business(name): "Know about \(name)? Help others by confirming the details."
        case let .place(name, _): "Been to \(name)? Help others by confirming the details."
        case .item: "Bought or seen this lately? Help others by confirming the details."
        }
    }

    /// The claim prompt on unclaimed business and place pages; `nil` on items
    /// and claimed pages. A place's names its operator.
    static func claimPrompt(for page: Page, verification: Components.Schemas.Verification) -> String? {
        guard verification.level != .business_verified else { return nil }
        return switch page {
        case let .business(name): "Run \(name)? Claim this page to manage it."
        case let .place(_, operatorName): "Run \(operatorName ?? "this place")? Claim this page to manage it."
        case .item: nil
        }
    }

    private static func confirmedBy(_ count: Int) -> String {
        "Confirmed by \(count) \(count == 1 ? "person" : "people")"
    }

    private static let relativeFormatter: RelativeDateTimeFormatter = {
        let formatter = RelativeDateTimeFormatter()
        formatter.unitsStyle = .full
        formatter.dateTimeStyle = .named
        return formatter
    }()

    /// "2 days ago", "yesterday", or "just now" under a minute.
    private static func relativeTime(_ date: Date, now: Date) -> String {
        guard now.timeIntervalSince(date) >= 60 else { return "just now" }
        return relativeFormatter.localizedString(for: date, relativeTo: now)
    }
}

// MARK: - Coming soon

private extension VerificationSection {
    /// A link whose flow isn't built yet.
    enum ComingSoon {
        case claim
        case suggestEdit

        var message: String {
            switch self {
            case .claim: "Claiming pages isn't available yet."
            case .suggestEdit: "Suggesting edits isn't available yet."
            }
        }
    }
}

/// An icon and title 4 pt apart, centered on each other.
private struct TightLabelStyle: LabelStyle {
    func makeBody(configuration: Configuration) -> some View {
        HStack(spacing: Spacing.xs) {
            configuration.icon
            configuration.title
        }
    }
}

#if DEBUG
    #Preview("Levels") {
        ScrollView {
            VStack(alignment: .leading, spacing: Spacing.lg) {
                VerificationSection(page: .business(name: "Jarman and Co"), verification: .preview(.community_added, count: 2))
                VerificationSection(
                    page: .place(name: "South Pearl Street Market", operatorName: "Jarman and Co"),
                    verification: .preview(.community_added, count: 0)
                )
                VerificationSection(page: .item(makerName: nil), verification: .preview(.community_verified, count: 23))
                VerificationSection(
                    page: .place(name: "Mango Tree Coffee", operatorName: "Mango Tree Coffee"),
                    verification: .preview(.community_verified, count: 4, mine: true)
                )
                VerificationSection(page: .business(name: "Mango Tree Coffee"), verification: .preview(.business_verified, count: 3))
                VerificationSection(page: .item(makerName: "Mango Tree Coffee"), verification: .preview(.business_verified, count: 0))
            }
            .padding(.horizontal, Spacing.xl)
        }
    }
#endif
