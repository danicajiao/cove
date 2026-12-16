//
//  PageVerificationSection.swift
//  Cove
//

import SwiftUI

/// The Verification Section of a business, place or item page, wired to its
/// view model: "Confirm details" sends a confirmation and the block updates
/// from the response.
///
/// A guest gets the sign-up sheet instead, as favorites do, and the
/// confirmation is sent once they have an account. A confirmation that fails
/// shows an alert and leaves the block as it was. Shows nothing when the page
/// has no verification.
struct PageVerificationSection<Model: ObservableObject & DetailsConfirming>: View {
    let page: VerificationSection.Page
    @ObservedObject var viewModel: Model
    @EnvironmentObject private var appState: AppState

    var body: some View {
        if let verification = viewModel.verification {
            VerificationSection(
                page: page,
                verification: verification,
                isConfirming: viewModel.confirmation.isConfirming,
                onConfirm: confirm
            )
            .alert("Couldn't confirm", isPresented: errorShown) {
                Button("OK", role: .cancel) {}
            } message: {
                Text(viewModel.confirmation.errorMessage ?? "")
            }
            .onChange(of: viewModel.confirmation.needsAccount) { _, needsAccount in
                // The gateway refused a guest with `account_required`.
                guard needsAccount else { return }
                viewModel.confirmation.needsAccount = false
                requireAccount()
            }
        }
    }

    private var errorShown: Binding<Bool> {
        Binding(
            get: { viewModel.confirmation.errorMessage != nil },
            set: { if !$0 { viewModel.confirmation.errorMessage = nil } }
        )
    }

    private func confirm() {
        if appState.authState == .guest {
            requireAccount()
        } else {
            Task { await viewModel.confirmDetails() }
        }
    }

    /// Asks a guest for an account, then confirms once they have one.
    private func requireAccount() {
        appState.requireAccount(.confirmDetails) { [viewModel] in
            await viewModel.confirmDetails()
        }
    }
}
