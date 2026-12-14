//
//  TabNavigationStack.swift
//  Cove
//
//  Created by Copilot on 2/11/26.
//

import SwiftUI

struct TabNavigationStack<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        NavigationStack {
            content
                .navigationDestination(for: Path.self) { path in
                    switch path {
                    case let .item(id, fromPlaceId):
                        ItemDetailView(itemId: id, fromPlaceId: fromPlaceId)
                    case let .place(id):
                        PlaceView(placeId: id)
                    case let .business(id):
                        BusinessView(businessId: id)
                    case let .categoryResults(categoryPath, name):
                        CategoryResultsView(categoryPath: categoryPath, title: name)
                    default:
                        let _ = assertionFailure("Unhandled navigation path: \(path)")
                        EmptyView()
                    }
                }
        }
    }
}
