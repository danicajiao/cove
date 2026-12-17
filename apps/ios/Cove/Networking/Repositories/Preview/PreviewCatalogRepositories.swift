//
//  PreviewCatalogRepositories.swift
//  Cove
//

#if DEBUG
    import Foundation

    /// Sample items for previews, matching the Figma Mango Tree Coffee item
    /// views: Mafafas beans, carried by two Mango Tree cafés, South Pearl Street
    /// Market and Garage Sale Vintage, and an item by an unknown maker.
    enum PreviewCatalog {
        enum IDs {
            /// The Mafafas beans on South Pearl Street Market's preview page.
            static let mafafas = "f3000001-1234-0000-0000-000000000005"
            static let cami = "f3000001-1234-0000-0000-000000000020"
            static let garageSale = "f1000001-c0ff-0000-0000-000000000010"
        }

        private static let mangoTree = Components.Schemas.BusinessRef(id: PreviewDirectory.IDs.mangoTree, name: "Mango Tree Coffee")

        static let englewood = Components.Schemas.PlaceSummary(
            id: "f2000001-cafe-0000-0000-000000000020",
            name: "Mango Tree Coffee",
            _type: .cafe,
            city: "Englewood",
            state: "CO",
            operated_by: mangoTree,
            signals: []
        )

        static let littleton = Components.Schemas.PlaceSummary(
            id: "f2000001-cafe-0000-0000-000000000021",
            name: "Mango Tree Coffee",
            _type: .cafe,
            city: "Littleton",
            state: "CO",
            operated_by: mangoTree,
            signals: []
        )

        static let garageSaleVintage = Components.Schemas.PlaceSummary(
            id: "f2000001-cafe-0000-0000-000000000010",
            name: "Garage Sale Vintage",
            _type: .shop,
            kind: "Vintage & Bar",
            city: "Denver",
            state: "CO",
            operated_by: .init(id: IDs.garageSale, name: "Garage Sale Vintage"),
            signals: []
        )

        /// A bundled photo from `Preview Content` (development-only, not shipped), as a gallery image.
        private static func photo(_ name: String, role: Components.Schemas.ItemMedia.rolePayload) -> Components.Schemas.ItemMedia? {
            Bundle.main.url(forResource: name, withExtension: "jpg").map {
                let url = $0.absoluteString
                return .init(role: role, width: 390, height: 180, fit: .cover, thumb: url, sm: url, md: url, lg: url, xl: url)
            }
        }

        static let mafafas = Components.Schemas.ItemDetail(
            value1: .init(
                id: IDs.mafafas,
                name: "Mafafas, Mexico",
                category_id: PreviewDirectory.coffeeCategory,
                business: mangoTree,
                price_cents: 2000,
                sale_price_cents: 1800
            ),
            value2: .init(
                description: "Grown by smallholder farmers around Mafafas, a small town in Veracruz, Mexico, at about 1,350 meters. Roasted in Englewood.",
                signals: [],
                places: [
                    .init(value1: garageSaleVintage, value2: .init(distance_m: 640)),
                    .init(value1: PreviewDirectory.southPearlSummary, value2: .init(distance_m: 7200)),
                    .init(value1: englewood, value2: .init(distance_m: 11100)),
                    .init(value1: littleton, value2: .init(distance_m: 15400))
                ],
                media: [
                    photo("category-preview-food", role: .primary),
                    photo("category-preview-alcohol", role: .gallery)
                ].compactMap(\.self),
                verification: .preview(.business_verified, count: 6)
            )
        )

        static let cami = Components.Schemas.ItemDetail(
            value1: .init(id: IDs.cami, name: "Serena Lace Trim Cami", category_id: PreviewDirectory.coffeeCategory, price_cents: 3900),
            value2: .init(
                description: "A leopard-print satin cami with black lace trim, from one of the vintage vendors at Garage Sale Vintage.",
                signals: [],
                places: [.init(value1: garageSaleVintage, value2: .init(distance_m: 640))],
                media: [],
                verification: .preview(.community_added, count: 1)
            )
        )

        /// Mango Tree Coffee's other items, for More from Mango Tree Coffee.
        static let mangoTreeItems: [DiscoveryItem] = [
            .init(summary: mafafas.value1),
            .init(summary: .init(
                id: "f3000001-1234-0000-0000-000000000006",
                name: "Cold Brew",
                category_id: PreviewDirectory.coffeeCategory,
                business: mangoTree,
                price_cents: 400
            )),
            .init(summary: .init(
                id: "f3000001-1234-0000-0000-000000000021",
                name: "Mango Tree Hoodie",
                category_id: PreviewDirectory.coffeeCategory,
                business: mangoTree,
                price_cents: 3900
            ))
        ]

        /// Mango Tree Coffee running its two cafés, unlike `PreviewDirectory.mangoTree`.
        static let mangoTreeMaker = Components.Schemas.BusinessDetail(
            value1: PreviewDirectory.mangoTreeSummary,
            value2: .init(
                website_url: "https://mangotreecoffee.org",
                places: [
                    .init(value1: englewood, value2: .init(distance_m: 11100)),
                    .init(value1: littleton, value2: .init(distance_m: 15400))
                ],
                sells_at: [.init(value1: PreviewDirectory.southPearlSummary, value2: .init(schedule: "Sundays"))]
            )
        )

        static let categories: [Components.Schemas.CategoryNode] = [
            .init(id: "f4000001-ca7e-0000-0000-000000000000", name: "Coffee", path: "coffee", children: [
                .init(id: PreviewDirectory.coffeeCategory, name: "Whole Bean", path: "coffee.whole_bean")
            ])
        ]
    }

    /// `ItemRepository` that serves `PreviewCatalog` data.
    struct PreviewItemRepository: ItemRepository {
        func fetchHome(limit: Int) async throws -> [DiscoveryItem] {
            Array(PreviewCatalog.mangoTreeItems.prefix(limit))
        }

        func fetchItem(id: String, lat _: Double?, lon _: Double?) async throws -> Components.Schemas.ItemDetail {
            switch id {
            case PreviewCatalog.IDs.mafafas: PreviewCatalog.mafafas
            case PreviewCatalog.IDs.cami: PreviewCatalog.cami
            default: throw RepositoryError.notFound
            }
        }

        func fetchBusinessItems(businessId: String, limit: Int) async throws -> [DiscoveryItem] {
            businessId == PreviewDirectory.IDs.mangoTree ? Array(PreviewCatalog.mangoTreeItems.prefix(limit)) : []
        }

        func fetchCategories() async throws -> [Components.Schemas.CategoryNode] {
            PreviewCatalog.categories
        }

        /// Returns the item's verification with one more confirmation, after a moment.
        func confirmItem(id: String) async throws -> Components.Schemas.Verification {
            try await Task.sleep(for: .milliseconds(600))
            let item = try await fetchItem(id: id, lat: nil, lon: nil)
            return (item.value2.verification ?? .preview(.community_added, count: 0)).confirmedInPreview()
        }
    }

    /// `BusinessRepository` for item previews: Mango Tree Coffee runs its
    /// cafés here; other businesses come from `PreviewBusinessRepository`.
    struct PreviewMakerRepository: BusinessRepository {
        func fetchBusiness(id: String, lat: Double?, lon: Double?) async throws -> Components.Schemas.BusinessDetail {
            if id == PreviewDirectory.IDs.mangoTree { return PreviewCatalog.mangoTreeMaker }
            return try await PreviewBusinessRepository().fetchBusiness(id: id, lat: lat, lon: lon)
        }

        func confirmBusiness(id: String) async throws -> Components.Schemas.Verification {
            try await PreviewBusinessRepository().confirmBusiness(id: id)
        }
    }
#endif
