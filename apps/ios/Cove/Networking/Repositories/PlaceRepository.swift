//
//  PlaceRepository.swift
//  Cove
//

import Foundation

/// Abstraction over place reads, for the place view.
///
/// Returns the gateway's `PlaceDetail`: the place's location, the business
/// that operates it (`operated_by`), the operator's signals, the items sold
/// there and, for a market, its vendors.
protocol PlaceRepository {
    /// Fetches a place by its ID.
    ///
    /// - Throws: `RepositoryError.notFound` when the place doesn't exist or is inactive.
    func fetchPlace(id: String) async throws -> Components.Schemas.PlaceDetail
}
