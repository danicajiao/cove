//
//  HomeView.swift
//  Cove
//
//  Created by Daniel Cajiao on 2/16/22.
//

import SwiftUI

/// The Home tab, matching the Figma Home view: a header over the covering
/// city's photo with the rotating city badge, search, then Search by
/// category, Places near you, Featured, Popular items and Businesses with
/// purpose.
struct HomeView: View {
    @StateObject private var viewModel: HomeViewModel
    @EnvironmentObject private var favoritesStore: FavoritesStore
    @Environment(\.displayScale) private var displayScale

    @State private var search: String = ""

    /// - Parameter viewModel: For previews; Home makes its own by default.
    init(viewModel: HomeViewModel? = nil) {
        _viewModel = StateObject(wrappedValue: viewModel ?? HomeViewModel())
    }

    var body: some View {
        GeometryReader { proxy in
            ScrollView(showsIndicators: false) {
                VStack(spacing: Spacing.xl) {
                    HomeHeader(viewModel: viewModel, safeAreaTop: proxy.safeAreaInsets.top)

                    CustomTextField(
                        placeholder: "Search here",
                        text: $search,
                        returnKeyType: .search,
                        leftIcon: "magnifyingglass"
                    )
                    .anchorPreference(key: SearchFieldBoundsKey.self, value: .bounds) { $0 }
                    .padding(.horizontal, Spacing.xl)

                    CategoriesSection(viewModel: viewModel)
                    PlacesSection(viewModel: viewModel)

                    VStack(spacing: Spacing.lg) {
                        SectionHeader(title: "Featured")
                        PromotionalBanner(variant: .promo1)
                    }
                    .padding(.horizontal, Spacing.xl)

                    PopularItemsSection(viewModel: viewModel)
                    BusinessesSection(viewModel: viewModel)
                }
                .padding(.bottom, Spacing.xl)
                .backgroundPreferenceValue(SearchFieldBoundsKey.self, alignment: .top) { field in
                    // The photo runs from the top of the screen to the search
                    // field's vertical center, wherever the header puts the field.
                    GeometryReader { proxy in
                        if let field {
                            HeaderPhoto(image: viewModel.city?.image, isLoading: viewModel.isLoadingCity)
                                .frame(height: proxy[field].midY)
                                .clipped()
                                .visualEffect { content, proxy in
                                    // Pulling down past the top grows the photo from its
                                    // bottom edge, so it fills the gap instead of showing
                                    // the background, and the edge stays on the field.
                                    let pull = max(0, proxy.frame(in: .global).minY)
                                    return content.scaleEffect(1 + pull / proxy.size.height, anchor: .bottom)
                                }
                        }
                    }
                }
            }
            .ignoresSafeArea(edges: .top)
        }
        .background(Color.Colors.Backgrounds.primary.ignoresSafeArea(.all))
        .task {
            await viewModel.load(displayScale: displayScale)
            await favoritesStore.loadFavorites()
        }
    }
}

// MARK: - Header

/// Reports the search field's bounds so the city photo behind the header can
/// end at the field's vertical center.
private struct SearchFieldBoundsKey: PreferenceKey {
    static let defaultValue: Anchor<CGRect>? = nil

    static func reduce(value: inout Anchor<CGRect>?, nextValue: () -> Anchor<CGRect>?) {
        value = value ?? nextValue()
    }
}

/// The greeting, with the city badge overlapping its trailing edge. `HomeView`
/// draws the city photo behind it, down to the search field's center.
private struct HomeHeader: View {
    @ObservedObject var viewModel: HomeViewModel
    let safeAreaTop: CGFloat

    private static let badgeDiameter: CGFloat = 143

