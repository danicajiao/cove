//
//  ItemDetailViewModel.swift
//
//  Created by Daniel Cajiao on 4/9/23.
//

import Foundation

class ItemDetailViewModel: ObservableObject {
    /// The item's page from `GET /items/{id}`.
    @Published var detail: Components.Schemas.ItemDetail?
    @Published var detailSelection: DetailSelection
    @Published var similarItems: [DiscoveryItem]

    private let itemRepository: ItemRepository

    enum DetailSelection {
        case description
        case about
    }

    /// The item's `ItemSummary`, as a card model.
    var item: DiscoveryItem? {
        detail.map { DiscoveryItem(summary: $0.value1) }
    }

    init(
        itemId: String,
        itemRepository: ItemRepository = CoveAPIItemRepository()
    ) {
        self.itemRepository = itemRepository
        detailSelection = .description
        similarItems = []

        Task {
            await fetchItem(itemId)
            if self.detail != nil {
                do {
                    try await fetchSimilarItems()
                } catch {
                    print("Error fetching similar items: \(error)")
                }
            }
        }
    }

    func fetchItem(_ id: String) async {
        do {
            let fetched = try await itemRepository.fetchItem(id: id)
            await MainActor.run { self.detail = fetched }
        } catch {
            print("Error fetching item: \(error)")
        }
    }

    func fetchSimilarItems() async throws {
        if !similarItems.isEmpty { return }
        guard let item else { return }

        let fetched = try await itemRepository.fetchSimilarItems(categoryId: item.categoryId, limit: 5)
        if fetched.isEmpty { return }

        await MainActor.run { self.similarItems = fetched }
    }
}
