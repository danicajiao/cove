//
//  BusinessRepository.swift
//  Cove
//

import Foundation

/// Abstraction over business reads, for the business view.
///
/// Returns the gateway's `BusinessDetail`: the business profile, its signals,
/// the places it operates ("Their locations") and the places where it is a
/// vendor (`sells_at`, "Also available at"), nearest first with a location.
protocol BusinessRepository {
    /// Fetches a business by its ID. With `lat` and `lon`, each of its places
    /// has its distance from that point and both lists are nearest first.
    ///
    /// - Throws: `RepositoryError.notFound` when the business doesn't exist, is
    ///   inactive, or is the fallback business "Other", which has no page.
    func fetchBusiness(id: String, lat: Double?, lon: Double?) async throws -> Components.Schemas.BusinessDetail

    /// Records that the signed-in person confirms the business's details
    /// ("Confirm details") and returns its new verification.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest, and
    ///   `RepositoryError.notFound` when the business doesn't exist.
    func confirmBusiness(id: String) async throws -> Components.Schemas.Verification
}
