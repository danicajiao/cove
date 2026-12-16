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
    /// `value1`, and its description, places and media in `value2`. With a
    /// point, each place has its distance and the nearest comes first.
    ///
    /// - Throws: `RepositoryError.notFound` when no item exists for the given ID.
    func fetchItem(id: String, lat: Double?, lon: Double?) async throws -> Components.Schemas.ItemDetail

    /// Fetches up to `limit` of a business's items, newest first, for "More
    /// from {business}" on the item view. Empty for an unknown business.
    func fetchBusinessItems(businessId: String, limit: Int) async throws -> [DiscoveryItem]

    /// Fetches the category tree, for an item's category path ("Coffee · Whole Bean").
    func fetchCategories() async throws -> [Components.Schemas.CategoryNode]

    /// Records that the signed-in person confirms the item's details
    /// ("Confirm details") and returns its new verification.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest, and
    ///   `RepositoryError.notFound` when the item doesn't exist or isn't listed.
    func confirmItem(id: String) async throws -> Components.Schemas.Verification
}
