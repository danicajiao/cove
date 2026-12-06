//
//  CoveAPIHomeRepository.swift
//  Cove
//

import Foundation

/// `HomeRepository` backed by the cove-api gateway (`GET /cities/nearest`,
/// `GET /places` and `GET /businesses`).
final class CoveAPIHomeRepository: HomeRepository {
    private let api: CoveAPIClient

    init(api: CoveAPIClient = .shared) {
        self.api = api
    }

    func fetchNearestCity(lat: Double, lon: Double) async throws -> Components.Schemas.NearestCity? {
        try await api.nearestCity(lat: lat, lon: lon)
    }

    func fetchNearbyPlaces(lat: Double, lon: Double, limit: Int) async throws -> [Components.Schemas.NearbyPlace] {
        try await api.nearbyPlaces(lat: lat, lon: lon, limit: limit)
    }

    func fetchFeaturedBusinesses(lat: Double, lon: Double, limit: Int) async throws -> [Components.Schemas.FeaturedBusiness] {
        try await api.featuredBusinesses(lat: lat, lon: lon, limit: limit)
    }
}
