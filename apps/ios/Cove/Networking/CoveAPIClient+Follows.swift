//
//  CoveAPIClient+Follows.swift
//  Cove
//

import Foundation

/// cove-user follows through the gateway: the businesses and places a person
/// follows. Guests get `CoveAPIError.accountRequired`.
extension CoveAPIClient {
    /// Lists the businesses and places the user follows, from `GET /users/me/follows`.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest.
    func follows() async throws -> Components.Schemas.FollowsResponse {
        let response = try await client.getFollows()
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

    /// Follows a business or a place via `POST /users/me/follows`. Pass exactly one ID.
    ///
    /// Idempotent: a 409 (already following) is treated as success. A 404 means
    /// the business or place doesn't exist, or is the fallback business "Other".
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest.
    func addFollow(businessId: String? = nil, placeId: String? = nil) async throws {
        let response = try await client.addFollow(body: .json(.init(business_id: businessId, place_id: placeId)))
        switch response {
        case .noContent:
            return
        case .badRequest:
            throw CoveAPIError.unexpectedStatus(400)
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case .forbidden:
            throw CoveAPIError.accountRequired
        case .notFound:
            throw CoveAPIError.unexpectedStatus(404)
        case .conflict:
            // Already following — treat as success.
            return
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }

    /// Unfollows a business or a place via `DELETE /users/me/follows/{entityId}`.
    ///
    /// Idempotent: a 404 (not following) is treated as success.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest.
    func removeFollow(entityId: String) async throws {
        let response = try await client.removeFollow(path: .init(entityId: entityId))
        switch response {
        case .noContent:
            return
        case .unauthorized:
            throw CoveAPIError.unexpectedStatus(401)
        case .forbidden:
            throw CoveAPIError.accountRequired
        case .notFound:
            // Not following — treat as success.
            return
        case let .undocumented(statusCode, _):
            throw CoveAPIError.unexpectedStatus(statusCode)
        }
    }
}
