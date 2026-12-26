//
//  HomeViewModel.swift
//  Cove
//
//  Created by Daniel Cajiao on 12/6/22.
//

import FirebaseAuth
import SwiftUI

@MainActor
class HomeViewModel: ObservableObject {
    /// How many places and businesses Home's scrolling rows show.
    static let rowLimit = 10
    /// How many popular items Home's grid shows.
    static let itemLimit = 4

    @Published var items = [DiscoveryItem]()
    @Published var isLoadingItems = false
    /// The city covering the user's location, for the header photo. `nil` outside
    /// every city, and before it loads.
    @Published var city: Components.Schemas.NearestCity?
    /// The sections around the user's location start out loading, so Home doesn't
    /// say there's nothing nearby while it's still finding the location.
    @Published var isLoadingCity = true
    /// The header badge, e.g. "DENVER, CO •". `nil` without the device's location
    /// or a reverse geocoding result, which hides the badge.
    @Published var badgeText: String?
    @Published var places = [Components.Schemas.NearbyPlace]()
    @Published var isLoadingPlaces = true
    @Published var businesses = [Components.Schemas.FeaturedBusiness]()
    @Published var isLoadingBusinesses = true
    @Published var categories = [Components.Schemas.RecommendedCategory]()
    @Published var categoryImages: [String: UIImage] = [:]
    @Published var isLoadingCategories = false
    @Published var isLoadingCategoryImages = false

    private var lastFetchTime: Date?
    private let cacheTimeout: TimeInterval = 300
    private let itemRepository: ItemRepository
    private let api: CoveAPIClient
    private let imageRepository: ImageRepository
    private let homeRepository: HomeRepository
    private let locationProvider: LocationProvider
    private var location: HomeLocation?

    init(
        itemRepository: ItemRepository = CoveAPIItemRepository(),
        api: CoveAPIClient = .shared,
        imageRepository: ImageRepository = CoveAPIImageRepository(),
        homeRepository: HomeRepository = CoveAPIHomeRepository(),
        locationProvider: LocationProvider? = nil
    ) {
        self.itemRepository = itemRepository
        self.api = api
        self.imageRepository = imageRepository
        self.homeRepository = homeRepository
        self.locationProvider = locationProvider ?? LocationProvider()
    }

    /// Loads every section. Categories and Popular items don't depend on the
    /// location, so they load while it's found. Sections already loaded are
    /// kept unless `forceRefresh` is set, which also locates again.
    func load(displayScale: CGFloat, forceRefresh: Bool = false) async {
        async let categories: Void = fetchCategories(displayScale: displayScale)
        async let items: Void = fetchItemsLogged(forceRefresh: forceRefresh)
        async let nearby: Void = fetchLocationSections(forceRefresh: forceRefresh)
        _ = await (categories, items, nearby)
    }

    private func fetchItemsLogged(forceRefresh: Bool) async {
        do {
            try await fetchItems(forceRefresh: forceRefresh)
        } catch {
            print("❌ fetchItems failed: \(error)")
        }
    }

    // MARK: - Greeting

    /// The greeting at `date`: the time of day, then the user's first name on
    /// the next line, e.g. "Good morning,\nDani". Guests and users without a
    /// name are "neighbor"; after midnight everyone is a "night owl" unless we
    /// know their name.
    func greeting(at date: Date) -> String {
        let hour = Calendar.current.component(.hour, from: date)
        let isLateNight = hour < 5
        let timeOfDay = switch hour {
        case 0 ..< 5: "Up late"
        case 5 ..< 12: "Good morning"
        case 12 ..< 17: "Good afternoon"
        default: "Good evening"
        }
        let firstName = Auth.auth().currentUser?.displayName?
            .split(separator: " ").first.map(String.init)
        let name = firstName.flatMap { $0.isEmpty ? nil : $0 } ?? (isLateNight ? "night owl" : "neighbor")
        return "\(timeOfDay),\n\(name)"
    }

    // MARK: - Location sections

    /// Finds the location, then loads the header city, the badge, places near
    /// you and businesses with purpose around it. If Home goes away partway,
    /// unfinished sections stay loading: the next appearance loads them again.
    private func fetchLocationSections(forceRefresh: Bool) async {
        if location == nil || forceRefresh {
            location = await locationProvider.currentLocation()
        }
        guard let location else { return }

        async let city: Void = fetchCity(at: location, forceRefresh: forceRefresh)
        async let badge: Void = fetchBadge(at: location, forceRefresh: forceRefresh)
        async let places: Void = fetchPlaces(at: location, forceRefresh: forceRefresh)
        async let businesses: Void = fetchBusinesses(at: location, forceRefresh: forceRefresh)
        _ = await (city, badge, places, businesses)
    }

