//
//  BusinessViewModel.swift
//  Cove
//

import Foundation

/// Drives `BusinessView`: loads `GET /businesses/{id}` and exposes the
/// business plus load and error state.
@MainActor
class BusinessViewModel: ObservableObject {
    @Published private(set) var business: Components.Schemas.BusinessDetail?
    @Published private(set) var isLoading = false
    @Published private(set) var errorMessage: String?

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
            business = try await businessRepository.fetchBusiness(id: businessId)
        } catch RepositoryError.notFound {
            errorMessage = "This business isn't on Cove anymore."
        } catch {
            print("❌ business fetch failed: \(error)")
            errorMessage = "Couldn't load this business. Please try again."
        }
        isLoading = false
    }
}
