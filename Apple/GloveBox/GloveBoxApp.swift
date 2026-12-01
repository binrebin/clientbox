import GloveBoxCore
import SwiftUI

@main
struct GloveBoxApp: App {
    var body: some Scene {
        WindowGroup {
            CatalogView()
        }
    }
}

enum AppTab: Hashable {
    case scan
    case shops
}

struct RootView: View {
    let shops: any ShopRepository
    let sender: any VoiceMessageSender
    /// Set by CatalogView for every link, including one received while loading.
    @Binding var pendingLink: URL?

    @State private var tab = AppTab.scan
    @State private var scanPath: [Shop] = []
    @State private var shopsPath: [Shop] = []
    @State private var unknownCode = false

    var body: some View {
        TabView(selection: $tab) {
            NavigationStack(path: $scanPath) {
                ScanView(shops: shops, unknownCode: $unknownCode, onOpen: open)
                    .navigationDestination(for: Shop.self) { ShopView(shop: $0, sender: sender) }
            }
            .tabItem { Label("Scan", systemImage: "qrcode.viewfinder") }
            .tag(AppTab.scan)

            NavigationStack(path: $shopsPath) {
                NearbyView(shops: shops)
                    .navigationDestination(for: Shop.self) { ShopView(shop: $0, sender: sender) }
            }
            .tabItem { Label("Shops", systemImage: "star") }
            .tag(AppTab.shops)
        }
        .safeAreaInset(edge: .top) {
            if shops.isSample {
                Text("Sample data. These shops and ratings are not real.")
                    .font(.footnote)
                    .foregroundStyle(.purple)
                    .padding(.horizontal)
            }
        }
        // Handles both glovebox:// links and universal links.
        .onChange(of: pendingLink, initial: true) { _, link in
            guard let url = link else { return }
            pendingLink = nil
            tab = .scan
            if let code = qrCode(from: url.absoluteString), let shop = shops.shop(qrCode: code) {
                open(shop)
            } else {
                scanPath = []
                unknownCode = true
            }
        }
    }

    private func open(_ shop: Shop) {
        unknownCode = false
        tab = .scan
        scanPath = [shop]
    }
}

func ratingText(_ shop: Shop) -> String {
    guard let rating = shop.rating else { return "New: not enough ratings yet" }
    return "\(rating.formatted(.number.precision(.fractionLength(1)))) out of 5, from \(shop.votes) callers"
}
