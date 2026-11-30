import Foundation

/// Mirrors the Shop type in WebFrontend/catalog/lib/shops.ts.
public struct Shop: Identifiable, Hashable, Sendable {
    public var slug: String
    public var qrCode: String
    public var name: String
    public var category: String
    public var locality: String
    public var location: GeoPoint
    public var phone: String?
    /// Nil until enough different callers have given an opinion.
    public var rating: Double?
    public var votes: Int
    /// Sample shops are labelled and can never be dialled.
    public var sample: Bool

    public var id: String { slug }

    /// A dialer link only for a real shop with a well-formed number.
    public var telURL: URL? {
        guard !sample, let phone, phone.wholeMatch(of: #/\+[1-9][0-9]{7,14}/#) != nil else { return nil }
        return URL(string: "tel:\(phone)")
    }
}

public struct GeoPoint: Hashable, Sendable {
    public var lat: Double
    public var lng: Double

    public init(lat: Double, lng: Double) {
        self.lat = lat
        self.lng = lng
    }

    /// Great-circle distance in kilometres.
    public func distanceKm(to other: GeoPoint) -> Double {
        let rad = Double.pi / 180
        let dLat = (other.lat - lat) * rad
        let dLng = (other.lng - lng) * rad
        let h = pow(sin(dLat / 2), 2) + cos(lat * rad) * cos(other.lat * rad) * pow(sin(dLng / 2), 2)
        return 2 * 6371.0 * asin(sqrt(h))
    }
}

/// Where shop data comes from. Replace the sample with a catalog-api client when it exists.
public protocol ShopRepository: Sendable {
    var isSample: Bool { get }
    var all: [Shop] { get }
}

public extension ShopRepository {
    func shop(qrCode: String) -> Shop? {
        all.first { $0.qrCode == qrCode.lowercased() }
    }

    /// Nearest first when the position is known, otherwise by name.
    func list(from here: GeoPoint?) -> [Shop] {
        guard let here else { return all.sorted { $0.name < $1.name } }
        return all.sorted { here.distanceKm(to: $0.location) < here.distanceKm(to: $1.location) }
    }
}

public struct SampleShopRepository: ShopRepository {
    public let isSample = true

    public let all = [
        Shop(
            slug: "sample-appliance-care-kochi", qrCode: "demo2kc", name: "Sample Appliance Care",
            category: "Appliance repair", locality: "Kochi",
            location: GeoPoint(lat: 9.9312, lng: 76.2673),
            phone: nil, rating: 4.3, votes: 27, sample: true
        ),
        Shop(
            slug: "sample-mobile-point-chennai", qrCode: "demo3mp", name: "Sample Mobile Point",
            category: "Mobile repair", locality: "Chennai",
            location: GeoPoint(lat: 13.0827, lng: 80.2707),
            phone: nil, rating: nil, votes: 3, sample: true
        ),
    ]

    public init() {}
}
