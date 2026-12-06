//
//  PreviewDirectoryRepositories.swift
//  Cove
//

#if DEBUG
    import Foundation

    /// Sample directory data for previews, matching the South Pearl Street Market
    /// seed (`000009_seed_south_pearl_market`) and the Figma market and business views.
    enum PreviewDirectory {
        enum IDs {
            static let southPearl = "f2000001-cafe-0000-0000-000000000005"
            static let jarman = "f1000001-c0ff-0000-0000-000000000005"
            static let mangoTree = "f1000001-c0ff-0000-0000-000000000006"
            static let bonfire = "f1000001-c0ff-0000-0000-000000000007"
        }

        static let coloradoGrown = Components.Schemas.Signal(
            code: "colorado_grown",
            name: "Colorado-grown",
            weight: 2,
            status: .verified
        )

        static let southPearl = Components.Schemas.PlaceDetail(
            id: IDs.southPearl,
            name: "South Pearl Street Market",
            description: "Farmers market on Sundays from 9am to 1pm, May to November, selling food grown, raised or made in Colorado.",
            _type: .market,
            trust_score: 2,
            city: "Denver",
            state: "CO",
            address: "1400 and 1500 blocks of S Pearl St, between E Iowa Ave and E Arkansas Ave",
            website_url: "https://southpearlstreet.com",
            operated_by: .init(id: IDs.jarman, name: "Jarman and Co"),
            signals: [coloradoGrown],
            items: [
                .init(id: "f3000001-1234-0000-0000-000000000005", name: "Mafafas beans", price_cents: 1800),
                .init(id: "f3000001-1234-0000-0000-000000000006", name: "Cold Brew", price_cents: 500),
                .init(id: "f3000001-1234-0000-0000-000000000007", name: "Chupacabra Burrito", price_cents: 1200)
            ],
            vendors: [
                .init(
                    id: IDs.bonfire,
                    name: "Bonfire Burritos",
                    tier: .verified_business,
                    city: "Denver",
                    state: "CO",
                    schedule: "Sundays",
                    signals: []
                ),
                .init(
                    id: IDs.mangoTree,
                    name: "Mango Tree Coffee",
                    tier: .verified_business,
                    city: "Englewood",
                    state: "CO",
                    schedule: "Sundays",
                    signals: []
                )
            ]
        )

        static let jarman = Components.Schemas.BusinessDetail(
            id: IDs.jarman,
            name: "Jarman and Co",
            description: "Denver events company that organizes South Pearl Street Market, a Sunday farmers market in Platt Park.",
            _type: .organization,
            tier: .verified_business,
            trust_score: 2,
            city: "Denver",
            state: "CO",
            website_url: "https://jarmanandcoevents.com",
            signals: [coloradoGrown],
            places: [.init(id: IDs.southPearl, name: "South Pearl Street Market", _type: "market")],
            sells_at: []
        )

        static let mangoTree = Components.Schemas.BusinessDetail(
            id: IDs.mangoTree,
            name: "Mango Tree Coffee",
            description: "Coffee roaster selling whole bean coffee and cold brew at South Pearl Street Market on Sundays.",
            _type: .organization,
            tier: .verified_business,
            trust_score: 0,
            city: "Englewood",
            state: "CO",
            signals: [],
            places: [],
            sells_at: [.init(id: IDs.southPearl, name: "South Pearl Street Market", _type: "market", schedule: "Sundays")]
        )

        static let bonfire = Components.Schemas.BusinessDetail(
            id: IDs.bonfire,
            name: "Bonfire Burritos",
            description: "Burrito maker selling at South Pearl Street Market on Sundays.",
            _type: .organization,
            tier: .verified_business,
            trust_score: 0,
            city: "Denver",
            state: "CO",
            signals: [],
            places: [],
            sells_at: [.init(id: IDs.southPearl, name: "South Pearl Street Market", _type: "market", schedule: "Sundays")]
        )
    }

    /// `PlaceRepository` that serves `PreviewDirectory` data.
    struct PreviewPlaceRepository: PlaceRepository {
        func fetchPlace(id: String) async throws -> Components.Schemas.PlaceDetail {
            guard id == PreviewDirectory.IDs.southPearl else { throw RepositoryError.notFound }
            return PreviewDirectory.southPearl
        }
    }

    /// `BusinessRepository` that serves `PreviewDirectory` data.
    struct PreviewBusinessRepository: BusinessRepository {
        func fetchBusiness(id: String) async throws -> Components.Schemas.BusinessDetail {
            switch id {
            case PreviewDirectory.IDs.jarman: PreviewDirectory.jarman
            case PreviewDirectory.IDs.mangoTree: PreviewDirectory.mangoTree
            case PreviewDirectory.IDs.bonfire: PreviewDirectory.bonfire
            default: throw RepositoryError.notFound
            }
        }
    }

    /// `HomeRepository` with a Denver city (no photo), two nearby places and
    /// two featured businesses, as in the Figma Home view.
    struct PreviewHomeRepository: HomeRepository {
        func fetchNearestCity(lat _: Double, lon _: Double) async throws -> Components.Schemas.NearestCity? {
            .init(id: "f6000001-c171-0000-0000-000000000001", name: "Denver", state: "CO", distance_m: 1200)
        }

        func fetchNearbyPlaces(lat _: Double, lon _: Double, limit _: Int) async throws -> [Components.Schemas.NearbyPlace] {
            [
                .init(
                    id: "f2000001-cafe-0000-0000-000000000010",
                    name: "Garage Sale Vintage",
                    _type: .shop,
                    kind: "Vintage & Bar",
                    city: "Denver",
                    state: "CO",
                    description: "Vintage from 40+ local vendors, with a taco and tequila bar.",
                    distance_m: 400,
                    signals: [PreviewDirectory.coloradoGrown]
                ),
                .init(
                    id: "f2000001-cafe-0000-0000-000000000016",
                    name: "Patagonia",
                    _type: .shop,
                    kind: "Store",
                    city: "Denver",
                    state: "CO",
                    description: "Patagonia’s Denver store on Walnut Street in RiNo.",
                    distance_m: 2100,
                    signals: []
                )
            ]
        }

        func fetchFeaturedBusinesses(lat _: Double, lon _: Double, limit _: Int) async throws -> [Components.Schemas.FeaturedBusiness] {
            [
                .init(
                    id: PreviewDirectory.IDs.mangoTree,
                    name: "Mango Tree Coffee",
                    kind: "Roaster",
                    city: "Englewood",
                    state: "CO",
                    description: "A nonprofit-owned roaster whose profits all go to MANNA Worldwide.",
                    signals: [PreviewDirectory.coloradoGrown]
                ),
                .init(
                    id: PreviewDirectory.IDs.bonfire,
                    name: "Bonfire Burritos",
                    kind: "Burritos",
                    city: "Golden",
                    state: "CO",
                    description: "Breakfast burritos hand-rolled in Golden and Wheat Ridge.",
                    signals: []
                )
            ]
        }
    }
#endif
