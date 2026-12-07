//
//  ItemRepository.swift
//  Cove
//
//  Created by Daniel Cajiao on 5/18/26.
//

import Foundation

/// Abstraction over all item-catalogue reads.
///
/// ViewModels depend on this protocol rather than on a specific data source,
/// so a mock can stand in for the cove-api implementation in tests and previews.
protocol ItemRepository {
    /// Fetches up to `limit` items for Home's Popular items, best ranked first.
    func fetchHome(limit: Int) async throws -> [DiscoveryItem]

    /// Fetches an item's page from `GET /items/{id}`: its `ItemSummary` in
    /// `value1`, and its description, places and media in `value2`.
    ///
    /// - Throws: `RepositoryError.notFound` when no item exists for the given ID.
    func fetchItem(id: String) async throws -> Components.Schemas.ItemDetail

    /// Fetches items in the same category as `categoryId`, capped at `limit` results.
    ///
    /// Used by `ItemDetailViewModel` to populate the "similar items" shelf.
    /// Results may include the source item itself — callers are responsible for
    /// filtering it out if needed.
    func fetchSimilarItems(categoryId: String, limit: Int) async throws -> [DiscoveryItem]
}
