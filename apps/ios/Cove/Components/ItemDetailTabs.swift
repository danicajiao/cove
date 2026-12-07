//
//  ItemDetailTabs.swift
//
//  Created by Daniel Cajiao on 4/12/23.
//

import SwiftUI

struct ItemDetailTabs: View {
    @ObservedObject var viewModel: ItemDetailViewModel
    let stackSpacing = Spacing.lg
    let tabSpacing = Spacing.xs

    var body: some View {
        if let detail = viewModel.detail {
            // Two-tab layout (Description / About).
            VStack(spacing: stackSpacing) {
                HStack(spacing: tabSpacing) {
                    tabPill("Description", selection: .description)
                    tabPill("About", selection: .about)
                }
                .frame(maxWidth: .infinity, alignment: .leading)

                if viewModel.detailSelection == .description {
                    Text(detail.value2.description ?? "No description available.")
                        .textStyle(.bodyMD)
                        .foregroundStyle(Color.Colors.Text.primary)
                        .frame(maxWidth: .infinity, alignment: .leading)
                } else if viewModel.detailSelection == .about {
                    Text(aboutText(detail) ?? "")
                        .textStyle(.bodyMD)
                        .foregroundStyle(Color.Colors.Text.primary)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
        }
    }

    /// The `about` text from the item's `details`, when it has one.
    private func aboutText(_ detail: Components.Schemas.ItemDetail) -> String? {
        detail.value2.details?.additionalProperties.value["about"] as? String
    }

    @ViewBuilder
    private func tabPill(
        _ label: String,
        selection: ItemDetailViewModel.DetailSelection
    ) -> some View {
        let isSelected = viewModel.detailSelection == selection

        // Bold version is always rendered (opacity 0) to reserve its wider width,
        // preventing siblings from shifting when the font weight changes.
        Text(label)
            .textStyle(.bodySMBold)
            .opacity(0)
            .overlay(
                Text(label)
                    .textStyle(isSelected ? .bodySMBold : .bodySM)
                    .foregroundStyle(isSelected ? Color.Colors.Fills.primary : Color.Colors.Fills.tertiary)
            )
            .padding(.horizontal, Spacing.xl)
            .padding(.vertical, Spacing.md)
            .overlay(
                Capsule()
                    .strokeBorder(Color.Colors.Strokes.primary, lineWidth: 1)
                    .opacity(isSelected ? 1 : 0)
            )
            .onTapGesture {
                withAnimation {
                    viewModel.detailSelection = selection
                }
            }
    }
}
