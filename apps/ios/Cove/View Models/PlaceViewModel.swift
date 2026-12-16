//
//  PlaceViewModel.swift
//  Cove
//

import Foundation

/// Drives `PlaceView`: loads `GET /places/{id}` from where the person is and
/// exposes the place plus load and error state, and confirms its details.
@MainActor
class PlaceViewModel: ObservableObject, DetailsConfirming {
    @Published private(set) var place: Components.Schemas.PlaceDetail?
    @Published private(set) var isLoading = false
    @Published private(set) var errorMessage: String?
    @Published var verification: Components.Schemas.Verification?
    @Published var confirmation = ConfirmationState()

    private let placeId: String
    private let placeRepository: PlaceRepository
    /// Finds the point distances are measured from. `nil` sends no location.
    private let locate: @MainActor () async -> HomeLocation?
    private var location: HomeLocation?

    /// - Parameter locate: Where the person is. Defaults to `LocationProvider`,
    ///   as Home uses for Places near you: the device's location, or Home's
    ///   fallback point without permission or a fix.
    init(
        placeId: String,
        placeRepository: PlaceRepository = CoveAPIPlaceRepository(),
        locate: (@MainActor () async -> HomeLocation?)? = nil
    ) {
        self.placeId = placeId
        self.placeRepository = placeRepository
        if let locate {
            self.locate = locate
        } else {
            let locationProvider = LocationProvider()
            self.locate = { await locationProvider.currentLocation() }
        }
    }

    /// Items available at the place, as `DiscoveryItem`s for `ItemCard`.
    var items: [DiscoveryItem] {
        place?.value2.items.map { DiscoveryItem(summary: $0.value1) } ?? []
    }

    /// The operator's other places, nearest first when a location was sent.
    /// Empty when the place has no operator or the operator runs only this place.
    var otherLocations: [Components.Schemas.OtherLocation] {
        guard let place, place.value1.operated_by != nil else { return [] }
        return (place.value2.other_locations ?? []).filter { $0.value1.id != place.value1.id }
    }

    func fetchPlace(forceRefresh: Bool = false) async {
        guard place == nil || forceRefresh else { return }
        isLoading = true
        errorMessage = nil
        if location == nil {
            location = await locate()
        }
        do {
            let fetched = try await placeRepository.fetchPlace(id: placeId, lat: location?.latitude, lon: location?.longitude)
            place = fetched
            verification = fetched.value2.verification
        } catch RepositoryError.notFound {
            errorMessage = "This place isn't on Cove anymore."
        } catch {
            print("❌ place fetch failed: \(error)")
            errorMessage = "Couldn't load this place. Please try again."
        }
        isLoading = false
    }

    func sendConfirmation() async throws -> Components.Schemas.Verification {
        try await placeRepository.confirmPlace(id: placeId)
    }
}
