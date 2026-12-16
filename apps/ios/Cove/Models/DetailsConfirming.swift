//
//  DetailsConfirming.swift
//  Cove
//

import Foundation

/// Where "Confirm details" stands on a business, place or item page.
struct ConfirmationState {
    /// A confirmation is on its way to the gateway.
    var isConfirming = false
    /// Why the last confirmation failed, for an alert. The block is left as it was.
    var errorMessage: String?
    /// The gateway refused a guest (`CoveAPIError.accountRequired`). The view
    /// shows the sign-up sheet and resets this.
    var needsAccount = false
}

/// A view model whose page has a verification block with "Confirm details":
/// `BusinessViewModel`, `PlaceViewModel` and `ItemDetailViewModel`. Each sends
/// its own confirm request; `confirmDetails()` does the rest.
@MainActor
protocol DetailsConfirming: AnyObject {
    /// The page's verification, from its detail response and then from each
    /// confirmation. `nil` when the gateway sent none.
    var verification: Components.Schemas.Verification? { get set }
    var confirmation: ConfirmationState { get set }

    /// Sends this page's confirm request and returns its new verification.
    func sendConfirmation() async throws -> Components.Schemas.Verification
}

extension DetailsConfirming {
    /// Confirms the page's details and shows the returned verification
    /// without reloading the page. A guest gets `needsAccount` and nothing is
    /// recorded; any other failure sets `errorMessage` and leaves the block as it was.
    func confirmDetails() async {
        guard !confirmation.isConfirming else { return }
        confirmation.isConfirming = true
        defer { confirmation.isConfirming = false }
        do {
            verification = try await sendConfirmation()
        } catch CoveAPIError.accountRequired {
            confirmation.needsAccount = true
        } catch {
            print("❌ confirm details failed: \(error)")
            confirmation.errorMessage = "Couldn't confirm the details. Please try again."
        }
    }
}

extension Components.Schemas.Verification {
    /// The badge and label for this level.
    var badgeLevel: VerificationBadge.Level {
        switch level {
        case .community_added: .communityAdded
        case .community_verified: .communityVerified
        case .business_verified: .businessVerified
        }
    }
}
