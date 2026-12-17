//
//  ItemDetailView.swift
//
//  Created by Daniel Cajiao on 5/8/22.
//

import SwiftUI

/// An item's page, matching the Figma item views (Mango Tree Coffee, from a
/// business and from a place): a photo carousel, the Item Header, Rating &
/// Reviews, rows of places and items, and More details.
///
/// Opened from a place (`fromPlaceId`), the rows are Viewing from, More at
/// this location and Also available at. From anywhere else they're {Maker}
/// locations, More from {maker} and Also available at. A row with nothing in
/// it is hidden with its header. `ItemDetailViewModel` works out what each
/// row lists.
///
/// The header's badge and the Verification Section at the top of More
/// details show the item's verification level, with "Confirm details".
struct ItemDetailView: View {
    @StateObject private var viewModel: ItemDetailViewModel

    init(
        itemId: String,
        fromPlaceId: String? = nil,
        itemRepository: ItemRepository = CoveAPIItemRepository(),
        placeRepository: PlaceRepository = CoveAPIPlaceRepository(),
        businessRepository: BusinessRepository = CoveAPIBusinessRepository(),
        locate: (@MainActor () async -> HomeLocation)? = nil
    ) {
        _viewModel = StateObject(wrappedValue: ItemDetailViewModel(
            itemId: itemId,
            fromPlaceId: fromPlaceId,
            itemRepository: itemRepository,
            placeRepository: placeRepository,
            businessRepository: businessRepository,
            locate: locate
        ))
    }

    var body: some View {
        Group {
            if let item = viewModel.item {
                ItemDetailContent(item: item, viewModel: viewModel)
            } else {
                DetailLoadState(isLoading: viewModel.isLoading || viewModel.errorMessage == nil, errorMessage: viewModel.errorMessage) {
                    await viewModel.fetch(forceRefresh: true)
                }
            }
        }
        .task { await viewModel.fetch() }
    }
}

private struct ItemDetailContent: View {
    let item: DiscoveryItem
    @ObservedObject var viewModel: ItemDetailViewModel

    /// The carousel's height; the content sheet overlaps its bottom by `Radius.xl`.
    private static let photoHeight: CGFloat = 340

    /// The top safe area, which the scroll view ignores.
    @State private var topInset: CGFloat = 0

    var body: some View {
        ZStack(alignment: .top) {
            ScrollView {
                VStack(spacing: 0) {
                    ItemPhotoCarousel(photos: photos)
                        .frame(height: Self.photoHeight)
                        .background(Color.Colors.Fills.image.padding(.top, -1000))

                    VStack(spacing: Spacing.xl) {
                        VStack(spacing: Spacing.md) {
                            header
                            RatingReviews()
                        }
                        .padding(.horizontal, Spacing.xl)

                        sections

                        SectionRule()
                        moreDetails
                    }
                    .padding(.top, Spacing.xxxl)
                    .padding(.bottom, Spacing.xl)
                    .frame(maxWidth: .infinity)
                    .background(
                        UnevenRoundedRectangle(topLeadingRadius: Radius.xl, topTrailingRadius: Radius.xl, style: .continuous)
                            .fill(Color.Colors.Fills.inverse)
                            .padding(.bottom, -1000)
                    )
                    .padding(.top, -Radius.xl)
                }
            }
            .ignoresSafeArea(edges: .top)
            // The scroll view runs under the status bar, so the room includes it.
            .scrollsToVerification(room: topInset + VerificationScroll.roomBelowTopBar)

            HStack {
                BackButton()
                Spacer()
                ShareButton(text: item.name)
            }
            .padding(.horizontal, Spacing.xl)
        }
        .background(Color.Colors.Fills.inverse.ignoresSafeArea())
        .onGeometryChange(for: CGFloat.self) { $0.safeAreaInsets.top } action: { topInset = $0 }
        .navigationBarHidden(true)
    }

    // MARK: - Header

    /// The carousel's slot: the photo height by the widest iPhone, so one size
    /// covers every screen.
    private static let photoSlot = CGSize(width: 440, height: photoHeight)

    /// Every photo in `media`, or the item's primary photo when the gallery is empty.
    private var photos: [CarouselPhoto] {
        let gallery = viewModel.media.compactMap { media in
            media.url(forSlot: Self.photoSlot).map { CarouselPhoto(url: $0, mode: media.contentMode) }
        }
        if !gallery.isEmpty { return gallery }
        guard let image = item.image, let url = image.url(forSlot: Self.photoSlot) else { return [] }
        return [CarouselPhoto(url: url, mode: image.contentMode)]
    }

