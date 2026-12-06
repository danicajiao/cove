//
//  HomeRepository.swift
//  Cove
//

import Foundation

/// Abstraction over the directory reads Home makes around the user's location:
/// the city covering it (header photo), places near it ("Places near you") and
/// businesses to feature ("Businesses with purpose").
protocol HomeRepository {
    /// Fetches the city whose coverage contains the point.
    ///
    /// - Returns: The city, or `nil` when no city covers the point.
    func fetchNearestCity(lat: Double, lon: Double) async throws -> Components.Schemas.NearestCity?

    /// Fetches up to `limit` places near the point, nearest first.
    func fetchNearbyPlaces(lat: Double, lon: Double, limit: Int) async throws -> [Components.Schemas.NearbyPlace]

    /// Fetches up to `limit` businesses to feature, those with a place nearest the point first.
    func fetchFeaturedBusinesses(lat: Double, lon: Double, limit: Int) async throws -> [Components.Schemas.FeaturedBusiness]
}
