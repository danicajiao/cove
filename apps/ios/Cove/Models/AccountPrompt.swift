//
//  AccountPrompt.swift
//  Cove
//

import Foundation

/// Why the sign-up sheet is shown. Sets the sheet's icon, title and first step.
///
/// Presented with `AppState.requireAccount(_:then:)`.
enum AccountPrompt: String, Identifiable {
    /// A guest tried to favorite an item.
    case favorite
    /// A guest tried to follow a business or a place.
    case follow
    /// A guest tapped "Confirm details" on a business, place or item page.
    case confirmDetails
    /// "Create account" on the guest Profile tab: opens straight to email sign-up.
    case createAccount
    /// "Log in" on the guest Profile tab: opens straight to log in.
    case logIn

    var id: String {
        rawValue
    }

    var systemImage: String {
        switch self {
        case .favorite: "heart"
        case .follow: "person.badge.plus"
        case .confirmDetails: "checkmark.seal"
        case .createAccount, .logIn: "person"
        }
    }

    var title: String {
        switch self {
        case .favorite: "Save it to your favorites"
        case .follow: "Follow the places and businesses you love"
        case .confirmDetails: "Help others with what you know"
        case .createAccount, .logIn: "Create your free account"
        }
    }

    var message: String {
        switch self {
        case .confirmDetails:
            "Create a free account to confirm details for others, save favorites and follow places. Your interest picks come with you."
        default:
            "Create a free account to save favorites and follow places. Your interest picks come with you."
        }
    }
}
