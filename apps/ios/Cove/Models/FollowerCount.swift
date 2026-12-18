//
//  FollowerCount.swift
//  Cove
//

import Foundation

/// Wording for follower counts on business and place headers.
enum FollowerCount {
    /// "95 followers", "1 follower", "1.3k followers", "48.2k followers".
    static func label(_ count: Int) -> String {
        guard count >= 1000 else { return count == 1 ? "1 follower" : "\(count) followers" }
        let thousands = (Double(count) / 100).rounded(.down) / 10
        let number = thousands == thousands.rounded() ? String(Int(thousands)) : String(format: "%.1f", thousands)
        return "\(number)k followers"
    }
}
