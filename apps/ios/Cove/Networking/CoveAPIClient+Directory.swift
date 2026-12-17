//
//  CoveAPIClient+Directory.swift
//  Cove
//

import Foundation

/// cove-directory through the gateway: businesses, places, cities, and
/// confirmations ("Confirm details") of business, place and item pages.
extension CoveAPIClient {
    // MARK: - Businesses

    /// Fetches business detail from `GET /businesses/{id}`.
    ///
    /// Returns business profile fields, trust signals, the places this
    /// business operates and the places where it is a vendor. With a point,
    /// each place has its distance and both lists are nearest first.
    ///
    /// - Parameters:
    ///   - id: Business UUID string.
    ///   - lat: Latitude in decimal degrees. Send with `lon`, or neither.
    ///   - lon: Longitude in decimal degrees. Send with `lat`, or neither.
    func business(id: String, lat: Double? = nil, lon: Double? = nil) async throws -> Components.Schemas.BusinessDetail {
        let response = try await client.getBusiness(path: .init(id: id), query: .init(lat: lat, lon: lon))
        switch response {
        case let .ok(okResult):
            return try okResult.body.json
        case .badRequest:
            throw CoveAPIError.unexpectedStatus(400)
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case .notFound:
            throw CoveAPIError.unexpectedStatus(404)
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }

    /// Lists businesses to feature from `GET /businesses`, for Home's
    /// "Businesses with purpose". With a point, the nearest come first.
    ///
    /// - Parameters:
    ///   - lat: Latitude in decimal degrees. Send with `lon`, or neither.
    ///   - lon: Longitude in decimal degrees. Send with `lat`, or neither.
    ///   - limit: Most results to return (1–50). When `nil` the gateway returns 10.
    func featuredBusinesses(
        lat: Double? = nil,
        lon: Double? = nil,
        limit: Int? = nil
    ) async throws -> [Components.Schemas.FeaturedBusiness] {
        let response = try await client.listFeaturedBusinesses(query: .init(lat: lat, lon: lon, limit: limit))
        switch response {
        case let .ok(okResult):
            return try okResult.body.json.businesses
        case .badRequest:
            throw CoveAPIError.unexpectedStatus(400)
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }

    // MARK: - Places

    /// Fetches place detail from `GET /places/{id}`.
    ///
    /// Returns location, trust signals, the items sold at this place, its
    /// vendors and the operator's other places. With a point, each other
    /// location has its distance and the nearest comes first.
    ///
    /// - Parameters:
    ///   - id: Place UUID string.
    ///   - lat: Latitude in decimal degrees. Send with `lon`, or neither.
    ///   - lon: Longitude in decimal degrees. Send with `lat`, or neither.
    func place(id: String, lat: Double? = nil, lon: Double? = nil) async throws -> Components.Schemas.PlaceDetail {
        let response = try await client.getPlace(path: .init(id: id), query: .init(lat: lat, lon: lon))
        switch response {
        case let .ok(okResult):
            return try okResult.body.json
        case .badRequest:
            throw CoveAPIError.unexpectedStatus(400)
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case .notFound:
            throw CoveAPIError.unexpectedStatus(404)
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }

    /// Lists places near a point from `GET /places`, nearest first, for Home's
    /// "Places near you".
    ///
    /// - Parameters:
    ///   - lat: Latitude in decimal degrees.
    ///   - lon: Longitude in decimal degrees.
    ///   - limit: Most results to return (1–50). When `nil` the gateway returns 10.
    func nearbyPlaces(lat: Double, lon: Double, limit: Int? = nil) async throws -> [Components.Schemas.NearbyPlace] {
        let response = try await client.listNearbyPlaces(query: .init(lat: lat, lon: lon, limit: limit))
        switch response {
        case let .ok(okResult):
            return try okResult.body.json.places
        case .badRequest:
            throw CoveAPIError.unexpectedStatus(400)
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }

    // MARK: - Confirmations

    /// Confirms a business's details via `POST /businesses/{id}/confirmations`
    /// and returns its new verification. Confirming again moves the date and
    /// doesn't raise the count.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest, and
    ///   `CoveAPIError.unexpectedStatus(404)` for an unknown business.
    func confirmBusiness(id: String) async throws -> Components.Schemas.Verification {
        let response = try await client.confirmBusiness(path: .init(id: id))
        switch response {
        case let .ok(okResult):
            return try okResult.body.json
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case .forbidden:
            throw CoveAPIError.accountRequired
        case .notFound:
            throw CoveAPIError.unexpectedStatus(404)
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }

    /// Confirms a place's details via `POST /places/{id}/confirmations` and
    /// returns its new verification.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest, and
    ///   `CoveAPIError.unexpectedStatus(404)` for an unknown place.
    func confirmPlace(id: String) async throws -> Components.Schemas.Verification {
        let response = try await client.confirmPlace(path: .init(id: id))
        switch response {
        case let .ok(okResult):
            return try okResult.body.json
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case .forbidden:
            throw CoveAPIError.accountRequired
        case .notFound:
            throw CoveAPIError.unexpectedStatus(404)
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }

    /// Confirms an item's details via `POST /items/{id}/confirmations` and
    /// returns its new verification. The gateway sends this one to
    /// cove-directory, which stores every confirmation.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest, and
    ///   `CoveAPIError.unexpectedStatus(404)` for an unknown or unlisted item.
    func confirmItem(id: String) async throws -> Components.Schemas.Verification {
        let response = try await client.confirmItem(path: .init(id: id))
        switch response {
        case let .ok(okResult):
            return try okResult.body.json
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case .forbidden:
            throw CoveAPIError.accountRequired
        case .notFound:
            throw CoveAPIError.unexpectedStatus(404)
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }

    // MARK: - Cities

    /// Fetches the city covering a point from `GET /cities/nearest`, for the
    /// Home header's photo.
    ///
    /// - Returns: The covering city, or `nil` when no city covers the point (404).
    func nearestCity(lat: Double, lon: Double) async throws -> Components.Schemas.NearestCity? {
        let response = try await client.getNearestCity(query: .init(lat: lat, lon: lon))
        switch response {
        case let .ok(okResult):
            return try okResult.body.json
        case .notFound:
            return nil
        case .badRequest:
            throw CoveAPIError.unexpectedStatus(400)
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }
}