    private func fetchCity(at location: HomeLocation, forceRefresh: Bool) async {
        guard city == nil || forceRefresh else { return }
        // Not set back to true here: outside every city the lookup runs on each
        // appearance, and the header would flash over the street photo.
        defer {
            if !Task.isCancelled { isLoadingCity = false }
        }
        do {
            city = try await homeRepository.fetchNearestCity(lat: location.latitude, lon: location.longitude)
        } catch {
            print("❌ fetchNearestCity failed: \(error)")
        }
    }

    /// The badge names the device's own city, so the fallback point gets none.
    private func fetchBadge(at location: HomeLocation, forceRefresh: Bool) async {
        guard badgeText == nil || forceRefresh else { return }
        guard !location.isFallback else {
            badgeText = nil
            return
        }
        let cityAndState = await locationProvider.cityAndState(latitude: location.latitude, longitude: location.longitude)
        badgeText = cityAndState.map { "\($0.uppercased()) •" }
    }

    private func fetchPlaces(at location: HomeLocation, forceRefresh: Bool) async {
        guard places.isEmpty || forceRefresh else { return }
        isLoadingPlaces = true
        defer { isLoadingPlaces = Task.isCancelled }
        do {
            places = try await homeRepository.fetchNearbyPlaces(
                lat: location.latitude,
                lon: location.longitude,
                limit: Self.rowLimit
            )
        } catch {
            print("❌ fetchNearbyPlaces failed: \(error)")
        }
    }

    private func fetchBusinesses(at location: HomeLocation, forceRefresh: Bool) async {
        guard businesses.isEmpty || forceRefresh else { return }
        isLoadingBusinesses = true
        defer { isLoadingBusinesses = Task.isCancelled }
        do {
            businesses = try await homeRepository.fetchFeaturedBusinesses(
                lat: location.latitude,
                lon: location.longitude,
                limit: Self.rowLimit
            )
        } catch {
            print("❌ fetchFeaturedBusinesses failed: \(error)")
        }
    }

    // MARK: - Categories

    /// Fetches the home shelf from `GET /recommendations/categories`: every level 1
    /// category, with the user's picks first, in server order. The cards show right
    /// away and shimmer while every card image downloads, then are revealed
    /// together, including cards off-screen in the lazy stack.
    ///
    /// - Parameter displayScale: Screen scale; images are requested at the card's
    ///   point size times this, so each device downloads only what it shows.
    func fetchCategories(displayScale: CGFloat) async {
        guard categories.isEmpty else { return }
        isLoadingCategories = true
        do {
            categories = try await api.recommendedCategories()
        } catch {
            print("❌ fetchCategories failed: \(error)")
        }
        isLoadingCategories = false
        await prefetchCategoryImages(for: categories, displayScale: displayScale)
    }

    /// Whether a category's card should shimmer. Every card with an image shimmers
    /// until the whole set has downloaded.
    func isLoadingImage(for category: Components.Schemas.RecommendedCategory) -> Bool {
        isLoadingCategoryImages && category.image_key != nil
    }

    private func prefetchCategoryImages(
        for categories: [Components.Schemas.RecommendedCategory],
        displayScale: CGFloat
    ) async {
        let width = Int((CategoryCard.size.width * displayScale).rounded(.up))
        let height = Int((CategoryCard.size.height * displayScale).rounded(.up))
        let keys = categories.reduce(into: [String: String]()) { keys, category in
            keys[category.path] = category.image_key
        }
        isLoadingCategoryImages = true
        let images = await ImagePreloader(imageRepository: imageRepository)
            .load(keys, width: width, height: height)
        withAnimation(.easeOut(duration: 0.25)) {
            categoryImages = images
            isLoadingCategoryImages = false
        }
    }

    /// Records a `category_tap` activity. Fire-and-forget — a failure here
    /// must never block navigation to the category results.
    func recordCategoryTap(_ category: Components.Schemas.RecommendedCategory) {
        Task {
            do {
                try await api.ingestActivity(activityType: .category_tap, categoryId: category.id)
            } catch {
                print("⚠️ category_tap activity failed: \(error)")
            }
        }
    }

    func fetchItems(forceRefresh: Bool = false) async throws {
        let cacheExpired = lastFetchTime.map { Date().timeIntervalSince($0) > cacheTimeout } ?? true
        guard items.isEmpty || forceRefresh || cacheExpired else { return }

        isLoadingItems = true
        defer { isLoadingItems = false }
        let fetched = try await itemRepository.fetchHome(limit: Self.itemLimit)

        if fetched.isEmpty {
            print("No items returned from request")
            return
        }

        items = fetched
        lastFetchTime = Date()
    }
}
