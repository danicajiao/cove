//
//  BusinessViewModel.swift
//  Cove
//

import Foundation

/// Drives `BusinessView`: loads `GET /businesses/{id}` and exposes the
/// business plus load and error state, and confirms its details.
@MainActor
class BusinessViewModel: ObservableObject, DetailsConfirming {
    @Published private(set) var business: Components.Schemas.BusinessDetail?
    @Published private(set) var isLoading = false
    @Published private(set) var errorMessage: String?
    @Published var verification: Components.Schemas.Verification?
    @Published var confirmation = ConfirmationState()

    private let businessId: String
    private let businessRepository: BusinessRepository

    init(businessId: String, businessRepository: BusinessRepository = CoveAPIBusinessRepository()) {
        self.businessId = businessId
        self.businessRepository = businessRepository
    }

    func fetchBusiness(forceRefresh: Bool = false) async {
        guard business == nil || forceRefresh else { return }
        isLoading = true
        errorMessage = nil
        do {
            let fetched = try await businessRepository.fetchBusiness(id: businessId)
            business = fetched
            verification = fetched.value2.verification
        } catch RepositoryError.notFound {
            errorMessage = "This business isn't on Cove anymore."
        } catch {
            print("❌ business fetch failed: \(error)")
            errorMessage = "Couldn't load this business. Please try again."
        }
        isLoading = false
    }

    func sendConfirmation() async throws -> Components.Schemas.Verification {
        try await businessRepository.confirmBusiness(id: businessId)
    }
}