    var body: some View {
        HStack {
            // Re-reads the clock each minute so the greeting turns over at
            // 5am, noon and 5pm while Home stays open.
            TimelineView(.everyMinute) { context in
                Text(viewModel.greeting(at: context.date))
                    .textStyle(.headingLG)
                    .foregroundStyle(Color.Colors.Text.inverse)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .contentTransition(.opacity)
                    .animation(.easeOut(duration: 0.3), value: viewModel.greeting(at: context.date))
            }
        }
        .frame(height: 68)
        .overlay(alignment: .topTrailing) {
            if let badgeText = viewModel.badgeText {
                RotatingCityBadge(text: badgeText, diameter: Self.badgeDiameter)
                    // Figma sets it 31pt above the row and 31pt past its trailing edge.
                    .offset(x: 31, y: -31)
                    .transition(.opacity)
            }
        }
        .animation(.easeOut(duration: 0.3), value: viewModel.badgeText)
        .padding(.top, safeAreaTop + Spacing.xxxl)
        .padding(.horizontal, Spacing.xl)
        .frame(maxWidth: .infinity)
    }
}

/// The treatments Figma lays over every Home header photo. Each can be
/// switched off on its own.
struct HeaderPhotoEffects: OptionSet {
    let rawValue: Int

    /// Darkens the bottom toward brown so the greeting stays legible.
    static let gradient = HeaderPhotoEffects(rawValue: 1 << 0)
    /// Figma's multitone noise, for a little film texture.
    static let grain = HeaderPhotoEffects(rawValue: 1 << 1)

    static let all: HeaderPhotoEffects = [.gradient, .grain]
}

/// The covering city's photo, or a bundled street scene for cities without
/// one (and when the city's photo fails to load). A flat fill shows while the
/// city is looked up and its photo loads. It fills whatever frame it's given;
/// clip it to that frame, or a photo of another shape spills past it.
private struct HeaderPhoto: View {
    let image: Components.Schemas.ImageVariants?
    /// Whether the covering city is still being looked up.
    let isLoading: Bool
    var effects: HeaderPhotoEffects = .all

    private static let fallback = Image("HomeHeaderFallback")
    /// Figma's noise effect opacity.
    private static let grainOpacity = 0.15

    var body: some View {
        ZStack {
            // Fills.tertiary turns white in Dark Mode, which would hide the
            // white greeting.
            Color.Colors.Fills.tertiary
                .environment(\.colorScheme, .light)

            if !isLoading {
                loadedPhoto
                    .transition(.opacity)
            }
        }
        .animation(.easeOut(duration: 0.3), value: isLoading)
        .frame(maxWidth: .infinity)
        .clipped()
    }

    @ViewBuilder
    private var loadedPhoto: some View {
        if let url = image.flatMap({ URL(string: $0.lg) }) {
            AsyncImage(url: url, transaction: Transaction(animation: .easeOut(duration: 0.3))) { phase in
                switch phase {
                case let .success(photo):
                    treated(photo)
                case .failure:
                    treated(Self.fallback)
                default:
                    Color.clear
                }
            }
        } else {
            treated(Self.fallback)
        }
    }

    /// The photo with Figma's effects over it.
    private func treated(_ photo: Image) -> some View {
        ZStack {
            photo.resizable().scaledToFill()

            if effects.contains(.gradient) {
                LinearGradient(
                    stops: [
                        .init(color: Color.Colors.Brand.primary.opacity(0), location: 0.3),
                        .init(color: Color.Colors.Brand.primary.opacity(0.6), location: 0.78)
                    ],
                    startPoint: .top,
                    endPoint: .bottom
                )
                // Brand.primary turns light in Dark Mode; the photo should
                // still darken toward brown.
                .environment(\.colorScheme, .light)
            }

            if effects.contains(.grain) {
                FilmGrain()
                    .opacity(Self.grainOpacity)
            }
        }
    }
}

// MARK: - Sections

private struct CategoriesSection: View {
    @ObservedObject var viewModel: HomeViewModel

