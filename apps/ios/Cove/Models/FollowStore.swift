//
//  FollowStore.swift
//  Cove
//

import FirebaseAuth

/// Global store of the businesses and places the signed-in user follows, so a
/// follow made on one screen shows on every other.
///
/// Like `FavoritesStore`, it updates `followedIds` before the write finishes
/// and puts it back if the write fails. Reads and writes go through a
/// `FollowRepository`.
@MainActor
final class FollowStore: ObservableObject {
    @Published private(set) var followedIds: Set<String> = []
    /// Targets with a write in flight. Their buttons ignore taps until it ends.
    @Published private(set) var pendingIds: Set<String> = []
    /// How far each business's and place's follower count has moved through
    /// follows (+1) and unfollows (-1) made in the app since launch, by ID.
    /// A page adds the change since it read its count, so the count agrees
    /// with the Follow button. Kept across sign-out: the writes still happened.
    @Published private(set) var countChanges: [String: Int] = [:]

    private var authListener: AuthStateDidChangeListenerHandle?
    private let repository: FollowRepository

    init(repository: FollowRepository = CoveAPIFollowRepository()) {
        self.repository = repository
        authListener = Auth.auth().addStateDidChangeListener { [weak self] _, user in
            Task { @MainActor in
                if let user, !user.isAnonymous {
                    await self?.loadFollows()
                } else {
                    self?.followedIds = []
                }
            }
        }
    }

    deinit {
        if let authListener {
            Auth.auth().removeStateDidChangeListener(authListener)
        }
    }

    func isFollowing(_ target: FollowTarget) -> Bool {
        followedIds.contains(target.id)
    }

    func isPending(_ target: FollowTarget) -> Bool {
        pendingIds.contains(target.id)
    }

    /// See `countChanges`; 0 when nothing has changed.
    func countChange(for target: FollowTarget) -> Int {
        countChanges[target.id, default: 0]
    }

    func loadFollows() async {
        // Guests can't follow; the gateway would answer 403.
        guard let user = Auth.auth().currentUser, !user.isAnonymous else {
            followedIds = []
            return
        }
        do {
            followedIds = try await repository.followedIds()
        } catch {
            print("Error loading follows: \(error)")
        }
    }

    /// Follows unless already following. Used to retry a guest's follow after
    /// sign-up: they may log in to an account that already follows it, where a
    /// toggle would unfollow.
    func follow(_ target: FollowTarget) async {
        await loadFollows()
        guard !isFollowing(target) else { return }
        await toggle(target)
    }

    func toggle(_ target: FollowTarget) async {
        guard Auth.auth().currentUser != nil, !pendingIds.contains(target.id) else { return }
        pendingIds.insert(target.id)
        defer { pendingIds.remove(target.id) }

        let wasFollowing = followedIds.contains(target.id)
        if wasFollowing {
            followedIds.remove(target.id)
        } else {
            followedIds.insert(target.id)
        }
        countChanges[target.id, default: 0] += wasFollowing ? -1 : 1

        do {
            if wasFollowing {
                try await repository.unfollow(target)
            } else {
                try await repository.follow(target)
            }
        } catch {
            print("Error toggling follow: \(error)")
            if wasFollowing {
                followedIds.insert(target.id)
            } else {
                followedIds.remove(target.id)
            }
            countChanges[target.id, default: 0] += wasFollowing ? 1 : -1
        }
    }
}