    private var header: some View {
        ItemHeader(
            name: item.name,
            badge: viewModel.verification?.badgeLevel,
            business: item.madeBy,
            businessId: item.business?.id,
            category: viewModel.categoryPath,
            price: "$\(Int(item.salePrice ?? item.price))",
            isOnSale: item.salePrice != nil,
            priceNote: viewModel.priceNote,
            description: viewModel.detail?.value2.description
        )
    }

    // MARK: - Sections

    @ViewBuilder
    private var sections: some View {
        if let fromPlaceId = viewModel.fromPlaceId {
            placeSection(title: "Viewing from", places: [viewModel.viewingFrom].compactMap(\.self), link: nil)
            itemSection(title: "More at this location", items: viewModel.moreAtThisLocation, fromPlaceId: fromPlaceId)
            placeSection(title: "Also available at", places: viewModel.alsoAvailableAt)
        } else {
            placeSection(title: "\(item.madeBy) locations", places: viewModel.makerLocations)
            itemSection(title: "More from \(item.madeBy)", items: viewModel.moreFromMaker)
            placeSection(title: "Also available at", places: viewModel.alsoAvailableAt)
        }
    }

    /// A row of compact place cards after a rule, or nothing without places.
    /// One place fills the width; more are 320 pt wide so the next one peeks in.
    @ViewBuilder
    private func placeSection(title: String, places: [Components.Schemas.ItemPlace], link: String? = "Map") -> some View {
        if !places.isEmpty {
            SectionRule()
            VStack(spacing: Spacing.lg) {
                SectionHeader(title: title, navigationText: link)
                    .padding(.horizontal, Spacing.xl)

                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: Spacing.md) {
                        ForEach(places, id: \.value1.id) { place in
                            PlaceCard(place: place.value1, distanceM: place.value2.distance_m)
                                .containerRelativeFrame(.horizontal) { width, _ in
                                    let full = width - Spacing.xl * 2
                                    return places.count == 1 ? full : min(320, full)
                                }
                        }
                    }
                    .padding(.horizontal, Spacing.xl)
                }
                .scrollClipDisabled()
                .scrollDisabled(places.count < 2)
            }
        }
    }

    /// A row of item cards after a rule, or nothing without items.
    @ViewBuilder
    private func itemSection(title: String, items: [DiscoveryItem], fromPlaceId: String? = nil) -> some View {
        if !items.isEmpty {
            SectionRule()
            VStack(spacing: Spacing.lg) {
                SectionHeader(title: title)
                    .padding(.horizontal, Spacing.xl)

                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(alignment: .top, spacing: Spacing.md) {
                        ForEach(items) { item in
                            ItemCard(item: item, fromPlaceId: fromPlaceId)
                                .frame(width: 175)
                        }
                    }
                    .padding(.horizontal, Spacing.xl)
                }
                .scrollClipDisabled()
            }
        }
    }

    // MARK: - More details

    private var moreDetails: some View {
        VStack(alignment: .leading, spacing: 0) {
            Text("More details")
                .textStyle(.bodyLG)
                .foregroundStyle(Color.Colors.Text.primary)

            PageVerificationSection(page: .item(makerName: item.business?.name), viewModel: viewModel)

            if let website = MoreDetailsRow.website(viewModel.makerWebsite), let url = website.url {
                if viewModel.verification != nil {
                    Rectangle()
                        .fill(Color.Colors.Fills.quinary)
                        .frame(height: 1)
                }

                VStack(alignment: .leading, spacing: Spacing.xs) {
                    Text("Business website")
                        .textStyle(.bodySM)
                        .foregroundStyle(Color.Colors.Text.tertiary)
                    Link(destination: url) {
                        Text(website.value)
                            .textStyle(.bodyMD)
                            .foregroundStyle(Color.Colors.Brand.accent)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.vertical, 14)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, Spacing.xl)
    }
}

/// The item's photos, paged sideways, with page dots (Figma Indicator) when
/// there's more than one. Without photos it shows the item placeholder.
private struct ItemPhotoCarousel: View {
    let photos: [CarouselPhoto]

    @State private var page = 0

    var body: some View {
        Group {
            if photos.isEmpty {
                ItemImagePlaceholder(symbolSize: 56)
            } else {
                TabView(selection: $page) {
                    ForEach(Array(photos.enumerated()), id: \.offset) { index, photo in
                        ItemPhoto(photo: photo)
                            .tag(index)
                    }
                }
                .tabViewStyle(.page(indexDisplayMode: .never))
            }
        }
        .visualEffect { content, proxy in
            // Pulling down past the top grows the photo from its bottom edge, as
            // Home's header photo does, so it fills the gap instead of showing the
            // background, and the edge stays under the sheet's rounded corners.
            // The page dots sit outside the effect and keep their size.
            let pull = max(0, proxy.frame(in: .global).minY)
            return content.scaleEffect(1 + pull / proxy.size.height, anchor: .bottom)
        }
        .overlay(alignment: .bottom) {
            if photos.count > 1 {
                PageDots(count: photos.count, current: page)
                    // 12 pt above the content sheet, which overlaps the photo by 16 pt.
                    .padding(.bottom, Radius.xl + Spacing.md)
            }
        }
    }
}

/// A carousel photo's URL and how to draw it.
private struct CarouselPhoto {
    let url: URL
    let mode: ContentMode
}

/// One photo over `fills/image`: a photo fills its page and a cutout is shown
/// whole, as its fit says, with the colour around it and while it loads. If it
/// fails, the item placeholder.
private struct ItemPhoto: View {
    let photo: CarouselPhoto

    var body: some View {
        Color.Colors.Fills.image
            .overlay {
                AsyncImage(url: photo.url) { phase in
                    switch phase {
                    case let .success(image):
                        image
                            .resizable()
                            .aspectRatio(contentMode: photo.mode)
                    case .failure:
                        ItemImagePlaceholder(symbolSize: 56)
                    default:
                        ProgressView()
                    }
                }
            }
            .clipped()
            .accessibilityHidden(true)
    }
}

/// 4 pt dots 4 pt apart: the current page in `fills/primary`, the others at 20%.
private struct PageDots: View {
    let count: Int
    let current: Int

    var body: some View {
        HStack(spacing: Spacing.xs) {
            ForEach(0 ..< count, id: \.self) { index in
                Circle()
                    .fill(Color.Colors.Fills.primary)
                    .opacity(index == current ? 1 : 0.2)
                    .frame(width: 4, height: 4)
            }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Photo \(current + 1) of \(count)")
    }
}

private extension Components.Schemas.ItemMedia {
    /// As `ImageVariants.contentMode`.
    var contentMode: ContentMode {
        fit == .contain ? .fit : .fill
    }

    /// As `ImageVariants.url(forSlot:)`, up to `xl`.
    func url(forSlot slot: CGSize, scale: CGFloat = UITraitCollection.current.displayScale) -> URL? {
        let longSide = ImageSizing.longSide(for: slot, width: width, height: height, mode: contentMode, scale: scale)
        return ImageSizing.pick([(200, thumb), (400, sm), (800, md), (1600, lg), (3200, xl)], longSide: longSide)
    }
}

#if DEBUG
    #Preview("From a business") {
        TabNavigationStack {
            ItemDetailView(
                itemId: PreviewCatalog.IDs.mafafas,
                itemRepository: PreviewItemRepository(),
                placeRepository: PreviewPlaceRepository(),
                businessRepository: PreviewMakerRepository(),
                locate: { .fallback }
            )
        }
        .environmentObject(AppState())
        .environmentObject(FavoritesStore())
    }

    #Preview("From a place") {
        TabNavigationStack {
            ItemDetailView(
                itemId: PreviewCatalog.IDs.mafafas,
                fromPlaceId: PreviewDirectory.IDs.southPearl,
                itemRepository: PreviewItemRepository(),
                placeRepository: PreviewPlaceRepository(),
                businessRepository: PreviewMakerRepository(),
                locate: { .fallback }
            )
        }
        .environmentObject(AppState())
        .environmentObject(FavoritesStore())
    }

    #Preview("Unknown maker") {
        TabNavigationStack {
            ItemDetailView(
                itemId: PreviewCatalog.IDs.cami,
                itemRepository: PreviewItemRepository(),
                placeRepository: PreviewPlaceRepository(),
                businessRepository: PreviewMakerRepository(),
                locate: { .fallback }
            )
        }
        .environmentObject(AppState())
        .environmentObject(FavoritesStore())
    }
#endif
