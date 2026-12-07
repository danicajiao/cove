//
//  PlaceViewModel.swift
//  Cove
//

import Foundation

/// Drives `PlaceView`: loads `GET /places/{id}` and exposes the place plus
/// load and error state.
@MainActor
class PlaceViewModel: ObservableObject {
    @Published private(set) var place: Components.Schemas.PlaceDetail?
    @Published private(set) var isLoading = false
    @Published private(set) var errorMessage: String?

    private let placeId: String
    private let placeRepository: PlaceRepository

    init(placeId: String, placeRepository: PlaceRepository = CoveAPIPlaceRepository()) {
        self.placeId = placeId
        self.placeRepository = placeRepository
    }

    /// Items available at the place, as `DiscoveryItem`s for `ItemCard`.
    var items: [DiscoveryItem] {
        place?.value2.items.map { DiscoveryItem(summary: $0.value1) } ?? []
    }

    func fetchPlace(forceRefresh: Bool = false) async {
        guard place == nil || forceRefresh else { return }
        isLoading = true
        errorMessage = nil
        do {
            place = try await placeRepository.fetchPlace(id: placeId)
        } catch RepositoryError.notFound {
            errorMessage = "This place isn't on Cove anymore."
        } catch {
            print("❌ place fetch failed: \(error)")
            errorMessage = "Couldn't load this place. Please try again."
        }
        isLoading = false
    }
}
