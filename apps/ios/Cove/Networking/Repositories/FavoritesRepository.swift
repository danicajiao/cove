//
//  FavoritesRepository.swift
//  Cove
//
//  Created by Daniel Cajiao on 5/18/26.
//

import Foundation

/// Abstraction over favorites list persistence.
///
/// This protocol handles only the durable read/write operations.
/// Optimistic UI updates (toggling the heart icon before the write completes)
/// remain the responsibility of `FavoritesStore`, which coordinates between
/// in-memory state and this repository.
///
/// **Ordering:** `listFavorites(uid:)` returns items most recently favorited first.
protocol FavoritesRepository {
    /// Returns the given user's favorited items, each as its `ItemSummary`.
    ///
    /// Returns an empty array when the user has no favorites — never throws
    /// for an empty list.
    ///
    /// - Parameter uid: The Firebase Auth UID of the user whose favorites to fetch.
    func listFavorites(uid: String) async throws -> [DiscoveryItem]

    /// Records an item as a favourite for the given user.
    ///
    /// Implementations should be idempotent — calling `add` for an already-favorited
    /// item should succeed without creating a duplicate record.
    ///
    /// - Parameters:
    ///   - itemId: The ID of the item to favourite.
    ///   - categoryId: The category the item belongs to (required for hydration queries).
    ///   - uid: The Firebase Auth UID of the user favouriting the item.
    func add(itemId: String, categoryId: String, uid: String) async throws

    /// Removes an item from the given user's favourites.
    ///
    /// Implementations should be idempotent — calling `remove` for an item that is
    /// not currently favourited should succeed silently.
    ///
    /// - Parameters:
    ///   - itemId: The ID of the item to un-favourite.
    ///   - uid: The Firebase Auth UID of the user un-favouriting the item.
    func remove(itemId: String, uid: String) async throws
}
