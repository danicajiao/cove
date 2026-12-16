//
//  PlaceRepository.swift
//  Cove
//

import Foundation

/// Abstraction over place reads, for the place view.
///
/// Returns the gateway's `PlaceDetail`: the place's location, the business
/// that operates it (`operated_by`), the operator's signals, the items sold
/// there, for a market its vendors, and the operator's other places.
protocol PlaceRepository {
    /// Fetches a place by its ID. With `lat` and `lon`, the operator's other
    /// places have their distances from that point, nearest first.
    ///
    /// - Throws: `RepositoryError.notFound` when the place doesn't exist or is inactive.
    func fetchPlace(id: String, lat: Double?, lon: Double?) async throws -> Components.Schemas.PlaceDetail

    /// Records that the signed-in person confirms the place's details
    /// ("Confirm details") and returns its new verification.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest, and
    ///   `RepositoryError.notFound` when the place doesn't exist.
    func confirmPlace(id: String) async throws -> Components.Schemas.Verification
}
