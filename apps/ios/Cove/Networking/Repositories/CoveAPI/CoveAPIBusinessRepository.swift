//
//  CoveAPIBusinessRepository.swift
//  Cove
//

import Foundation

/// `BusinessRepository` backed by the cove-api gateway (`GET /businesses/{id}`
/// and `POST /businesses/{id}/confirmations`).
final class CoveAPIBusinessRepository: BusinessRepository {
    private let api: CoveAPIClient

    init(api: CoveAPIClient = .shared) {
        self.api = api
    }

    func fetchBusiness(id: String, lat: Double?, lon: Double?) async throws -> Components.Schemas.BusinessDetail {
        do {
            return try await api.business(id: id, lat: lat, lon: lon)
        } catch CoveAPIError.unexpectedStatus(404) {
            throw RepositoryError.notFound
        }
    }

    func confirmBusiness(id: String) async throws -> Components.Schemas.Verification {
        do {
            return try await api.confirmBusiness(id: id)
        } catch CoveAPIError.unexpectedStatus(404) {
            throw RepositoryError.notFound
        }
    }
}
