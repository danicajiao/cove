//
//  ItemDetailViewModel.swift
//
//  Created by Daniel Cajiao on 4/9/23.
//

import Foundation

/// Drives `ItemDetailView`: loads `GET /items/{id}` with the person's
/// location, then what its sections need, and works out which places and
/// items each section lists.
///
/// The layout depends on where the item was opened from:
/// - From a place (`fromPlaceId`): Viewing from (that place), More at this
///   location, Also available at (every other place).
/// - From anywhere else: {Maker} locations (the maker's own places with the
///   item), More from {maker}, Also available at (the other places). With an
///   unknown maker, or one that runs no places, only Also available at lists
///   places, and every place is there.
///
/// Every row shows up to `rowLimit`, and the view hides a section with nothing in it.
@MainActor
class ItemDetailViewModel: ObservableObject, DetailsConfirming {
    /// Most places or items a row shows.
    static let rowLimit = 4

    /// The item's page from `GET /items/{id}`.
    @Published private(set) var detail: Components.Schemas.ItemDetail?
    @Published private(set) var isLoading = false
    @Published private(set) var errorMessage: String?
    /// The maker's page, for its website and whether it runs any places.
    @Published private(set) var maker: Components.Schemas.BusinessDetail?
    /// The maker's newest items, which may include this one.
    @Published private(set) var makerItems: [DiscoveryItem] = []
    /// The place the item was opened from, for More at this location.
    @Published private(set) var originPlace: Components.Schemas.PlaceDetail?
    /// "Parent · Category" for the header, once the category tree has loaded.
    @Published private(set) var categoryPath: String?
    /// The badge and Verification Section, from the item's page and then from "Confirm details".
    @Published var verification: Components.Schemas.Verification?
    @Published var confirmation = ConfirmationState()

    let itemId: String
    /// The place the item was opened from; nil from anywhere else.
    let fromPlaceId: String?

    private let itemRepository: ItemRepository
    private let placeRepository: PlaceRepository
    private let businessRepository: BusinessRepository
    /// Where the person is, for the places' distances.
    private let locate: @MainActor () async -> HomeLocation

    init(
        itemId: String,
        fromPlaceId: String? = nil,
        itemRepository: ItemRepository = CoveAPIItemRepository(),
        placeRepository: PlaceRepository = CoveAPIPlaceRepository(),
        businessRepository: BusinessRepository = CoveAPIBusinessRepository(),
        locate: (@MainActor () async -> HomeLocation)? = nil
    ) {
        self.itemId = itemId
        self.fromPlaceId = fromPlaceId
        self.itemRepository = itemRepository
        self.placeRepository = placeRepository
        self.businessRepository = businessRepository
        if let locate {
            self.locate = locate
        } else {
            // Created here: LocationProvider is main-actor isolated, so it can't be a default argument.
            let locationProvider = LocationProvider()
            self.locate = { await locationProvider.currentLocation() }
        }
    }

    // MARK: - Loading

    /// Loads the item with distances from where the person is (the fallback
    /// point without permission, as Home does), then its sections.
    func fetch(forceRefresh: Bool = false) async {
        guard detail == nil || forceRefresh else { return }
        isLoading = true
        errorMessage = nil
        let location = await locate()
        do {
            let fetched = try await itemRepository.fetchItem(id: itemId, lat: location.latitude, lon: location.longitude)
            detail = fetched
            verification = fetched.value2.verification
            isLoading = false
            await fetchSections(for: fetched)
        } catch RepositoryError.notFound {
            errorMessage = "This item isn't on Cove anymore."
        } catch {
            print("❌ item fetch failed: \(error)")
            errorMessage = "Couldn't load this item. Please try again."
        }
        isLoading = false
    }

    /// Loads the maker, its items, the origin place and the category path at
    /// once. A section whose request fails stays hidden.
    private func fetchSections(for detail: Components.Schemas.ItemDetail) async {
        let makerId = detail.value1.business?.id
        async let maker: Void = fetchMaker(id: makerId)
        async let items: Void = fetchMakerItems(makerId: makerId)
        async let place: Void = fetchOriginPlace()
        async let category: Void = fetchCategoryPath(categoryId: detail.value1.category_id)
        _ = await (maker, items, place, category)
    }

    private func fetchMaker(id: String?) async {
        guard let id else { return }
        do {
            maker = try await businessRepository.fetchBusiness(id: id, lat: nil, lon: nil)
        } catch {
            print("⚠️ maker fetch failed: \(error)")
        }
    }

    /// The maker's items, for More from {maker}. Not needed from a place.
    private func fetchMakerItems(makerId: String?) async {
        guard let makerId, fromPlaceId == nil else { return }
        do {
            // One more than the row shows, since this item may be among them.
            makerItems = try await itemRepository.fetchBusinessItems(businessId: makerId, limit: Self.rowLimit + 1)
        } catch {
            print("⚠️ maker items fetch failed: \(error)")
        }
    }

