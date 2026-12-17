//
//  BusinessViewModel.swift
//  Cove
//

import Foundation

/// Drives `BusinessView`: loads `GET /businesses/{id}` from where the person
/// is and exposes the business plus load and error state, and confirms its
/// details.
@MainActor
class BusinessViewModel: ObservableObject, DetailsConfirming {
    @Published private(set) var business: Components.Schemas.BusinessDetail?
    @Published private(set) var isLoading = false
    @Published private(set) var errorMessage: String?
    @Published var verification: Components.Schemas.Verification?
    @Published var confirmation = ConfirmationState()

    private let businessId: String
    private let businessRepository: BusinessRepository
    /// Finds the point distances are measured from. `nil` sends no location.
    private let locate: @MainActor () async -> HomeLocation?
    private var location: HomeLocation?

    /// - Parameter locate: Where the person is. Defaults to `LocationProvider`,
    ///   as `PlaceViewModel` does: the device's location, or Home's fallback
    ///   point without permission or a fix.
    init(
        businessId: String,
        businessRepository: BusinessRepository = CoveAPIBusinessRepository(),
        locate: (@MainActor () async -> HomeLocation?)? = nil
    ) {
        self.businessId = businessId
        self.businessRepository = businessRepository
        if let locate {
            self.locate = locate
        } else {
            let locationProvider = LocationProvider()
            self.locate = { await locationProvider.currentLocation() }
        }
    }

    func fetchBusiness(forceRefresh: Bool = false) async {
        guard business == nil || forceRefresh else { return }
        isLoading = true
        errorMessage = nil
        if location == nil {
            location = await locate()
        }
        do {
            let fetched = try await businessRepository.fetchBusiness(
                id: businessId, lat: location?.latitude, lon: location?.longitude
            )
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
