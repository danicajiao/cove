//
//  LocationProvider.swift
//  Cove
//

import CoreLocation
import MapKit

/// Where Home looks around: the device's location when the user allows it,
/// otherwise a fixed fallback.
struct HomeLocation: Equatable {
    let latitude: Double
    let longitude: Double
    /// Whether this is the fallback point rather than the device's location.
    let isFallback: Bool

    /// Used without location permission or a fix: Denver Union Station, the
    /// point the Figma Home view's distances are measured from.
    static let fallback = HomeLocation(latitude: 39.7530, longitude: -105.0002, isFallback: true)
}

/// Locating for location-aware screens: asks for When In Use permission the
/// first time, takes one city-level fix, and reverse geocodes it for the Home
/// header's city badge.
@MainActor
final class LocationProvider: NSObject {
    private let manager = CLLocationManager()
    private var authorizationContinuation: CheckedContinuation<Void, Never>?
    private var locationContinuation: CheckedContinuation<CLLocation?, Never>?

    override init() {
        super.init()
        manager.delegate = self
        // City-level accuracy is enough for "near you" and is the quickest fix.
        manager.desiredAccuracy = kCLLocationAccuracyKilometer
    }

    /// The device's location, asking for permission if it hasn't been asked
    /// yet, or `HomeLocation.fallback` without permission or a fix.
    func currentLocation() async -> HomeLocation {
        if manager.authorizationStatus == .notDetermined {
            await requestAuthorization()
        }
        guard [.authorizedWhenInUse, .authorizedAlways].contains(manager.authorizationStatus),
              let location = await requestLocation()
        else {
            return .fallback
        }
        return HomeLocation(
            latitude: location.coordinate.latitude,
            longitude: location.coordinate.longitude,
            isFallback: false
        )
    }

    /// The city and state at a point, e.g. "Seattle, WA", from MapKit reverse
    /// geocoding, or `nil` without a result.
    func cityAndState(latitude: Double, longitude: Double) async -> String? {
        let location = CLLocation(latitude: latitude, longitude: longitude)
        guard let request = MKReverseGeocodingRequest(location: location) else { return nil }
        do {
            let mapItems = try await request.mapItems
            return mapItems.first?.addressRepresentations?.cityWithContext(.short)
        } catch {
            print("⚠️ Reverse geocoding failed: \(error)")
            return nil
        }
    }

    private func requestAuthorization() async {
        await withCheckedContinuation { continuation in
            authorizationContinuation = continuation
            manager.requestWhenInUseAuthorization()
        }
    }

    private func requestLocation() async -> CLLocation? {
        // A fix requested while another is pending replaces it; the earlier
        // caller gets nil rather than waiting forever.
        locationContinuation?.resume(returning: nil)
        return await withCheckedContinuation { continuation in
            locationContinuation = continuation
            manager.requestLocation()
        }
    }
}

extension LocationProvider: CLLocationManagerDelegate {
    nonisolated func locationManagerDidChangeAuthorization(_ manager: CLLocationManager) {
        let status = manager.authorizationStatus
        MainActor.assumeIsolated {
            guard status != .notDetermined else { return }
            authorizationContinuation?.resume()
            authorizationContinuation = nil
        }
    }

    nonisolated func locationManager(_: CLLocationManager, didUpdateLocations locations: [CLLocation]) {
        let location = locations.last
        MainActor.assumeIsolated {
            locationContinuation?.resume(returning: location)
            locationContinuation = nil
        }
    }

    nonisolated func locationManager(_: CLLocationManager, didFailWithError error: Error) {
        print("⚠️ Location request failed: \(error)")
        MainActor.assumeIsolated {
            locationContinuation?.resume(returning: nil)
            locationContinuation = nil
        }
    }
}
