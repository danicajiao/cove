//
//  FollowerCount.swift
//  Cove
//

import Foundation

/// Follower counts for business and place headers.
///
/// The API doesn't count followers yet, so each page gets a stand-in number
/// worked out from its ID: the same page always shows the same count. Swap
/// `mock(for:)` for the real count when the API returns one.
enum FollowerCount {
    /// A stand-in count from 40 to 2,999, stable for an ID across launches.
    static func mock(for id: String) -> Int {
        // FNV-1a: String.hashValue changes every launch.
        var hash: UInt64 = 0xCBF2_9CE4_8422_2325
        for byte in id.utf8 {
            hash ^= UInt64(byte)
            hash = hash &* 0x0000_0100_0000_01B3
        }
        return 40 + Int(hash % 2960)
    }

    /// "95 followers", "1 follower", "1.3k followers", "48.2k followers".
    static func label(_ count: Int) -> String {
        guard count >= 1000 else { return count == 1 ? "1 follower" : "\(count) followers" }
        let thousands = (Double(count) / 100).rounded(.down) / 10
        let number = thousands == thousands.rounded() ? String(Int(thousands)) : String(format: "%.1f", thousands)
        return "\(number)k followers"
    }
}
