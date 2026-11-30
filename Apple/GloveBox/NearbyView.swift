import GloveBoxCore
import CoreLocation
import SwiftUI

struct NearbyView: View {
    let shops: any ShopRepository

    @StateObject private var location = LocationOnce()

    var body: some View {
        List {
            Section {
                Button {
                    location.request()
                } label: {
                    Label("Sort by distance from me", systemImage: "location")
                }
                if let message = location.message {
                    Text(message)
                }
            }
            ForEach(shops.list(from: location.here)) { shop in
                NavigationLink(value: shop) {
                    VStack(alignment: .leading) {
                        Text(shop.name).font(.headline)
                        Text("\(shop.category) · \(shop.locality)")
                        Text(ratingText(shop)).font(.subheadline)
                        if let here = location.here {
                            Text("\(Int(here.distanceKm(to: shop.location).rounded())) km away")
                                .font(.footnote)
                        }
                    }
                }
            }
        }
        .navigationTitle("Shops")
    }
}

/// One approximate fix. It is held in memory only and never sent anywhere.
final class LocationOnce: NSObject, ObservableObject, CLLocationManagerDelegate {
    @Published private(set) var here: GeoPoint?
    @Published private(set) var message: String?

    private let manager = CLLocationManager()
    private var wanted = false

    override init() {
        super.init()
        manager.delegate = self
        manager.desiredAccuracy = kCLLocationAccuracyKilometer
    }

    func request() {
        message = nil
        wanted = true
        handleAuthorization()
    }

    private func handleAuthorization() {
        guard wanted else { return }
        switch manager.authorizationStatus {
        case .notDetermined:
            manager.requestWhenInUseAuthorization()
        case .authorizedAlways, .authorizedWhenInUse:
            wanted = false
            manager.requestLocation()
        default:
            wanted = false
            message = "Without location access, shops are listed by name."
        }
    }

    func locationManagerDidChangeAuthorization(_ manager: CLLocationManager) {
        handleAuthorization()
    }

    func locationManager(_ manager: CLLocationManager, didUpdateLocations locations: [CLLocation]) {
        guard let last = locations.last else { return }
        here = GeoPoint(lat: last.coordinate.latitude, lng: last.coordinate.longitude)
    }

    func locationManager(_ manager: CLLocationManager, didFailWithError error: Error) {
        message = "Your location is not available right now."
    }
}
