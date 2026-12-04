//
//  CoveAPIPlaceRepository.swift
//  Cove
//

import Foundation

/// `PlaceRepository` backed by the cove-api gateway (`GET /places/{id}`).
final class CoveAPIPlaceRepository: PlaceRepository {
    private let api: CoveAPIClient

    init(api: CoveAPIClient = .shared) {
        self.api = api
    }

    func fetchPlace(id: String) async throws -> Components.Schemas.PlaceDetail {
        do {
            return try await api.place(id: id)
        } catch CoveAPIError.unexpectedStatus(404) {
            throw RepositoryError.notFound
        }
    }
}
