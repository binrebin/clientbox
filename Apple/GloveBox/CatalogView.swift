import GloveBoxCore
import SwiftUI

/// Loads the shops, then shows the app. With no catalog address, uses the samples.
struct CatalogView: View {
    /// The catalog-api address from the GLOVEBOX_API build setting. https only:
    /// App Transport Security blocks plain http.
    private static let base: URL? = {
        let value = Bundle.main.object(forInfoDictionaryKey: "GloveBoxAPI") as? String ?? ""
        return value.hasPrefix("https://") ? URL(string: value) : nil
    }()

    @State private var shops: (any ShopRepository)? = CatalogView.base == nil ? SampleShopRepository() : nil
    @State private var failed = false
    /// A link that arrived before the shops did.
    @State private var pendingLink: URL?

    var body: some View {
        Group {
            if let shops {
                RootView(shops: shops, sender: UnsupportedSender(), pendingLink: $pendingLink)
            } else if failed {
                VStack(spacing: 16) {
                    Text("Shops could not be loaded. Check your connection.")
                    Button("Try again") { Task { await load() } }
                }
                .padding()
            } else {
                ProgressView("Loading shops")
                    .task { await load() }
            }
        }
        .onOpenURL { pendingLink = $0 }
    }

    @MainActor
    private func load() async {
        guard let base = CatalogView.base else { return }
        failed = false
        do {
            shops = try await fetchShops(from: base)
        } catch {
            failed = true
        }
    }
}