    var body: some View {
        VStack(spacing: Spacing.lg) {
            SectionHeader(title: "Search by category")
                .padding(.horizontal, Spacing.xl)

            if viewModel.isLoadingCategories {
                SectionPlaceholder(height: CategoryCard.size.height) { ProgressView() }
            } else if viewModel.categories.isEmpty {
                SectionPlaceholder(height: CategoryCard.size.height) { EmptySectionText(text: "No categories yet") }
            } else {
                ScrollView(.horizontal, showsIndicators: false) {
                    LazyHStack(spacing: Spacing.md) {
                        ForEach(viewModel.categories, id: \.id) { category in
                            CategoryCard(
                                category: category,
                                image: viewModel.categoryImages[category.path],
                                isLoadingImage: viewModel.isLoadingImage(for: category)
                            ) {
                                viewModel.recordCategoryTap(category)
                            }
                        }
                    }
                    .padding(.horizontal, Spacing.xl)
                }
            }
        }
    }
}

private struct PlacesSection: View {
    @ObservedObject var viewModel: HomeViewModel

    var body: some View {
        VStack(spacing: Spacing.lg) {
            SectionHeader(title: "Places near you")
                .padding(.horizontal, Spacing.xl)

            if viewModel.places.isEmpty {
                SectionPlaceholder(height: 120) {
                    if viewModel.isLoadingPlaces {
                        ProgressView()
                    } else {
                        EmptySectionText(text: "No places near you yet")
                    }
                }
            } else {
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(alignment: .top, spacing: Spacing.md) {
                        ForEach(viewModel.places, id: \.value1.id) { place in
                            PlaceCard(nearby: place)
                                .frame(width: 280)
                        }
                    }
                    .padding(.horizontal, Spacing.xl)
                    .padding(.vertical, Spacing.sm)
                }
                .padding(.vertical, -Spacing.sm)
            }
        }
    }
}

private struct PopularItemsSection: View {
    @ObservedObject var viewModel: HomeViewModel

    private let columns = Array(repeating: GridItem(.flexible(), spacing: Spacing.md, alignment: .top), count: 2)

    var body: some View {
        VStack(spacing: Spacing.lg) {
            SectionHeader(title: "Popular items")

            if viewModel.items.isEmpty {
                SectionPlaceholder(height: 120) {
                    if viewModel.isLoadingItems {
                        ProgressView()
                    } else {
                        EmptySectionText(text: "No items yet")
                    }
                }
            } else {
                LazyVGrid(columns: columns, spacing: Spacing.lg) {
                    ForEach(viewModel.items, id: \.id) { item in
                        ItemCard(item: item)
                    }
                }
            }
        }
        .padding(.horizontal, Spacing.xl)
    }
}

private struct BusinessesSection: View {
    @ObservedObject var viewModel: HomeViewModel

    var body: some View {
        VStack(spacing: Spacing.lg) {
            SectionHeader(title: "Businesses with purpose")
                .padding(.horizontal, Spacing.xl)

            if viewModel.businesses.isEmpty {
                SectionPlaceholder(height: 120) {
                    if viewModel.isLoadingBusinesses {
                        ProgressView()
                    } else {
                        EmptySectionText(text: "No businesses yet")
                    }
                }
            } else {
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(alignment: .top, spacing: Spacing.md) {
                        ForEach(viewModel.businesses, id: \.value1.id) { business in
                            BusinessCard(featured: business)
                                .frame(width: 330)
                        }
                    }
                    .padding(.horizontal, Spacing.xl)
                    .padding(.vertical, Spacing.sm)
                }
                .padding(.vertical, -Spacing.sm)
            }
        }
    }
}

/// A section's stand-in while it loads or when it has nothing to show.
private struct SectionPlaceholder<Content: View>: View {
    let height: CGFloat
    @ViewBuilder let content: Content

    var body: some View {
        content
            .frame(maxWidth: .infinity)
            .frame(height: height)
    }
}

private struct EmptySectionText: View {
    let text: String

    var body: some View {
        Text(text)
            .textStyle(.bodySM)
            .foregroundStyle(Color.Colors.Text.tertiary)
    }
}

#if DEBUG
    #Preview {
        NavigationStack {
            HomeView(viewModel: HomeViewModel(homeRepository: PreviewHomeRepository()))
        }
        .environmentObject(AppState())
        .environmentObject(FavoritesStore())
        .environmentObject(FollowStore())
    }
#endif
