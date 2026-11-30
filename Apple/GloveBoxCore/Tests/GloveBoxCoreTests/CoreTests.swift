import XCTest
@testable import GloveBoxCore

final class CoreTests: XCTestCase {
    private let shops = SampleShopRepository()

    func testReadsTheCodeFromStickerAndAppLinks() {
        XCTAssertEqual(qrCode(from: "https://shops.test/q/DEMO2KC"), "demo2kc")
        XCTAssertEqual(qrCode(from: "http://192.168.1.5:3000/q/demo2kc?utm=x"), "demo2kc")
        XCTAssertEqual(qrCode(from: "glovebox://q/demo3mp"), "demo3mp")
    }

    func testRejectsOtherLinks() {
        let links = [
            "", "demo2kc", "tel:+910000000000", "https://shops.test/q/ab",
            "https://shops.test/x/demo2kc", "https://shops.test/q/demo2kc/more",
            "glovebox://other/demo2kc", "glovebox://q/../etc", "not a url",
        ]
        for link in links {
            XCTAssertNil(qrCode(from: link), link)
        }
    }

    func testListsNearestFirst() {
        let nearChennai = GeoPoint(lat: 13.0, lng: 80.2)
        XCTAssertEqual(shops.list(from: nearChennai).first?.qrCode, "demo3mp")
        XCTAssertEqual(shops.list(from: nil).first?.qrCode, "demo2kc")
    }

    func testMeasuresKochiToChennai() {
        let km = GeoPoint(lat: 9.9312, lng: 76.2673).distanceKm(to: GeoPoint(lat: 13.0827, lng: 80.2707))
        XCTAssertTrue((540...580).contains(km), "\(km)")
    }

    func testDialsOnlyRealShopsWithWellFormedNumbers() throws {
        var shop = try XCTUnwrap(shops.shop(qrCode: "demo2kc"))
        shop.sample = false
        shop.phone = "+910000000000"
        XCTAssertEqual(shop.telURL?.absoluteString, "tel:+910000000000")
        shop.phone = "12;ext=9"
        XCTAssertNil(shop.telURL)
        shop.phone = nil
        XCTAssertNil(shop.telURL)
        shop.phone = "+910000000000"
        shop.sample = true
        XCTAssertNil(shop.telURL)
    }
}
