import AVFoundation
import GloveBoxCore
import SwiftUI
import VisionKit

struct ScanView: View {
    let shops: any ShopRepository
    @Binding var unknownCode: Bool
    let onOpen: (Shop) -> Void

    @State private var scanning = false
    @State private var unavailable = false

    var body: some View {
        VStack(spacing: 16) {
            Text("Scan the QR code at the shop")
                .font(.title2)
            Button("Scan QR code") {
                Task { await startScan() }
            }
            .buttonStyle(.borderedProminent)
            .controlSize(.large)
            if unknownCode {
                Text("This is not an active GloveBox QR code.")
                    .foregroundStyle(.red)
            }
            if unavailable {
                Text("The scanner is not available. Allow camera access in Settings, or use the Camera app.")
                    .foregroundStyle(.red)
            }
            Spacer()
        }
        .multilineTextAlignment(.center)
        .padding()
        .navigationTitle("GloveBox")
        .sheet(isPresented: $scanning) {
            QRScanner(
                onCode: { text in
                    scanning = false
                    if let code = qrCode(from: text), let shop = shops.shop(qrCode: code) {
                        onOpen(shop)
                    } else {
                        unknownCode = true
                    }
                },
                onFailure: {
                    scanning = false
                    unavailable = true
                }
            )
            .ignoresSafeArea()
        }
    }

    @MainActor
    private func startScan() async {
        unknownCode = false
        unavailable = false
        // The scanner reports itself unavailable until camera access has been granted.
        let allowed = await AVCaptureDevice.requestAccess(for: .video)
        if allowed && DataScannerViewController.isSupported && DataScannerViewController.isAvailable {
            scanning = true
        } else {
            unavailable = true
        }
    }
}

/// VisionKit's live scanner, limited to QR codes. It reports the first one it sees.
private struct QRScanner: UIViewControllerRepresentable {
    let onCode: (String) -> Void
    let onFailure: () -> Void

    func makeCoordinator() -> Coordinator {
        Coordinator(onCode: onCode)
    }

    func makeUIViewController(context: Context) -> DataScannerViewController {
        let scanner = DataScannerViewController(
            recognizedDataTypes: [.barcode(symbologies: [.qr])],
            isHighlightingEnabled: true
        )
        scanner.delegate = context.coordinator
        return scanner
    }

    func updateUIViewController(_ scanner: DataScannerViewController, context: Context) {
        guard !scanner.isScanning, !context.coordinator.done else { return }
        do {
            try scanner.startScanning()
        } catch {
            let report = onFailure
            DispatchQueue.main.async { report() }
        }
    }

    static func dismantleUIViewController(_ scanner: DataScannerViewController, coordinator: Coordinator) {
        scanner.stopScanning()
    }

    final class Coordinator: NSObject, DataScannerViewControllerDelegate {
        private let onCode: (String) -> Void
        private(set) var done = false

        init(onCode: @escaping (String) -> Void) {
            self.onCode = onCode
        }

        func dataScanner(_ dataScanner: DataScannerViewController, didAdd addedItems: [RecognizedItem], allItems: [RecognizedItem]) {
            for item in addedItems {
                if case .barcode(let barcode) = item, let text = barcode.payloadStringValue, !done {
                    done = true
                    dataScanner.stopScanning()
                    onCode(text)
                }
            }
        }
    }
}
