// swift-tools-version: 5.9
import PackageDescription

// Logic with no UI, so `swift test` can check it on a Mac without a simulator.
let package = Package(
    name: "GloveBoxCore",
    platforms: [.iOS(.v17), .macOS(.v13)],
    products: [.library(name: "GloveBoxCore", targets: ["GloveBoxCore"])],
    targets: [
        .target(name: "GloveBoxCore"),
        .testTarget(name: "GloveBoxCoreTests", dependencies: ["GloveBoxCore"]),
    ]
)
