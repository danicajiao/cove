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
            static let mangoTreeEnglewood = "f2000001-cafe-0000-0000-000000000006"
            static let mangoTreeLittleton = "f2000001-cafe-0000-0000-000000000007"
        }

        static let coloradoGrown = Components.Schemas.Signal(
            code: "colorado_grown",
            name: "Colorado-grown",
            weight: 2,
            status: .verified
        )

        static let southPearlSummary = Components.Schemas.PlaceSummary(
            id: IDs.southPearl,
            name: "South Pearl Street Market",
            _type: .market,
            city: "Denver",
            state: "CO",
            description: "Farmers market on Sundays from 9am to 1pm, May to November, selling food grown, raised or made in Colorado.",
            operated_by: .init(id: IDs.jarman, name: "Jarman and Co"),
            signals: [coloradoGrown]
        )

        static let jarmanSummary = Components.Schemas.BusinessSummary(
            id: IDs.jarman,
            name: "Jarman and Co",
            _type: .organization,
            kind: "Events",
            tier: .verified_business,
            city: "Denver",
            state: "CO",
            description: "Denver events company that organizes South Pearl Street Market, a Sunday farmers market in Platt Park.",
            signals: [coloradoGrown]
        )

        static let mangoTreeSummary = Components.Schemas.BusinessSummary(
            id: IDs.mangoTree,
            name: "Mango Tree Coffee",
            _type: .organization,
            kind: "Roaster",
            tier: .verified_business,
            city: "Englewood",
            state: "CO",
            description: "Coffee roaster selling whole bean coffee and cold brew at South Pearl Street Market on Sundays.",
            signals: []
        )

        static let bonfireSummary = Components.Schemas.BusinessSummary(
            id: IDs.bonfire,
            name: "Bonfire Burritos",
            _type: .organization,
            kind: "Burritos",
            tier: .verified_business,
            city: "Denver",
            state: "CO",
            description: "Burrito maker selling at South Pearl Street Market on Sundays.",
            signals: []
        )

        static let mangoTreeEnglewoodSummary = Components.Schemas.PlaceSummary(
            id: IDs.mangoTreeEnglewood,
            name: "Mango Tree Coffee",
            _type: .cafe,
            city: "Englewood",
            state: "CO",
            description: "Café and roastery on South Broadway in Englewood.",
            operated_by: .init(id: IDs.mangoTree, name: "Mango Tree Coffee"),
            signals: []
        )

        static let mangoTreeLittletonSummary = Components.Schemas.PlaceSummary(
            id: IDs.mangoTreeLittleton,
            name: "Mango Tree Coffee",
            _type: .cafe,
            city: "Littleton",
            state: "CO",
            description: "Café on South Prince Street in downtown Littleton.",
            operated_by: .init(id: IDs.mangoTree, name: "Mango Tree Coffee"),
            signals: []
        )

        /// Mango Tree's Englewood café, with Littleton as its other location
        /// at the Figma mock-up's distance (9.6 mi from Denver Union Station).
        static let mangoTreeEnglewood = Components.Schemas.PlaceDetail(
            value1: mangoTreeEnglewoodSummary,
            value2: .init(
                address: "3498 S Broadway",
                website_url: "https://mangotreecoffee.org",
                follower_count: 412,
                items: [],
                vendors: [],
                other_locations: [.init(value1: mangoTreeLittletonSummary, value2: .init(distance_m: 15450))],
                verification: .preview(.business_verified, count: 5)
            )
        )

        /// Mango Tree's Littleton café, with Englewood as its other location
        /// at the Figma mock-up's distance (6.9 mi).
        static let mangoTreeLittleton = Components.Schemas.PlaceDetail(
            value1: mangoTreeLittletonSummary,
            value2: .init(
                address: "5624 S Prince St",
                website_url: "https://mangotreecoffee.org",
                follower_count: 95,
                items: [],
                vendors: [],
                other_locations: [.init(value1: mangoTreeEnglewoodSummary, value2: .init(distance_m: 11100))],
                verification: .preview(.community_verified, count: 4)
            )
        )

        /// A category UUID for the sample items, so favoriting them records one.
        static let coffeeCategory = "f4000001-ca7e-0000-0000-000000000001"

        static let southPearl = Components.Schemas.PlaceDetail(
            value1: southPearlSummary,
            value2: .init(
                address: "1400 and 1500 blocks of S Pearl St, between E Iowa Ave and E Arkansas Ave",
                website_url: "https://southpearlstreet.com",
                follower_count: 2400,
                items: [
                    .init(value1: .init(
                        id: "f3000001-1234-0000-0000-000000000005",
                        name: "Mafafas beans",
                        category_id: coffeeCategory,
                        business: .init(id: IDs.mangoTree, name: "Mango Tree Coffee"),
                        price_cents: 1800,
                        sale_price_cents: 1500
                    ), value2: .init()),
                    .init(value1: .init(
                        id: "f3000001-1234-0000-0000-000000000006",
                        name: "Cold Brew",
                        category_id: coffeeCategory,
                        business: .init(id: IDs.mangoTree, name: "Mango Tree Coffee"),
                        price_cents: 500
                    ), value2: .init()),
                    .init(value1: .init(
                        id: "f3000001-1234-0000-0000-000000000007",
                        name: "Chupacabra Burrito (Grab & Go)",
                        category_id: coffeeCategory,
                        price_cents: 1200
                    ), value2: .init())
                ],
                vendors: [
                    .init(value1: bonfireSummary, value2: .init(schedule: "Sundays")),
                    .init(value1: mangoTreeSummary, value2: .init(schedule: "Sundays", note: "Booth 12"))
                ],
                distance_m: 7240,
                hours: .init(
                    weekly: [.init(day: .sun, opens: "09:00", closes: "13:00")],
                    season: .init(from_month: 5, to_month: 11)
                ),
                verification: .preview(.community_added, count: 2)
            )
        )

        static let jarman = Components.Schemas.BusinessDetail(
            value1: jarmanSummary,
            value2: .init(
                website_url: "https://jarmanandcoevents.com",
                follower_count: 1342,
                places: [.init(value1: southPearlSummary, value2: .init(distance_m: 7240))],
                sells_at: [],
                verification: .preview(.community_added, count: 2)
            )
        )

        static let mangoTree = Components.Schemas.BusinessDetail(
            value1: mangoTreeSummary,
            value2: .init(
                follower_count: 1,
                places: [],
                sells_at: [.init(value1: southPearlSummary, value2: .init(schedule: "Sundays", distance_m: 7240))],
                verification: .preview(.business_verified, count: 3)
            )
        )

        static let bonfire = Components.Schemas.BusinessDetail(
            value1: bonfireSummary,
            value2: .init(
                places: [],
                sells_at: [.init(value1: southPearlSummary, value2: .init(schedule: "Sundays", distance_m: 7240))],
                verification: .preview(.community_verified, count: 23)
            )
        )
    }

    extension Components.Schemas.Verification {
        /// A verification for previews, last confirmed two days ago when anyone has.
        static func preview(_ level: levelPayload, count: Int, mine: Bool = false) -> Self {
            .init(
                level: level,
                confirmation_count: count,
                last_confirmed_at: count > 0 ? Date.now.addingTimeInterval(-2 * 24 * 60 * 60) : nil,
                confirmed_by_me: mine
            )
        }

        /// What confirming returns: one more counted confirmation (none when
        /// already confirmed), made now, and the level that follows from it.
        func confirmedInPreview() -> Self {
            let count = confirmed_by_me ? confirmation_count : confirmation_count + 1
            let newLevel: levelPayload = level == .business_verified ? level : (count >= 3 ? .community_verified : .community_added)
            return .init(level: newLevel, confirmation_count: count, last_confirmed_at: .now, confirmed_by_me: true)
        }
    }

    /// `PlaceRepository` that serves `PreviewDirectory` data.
    struct PreviewPlaceRepository: PlaceRepository {
        func fetchPlace(id: String, lat _: Double?, lon _: Double?) async throws -> Components.Schemas.PlaceDetail {
            switch id {
            case PreviewDirectory.IDs.southPearl: PreviewDirectory.southPearl
            case PreviewDirectory.IDs.mangoTreeEnglewood: PreviewDirectory.mangoTreeEnglewood
            case PreviewDirectory.IDs.mangoTreeLittleton: PreviewDirectory.mangoTreeLittleton
            default: throw RepositoryError.notFound
            }
        }

        /// Returns the place's verification with one more confirmation, after a moment.
        func confirmPlace(id: String) async throws -> Components.Schemas.Verification {
            try await Task.sleep(for: .milliseconds(600))
            let place = try await fetchPlace(id: id, lat: nil, lon: nil)
            return (place.value2.verification ?? .preview(.community_added, count: 0)).confirmedInPreview()
        }
    }

    /// `BusinessRepository` that serves `PreviewDirectory` data.
    struct PreviewBusinessRepository: BusinessRepository {
        func fetchBusiness(id: String, lat _: Double?, lon _: Double?) async throws -> Components.Schemas.BusinessDetail {
            switch id {
            case PreviewDirectory.IDs.jarman: PreviewDirectory.jarman
            case PreviewDirectory.IDs.mangoTree: PreviewDirectory.mangoTree
            case PreviewDirectory.IDs.bonfire: PreviewDirectory.bonfire
            default: throw RepositoryError.notFound
            }
        }

        /// Returns the business's verification with one more confirmation, after a moment.
        func confirmBusiness(id: String) async throws -> Components.Schemas.Verification {
            try await Task.sleep(for: .milliseconds(600))
            let business = try await fetchBusiness(id: id, lat: nil, lon: nil)
            return (business.value2.verification ?? .preview(.community_added, count: 0)).confirmedInPreview()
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
                    value1: .init(
                        id: "f2000001-cafe-0000-0000-000000000010",
                        name: "Garage Sale Vintage",
                        _type: .shop,
                        kind: "Vintage & Bar",
                        city: "Denver",
                        state: "CO",
                        description: "Vintage from 40+ local vendors, with a taco and tequila bar.",
                        signals: [PreviewDirectory.coloradoGrown]
                    ),
                    value2: .init(distance_m: 400)
                ),
                .init(
                    value1: .init(
                        id: "f2000001-cafe-0000-0000-000000000016",
                        name: "Patagonia",
                        _type: .shop,
                        kind: "Store",
                        city: "Denver",
                        state: "CO",
                        description: "Patagonia’s Denver store on Walnut Street in RiNo.",
                        signals: []
                    ),
                    value2: .init(distance_m: 2100)
                )
            ]
        }

        func fetchFeaturedBusinesses(lat _: Double, lon _: Double, limit _: Int) async throws -> [Components.Schemas.FeaturedBusiness] {
            [
                .init(value1: PreviewDirectory.mangoTreeSummary, value2: .init()),
                .init(value1: PreviewDirectory.bonfireSummary, value2: .init())
            ]
        }
    }
#endif
