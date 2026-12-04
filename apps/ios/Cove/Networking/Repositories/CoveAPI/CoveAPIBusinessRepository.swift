//
//  CoveAPIBusinessRepository.swift
//  Cove
//

import Foundation

/// `BusinessRepository` backed by the cove-api gateway (`GET /businesses/{id}`).
final class CoveAPIBusinessRepository: BusinessRepository {
    private let api: CoveAPIClient

    init(api: CoveAPIClient = .shared) {
        self.api = api
    }

    func fetchBusiness(id: String) async throws -> Components.Schemas.BusinessDetail {
        do {
            return try await api.business(id: id)
        } catch CoveAPIError.unexpectedStatus(404) {
            throw RepositoryError.notFound
        }
    }
}
