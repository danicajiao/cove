//
//  CoveAPIItemRepository.swift
//
//  Created by Daniel Cajiao on 5/18/26.
//

import Foundation

/// `ItemRepository` implementation backed by the cove-api gateway.
///
/// Calls `GET /discovery` for list feeds and `GET /items/{id}` for detail.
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

    func fetchItem(id: String) async throws -> Components.Schemas.ItemDetail {
        do {
            return try await api.item(id: id)
        } catch CoveAPIError.unexpectedStatus(404) {
            throw RepositoryError.notFound
        }
    }

    /// Returns items from the general discovery feed.
    ///
    /// The cove-api discovery endpoint does not yet support UUID-based category
    /// filtering (it accepts ltree path strings, not UUIDs). Until category
    /// path lookup is added, this returns top-scored items from the full feed —
    /// a reasonable fallback for the "similar items" shelf.
    func fetchSimilarItems(categoryId _: String, limit: Int) async throws -> [DiscoveryItem] {
        let results = try await api.discovery(limit: limit)
        return results.prefix(limit).map { DiscoveryItem(summary: $0.value1) }
    }
}
