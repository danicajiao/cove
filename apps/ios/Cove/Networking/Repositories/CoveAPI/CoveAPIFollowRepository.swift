//
//  CoveAPIFollowRepository.swift
//  Cove
//

import Foundation

/// `FollowRepository` backed by the cove-api gateway → cove-user:
/// `GET /users/me/follows`, `POST /users/me/follows` and
/// `DELETE /users/me/follows/{entityId}`. Following twice (409) and
/// unfollowing something not followed (404) count as success.
final class CoveAPIFollowRepository: FollowRepository {
    private let api: CoveAPIClient

    init(api: CoveAPIClient = .shared) {
        self.api = api
    }

    func followedIds() async throws -> Set<String> {
        let follows = try await api.follows()
        return Set(follows.businesses.map(\.value1.id) + follows.places.map(\.value1.id))
    }

    func follow(_ target: FollowTarget) async throws {
        switch target {
        case let .business(id): try await api.addFollow(businessId: id)
        case let .place(id): try await api.addFollow(placeId: id)
        }
    }

    func unfollow(_ target: FollowTarget) async throws {
        try await api.removeFollow(entityId: target.id)
    }
}