    private func fetchOriginPlace() async {
        guard let fromPlaceId else { return }
        do {
            originPlace = try await placeRepository.fetchPlace(id: fromPlaceId, lat: nil, lon: nil)
        } catch {
            print("⚠️ origin place fetch failed: \(error)")
        }
    }

    private func fetchCategoryPath(categoryId: String) async {
        do {
            let tree = try await itemRepository.fetchCategories()
            categoryPath = Self.categoryTrail(to: categoryId, in: tree)?.suffix(2).joined(separator: " · ")
        } catch {
            print("⚠️ categories fetch failed: \(error)")
        }
    }

    /// The names from the top of the tree down to `id`, or nil when it isn't in the tree.
    static func categoryTrail(to id: String, in nodes: [Components.Schemas.CategoryNode]) -> [String]? {
        for node in nodes {
            if node.id == id { return [node.name] }
            if let trail = categoryTrail(to: id, in: node.children ?? []) {
                return [node.name] + trail
            }
        }
        return nil
    }

    // MARK: - Verification

    func sendConfirmation() async throws -> Components.Schemas.Verification {
        try await itemRepository.confirmItem(id: itemId)
    }

    // MARK: - Header

    /// The item's `ItemSummary`, as a card model.
    var item: DiscoveryItem? {
        detail.map { DiscoveryItem(summary: $0.value1) }
    }

    /// The carousel's photos, the primary first.
    var media: [Components.Schemas.ItemMedia] {
        let all = detail?.value2.media ?? []
        return all.filter { $0.role == .primary } + all.filter { $0.role != .primary }
    }

    /// The note after the price: the place it was opened from, or the old price
    /// on sale, or the only place that has it.
    var priceNote: String? {
        if let place = viewingFrom {
            return Self.atPlace(place.value1)
        }
        if let item, item.salePrice != nil {
            return "On sale · was $\(Int(item.price))"
        }
        if places.count == 1, let place = places.first {
            return Self.atPlace(place.value1)
        }
        return nil
    }

    /// "at Mango Tree Coffee · Englewood, CO".
    private static func atPlace(_ place: Components.Schemas.PlaceSummary) -> String {
        "at " + [place.name, place.area].compactMap(\.self).joined(separator: " · ")
    }

    /// The maker's website, for the Business website row.
    var makerWebsite: String? {
        maker?.value2.website_url
    }

    // MARK: - Sections

    /// Every place that has the item, nearest first.
    var places: [Components.Schemas.ItemPlace] {
        detail?.value2.places ?? []
    }

    private var makerId: String? {
        detail?.value1.business?.id
    }

    /// Whether the maker runs any place (whether or not it has this item).
    /// Before the maker's page loads, whether it runs one of this item's places.
    private var makerRunsPlaces: Bool {
        guard let makerId else { return false }
        if let maker {
            return !maker.value2.places.isEmpty
        }
        return places.contains { $0.value1.operated_by?.id == makerId }
    }

    /// Whether the page shows the maker's sections ({Maker} locations, More from {maker}).
    private var showsMakerSections: Bool {
        fromPlaceId == nil && makerRunsPlaces
    }

    /// Viewing from: the place the item was opened from, with its distance.
    var viewingFrom: Components.Schemas.ItemPlace? {
        guard let fromPlaceId else { return nil }
        if let place = places.first(where: { $0.value1.id == fromPlaceId }) {
            return place
        }
        return originPlace.map { .init(value1: $0.value1, value2: .init()) }
    }

    /// More at this location: the origin place's other items.
    var moreAtThisLocation: [DiscoveryItem] {
        guard let originPlace else { return [] }
        return Array(
            originPlace.value2.items
                .map { DiscoveryItem(summary: $0.value1) }
                .filter { $0.id != itemId }
                .prefix(Self.rowLimit)
        )
    }

    /// {Maker} locations: the places the maker runs that have the item.
    var makerLocations: [Components.Schemas.ItemPlace] {
        guard showsMakerSections, let makerId else { return [] }
        return Array(places.filter { $0.value1.operated_by?.id == makerId }.prefix(Self.rowLimit))
    }

    /// More from {maker}: the maker's other items.
    var moreFromMaker: [DiscoveryItem] {
        guard showsMakerSections else { return [] }
        return Array(makerItems.filter { $0.id != itemId }.prefix(Self.rowLimit))
    }

    /// Also available at: from a place, every other place; otherwise the places
    /// the maker doesn't run, or every place when there are no maker sections.
    var alsoAvailableAt: [Components.Schemas.ItemPlace] {
        let listed: [Components.Schemas.ItemPlace] = if let fromPlaceId {
            places.filter { $0.value1.id != fromPlaceId }
        } else if showsMakerSections, let makerId {
            places.filter { $0.value1.operated_by?.id != makerId }
        } else {
            places
        }
        return Array(listed.prefix(Self.rowLimit))
    }
}
