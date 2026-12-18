//
//  FollowRepository.swift
//  Cove
//

import Foundation

/// What a person can follow: a business or a place, by ID.
enum FollowTarget: Hashable {
    case business(id: String)
    case place(id: String)

    var id: String {
        switch self {
        case let .business(id), let .place(id): id
        }
    }
}

/// Durable reads and writes for follows. `FollowStore` keeps the in-memory
/// state and the optimistic updates; this protocol only talks to the backend.
protocol FollowRepository {
    /// The IDs of every business and place the signed-in user follows. Empty
    /// when they follow nothing.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest.
    func followedIds() async throws -> Set<String>

    /// Follows a business or a place. Following one already followed succeeds.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest.
    func follow(_ target: FollowTarget) async throws

    /// Unfollows a business or a place. Unfollowing one not followed succeeds.
    ///
    /// - Throws: `CoveAPIError.accountRequired` for a guest.
    func unfollow(_ target: FollowTarget) async throws
}
