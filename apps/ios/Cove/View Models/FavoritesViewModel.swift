//
//  FavoritesViewModel.swift
//  Cove
//
//  Created by Daniel Cajiao on 4/18/26.
//

import FirebaseAuth

@MainActor
class FavoritesViewModel: ObservableObject {
    @Published var favorites: [DiscoveryItem] = []
    @Published var isLoading: Bool = false
    @Published var favoriteCount: Int = 0

    private let favoritesRepository: FavoritesRepository

    init(favoritesRepository: FavoritesRepository = CoveAPIFavoritesRepository()) {
        self.favoritesRepository = favoritesRepository
    }

    /// Loads the favorites from `GET /users/me/favorites`, which returns each
    /// item's `ItemSummary`, most recently favorited first.
    func fetchFavorites() async throws {
        guard let uid = Auth.auth().currentUser?.uid else {
            print("No user signed in")
            return
        }

        isLoading = true
        defer { isLoading = false }

        favorites = try await favoritesRepository.listFavorites(uid: uid)
        favoriteCount = favorites.count
    }
}
