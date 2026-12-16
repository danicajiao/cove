//
//  CoveAPIPlaceRepository.swift
//  Cove
//

import Foundation

/// `PlaceRepository` backed by the cove-api gateway (`GET /places/{id}` and
/// `POST /places/{id}/confirmations`).
final class CoveAPIPlaceRepository: PlaceRepository {
    private let api: CoveAPIClient

    init(api: CoveAPIClient = .shared) {
        self.api = api
    }

    func fetchPlace(id: String, lat: Double?, lon: Double?) async throws -> Components.Schemas.PlaceDetail {
        do {
            return try await api.place(id: id, lat: lat, lon: lon)
        } catch CoveAPIError.unexpectedStatus(404) {
            throw RepositoryError.notFound
        }
    }

    func confirmPlace(id: String) async throws -> Components.Schemas.Verification {
        do {
            return try await api.confirmPlace(id: id)
        } catch CoveAPIError.unexpectedStatus(404) {
            throw RepositoryError.notFound
        }
    }
}
