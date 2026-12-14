//
//  VerificationSection.swift
//  Cove
//

import SwiftUI

/// The verification block at the top of More details, matching the Figma
/// Verification Section on a claimed page: the level with its badge, who
/// confirmed it and when, and a prompt whose link reads "Report an issue".
///
/// There's no verification data yet (#475), so the item view shows it with
/// mock content and the link does nothing.
struct VerificationSection: View {
    var level: VerificationBadge.Level = .businessVerified
    /// Who confirmed it and when, e.g. "Listed by Mango Tree Coffee · Nov 2026".
    let detail: String
    /// The line above the link, e.g. "Mango Tree Coffee manages this listing.
    /// See something out of date?"
    let prompt: String
    var linkTitle = "Report an issue"
    var action: () -> Void = {}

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
                    .foregroundStyle(Color.Colors.Brand.accent)
            }

            Text(detail)
                .textStyle(.bodySM)
                .foregroundStyle(Color.Colors.Text.tertiary)

            VStack(alignment: .leading, spacing: Spacing.xs) {
                Text(prompt)
                    .textStyle(.bodySM)
                    .foregroundStyle(Color.Colors.Text.primary)
                    .fixedSize(horizontal: false, vertical: true)
                Button(action: action) {
                    Text(linkTitle)
                        .textStyle(.bodySMBold)
                        .foregroundStyle(Color.Colors.Brand.accent)
                }
                .buttonStyle(.plain)
            }
            .padding(.top, Spacing.xs)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.vertical, 14)
    }
}

#Preview {
    VerificationSection(
        detail: "Listed by Mango Tree Coffee · Nov 2026",
        prompt: "Mango Tree Coffee manages this listing. See something out of date?"
    )
    .padding()
}
