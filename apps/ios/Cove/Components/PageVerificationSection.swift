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
            .verificationScrollTarget()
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

#if DEBUG
    /// Jarman and Co's page, with a confirm request that fails with `error`.
    private struct RefusingBusinessRepository: BusinessRepository {
        let error: Error

        func fetchBusiness(id: String, lat: Double?, lon: Double?) async throws -> Components.Schemas.BusinessDetail {
            try await PreviewBusinessRepository().fetchBusiness(id: id, lat: lat, lon: lon)
        }

        func confirmBusiness(id _: String) async throws -> Components.Schemas.Verification {
            try await Task.sleep(for: .milliseconds(600))
            throw error
        }
    }

    /// The section on its own, with the sign-up sheet `MainView` shows for `appState.accountPrompt`.
    private struct PageVerificationPreview: View {
        @StateObject private var appState = AppState()
        @StateObject private var viewModel: BusinessViewModel

        init(repository: BusinessRepository) {
            _viewModel = StateObject(wrappedValue: BusinessViewModel(
                businessId: PreviewDirectory.IDs.jarman, businessRepository: repository, locate: { nil }
            ))
        }

        var body: some View {
            PageVerificationSection(page: .business(name: "Jarman and Co"), viewModel: viewModel)
                .padding(.horizontal, Spacing.xl)
                .environmentObject(appState)
                .sheet(item: $appState.accountPrompt, onDismiss: appState.cancelAccountPrompt) { prompt in
                    AccountSheetView(prompt: prompt)
                        .environmentObject(appState)
                }
                .task { await viewModel.fetchBusiness() }
        }
    }

    #Preview("Confirms") {
        PageVerificationPreview(repository: PreviewBusinessRepository())
    }

    #Preview("Guest: sign-up sheet") {
        // The gateway refuses a guest with 403 account_required: the sheet opens and the block stays as it was.
        PageVerificationPreview(repository: RefusingBusinessRepository(error: CoveAPIError.accountRequired))
    }

    #Preview("Fails: alert") {
        PageVerificationPreview(repository: RefusingBusinessRepository(error: URLError(.notConnectedToInternet)))
    }
#endif
