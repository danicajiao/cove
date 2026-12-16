//
//  CoveAPIItemRepository.swift
//
//  Created by Daniel Cajiao on 5/18/26.
//

import Foundation

/// `ItemRepository` implementation backed by the cove-api gateway.
///
/// Calls `GET /discovery` for list feeds, `GET /items/{id}` for detail and
/// `GET /items?business_id=` for a business's items, and
/// `POST /items/{id}/confirmations` for "Confirm details".
/// Image URLs arrive pre-signed in the same payload, so views never need to
/// call the image repository separately for item images.
final class CoveAPIItemRepository: ItemRepository {
    // MARK: - Properties

    private let api: CoveAPIClient

    // MARK: - Init

    init(api: CoveAPIClient = .shared) {
        self.api = api
    }

    // MARK: - ItemRepository

    func fetchHome(limit: Int) async throws -> [DiscoveryItem] {
        let results = try await api.discovery(limit: limit)
        // Also capped here, for a cove-catalog that predates `limit` and returns 25.
        return results.prefix(limit).map { DiscoveryItem(summary: $0.value1) }
    }

    func fetchItem(id: String, lat: Double?, lon: Double?) async throws -> Components.Schemas.ItemDetail {
        do {
            return try await api.item(id: id, lat: lat, lon: lon)
        } catch CoveAPIError.unexpectedStatus(404) {
            throw RepositoryError.notFound
        }
    }

    func fetchBusinessItems(businessId: String, limit: Int) async throws -> [DiscoveryItem] {
        try await api.items(businessId: businessId, limit: limit).map { DiscoveryItem(summary: $0) }
    }

    func fetchCategories() async throws -> [Components.Schemas.CategoryNode] {
        try await api.categories()
    }

    func confirmItem(id: String) async throws -> Components.Schemas.Verification {
        do {
            return try await api.confirmItem(id: id)
        } catch CoveAPIError.unexpectedStatus(404) {
            throw RepositoryError.notFound
        }
    }
}
