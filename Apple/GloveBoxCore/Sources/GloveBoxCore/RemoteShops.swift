import Foundation

/// Shops already read from catalog-api.
public struct LoadedShopRepository: ShopRepository {
    public let isSample = false
    public let all: [Shop]

    public init(all: [Shop]) {
        self.all = all
    }
}

private struct CatalogReply: Decodable {
    struct Item: Decodable {
        let slug, qrCode, name, category, locality: String
        let lat, lng: Double
        let phone: String?
        let rating: Double?
        let votes: Int
        let sample: Bool
    }

    let shops: [Item]
}

/// Reads the reply of GET /v1/shops. Throws on anything unexpected.
public func parseShops(_ data: Data) throws -> [Shop] {
    try JSONDecoder().decode(CatalogReply.self, from: data).shops.map { item in
        Shop(
            slug: item.slug, qrCode: item.qrCode, name: item.name, category: item.category,
            locality: item.locality, location: GeoPoint(lat: item.lat, lng: item.lng),
            phone: item.phone, rating: item.rating, votes: item.votes, sample: item.sample
        )
    }
}

public func fetchShops(from base: URL) async throws -> any ShopRepository {
    var request = URLRequest(url: base.appendingPathComponent("v1/shops"))
    request.timeoutInterval = 8
    request.cachePolicy = .reloadIgnoringLocalCacheData
    let (data, response) = try await URLSession.shared.data(for: request)
    guard (response as? HTTPURLResponse)?.statusCode == 200 else {
        throw URLError(.badServerResponse)
    }
    return LoadedShopRepository(all: try parseShops(data))
}
