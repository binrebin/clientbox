import GloveBoxCore
import SwiftUI

struct ShopView: View {
    let shop: Shop
    let sender: any VoiceMessageSender

    @Environment(\.openURL) private var openURL
    @Environment(\.scenePhase) private var scenePhase
    @StateObject private var recorder = VoiceRecorder()
    @State private var callFailed = false
    @State private var notSent = false

    var body: some View {
        List {
            Section {
                Text("\(shop.category) · \(shop.locality)")
                    .font(.headline)
                Text(ratingText(shop))
            }
            callSection
            voiceSection
        }
        .navigationTitle(shop.name)
        // Never keep the microphone open in the background, or the audio after leaving the shop.
        .onChange(of: scenePhase) { _, phase in
            if phase == .background { recorder.stop() }
        }
        .onDisappear { recorder.discard() }
    }

    private var callSection: some View {
        Section {
            Button {
                guard let url = shop.telURL else { return }
                openURL(url) { accepted in callFailed = !accepted }
            } label: {
                Label("Call this shop", systemImage: "phone")
            }
            .disabled(shop.telURL == nil)
            if shop.telURL == nil {
                Text("Calling is not available for this shop yet.")
            }
            if callFailed {
                Text("This device cannot place calls.").foregroundStyle(.red)
            }
        } footer: {
            Text("This asks your phone to place a call. The call is recorded to help the shop serve you. What you say you liked or disliked may count toward the shop's public score. The shop owner hears your feedback without your name or number.")
        }
    }

    private var voiceSection: some View {
        Section {
            if recorder.isRecording {
                Button("Stop recording") { recorder.stop() }
            } else {
                Button("Record a message") {
                    notSent = false
                    Task { await recorder.start() }
                }
            }
            if let recording = recorder.recording {
                Text("Message recorded: \(recording.seconds) seconds.")
                Button("Send") {
                    notSent = sender.send(shopSlug: shop.slug, recording: recording.url) == .notSupported
                }
                Button("Delete", role: .destructive) {
                    notSent = false
                    recorder.discard()
                }
            }
            if notSent {
                Text("Not sent. The GloveBox server cannot receive voice messages yet.")
                    .foregroundStyle(.red)
            }
            if let problem = recorder.problem {
                Text(problem).foregroundStyle(.red)
            }
        } header: {
            Text("Voice message instead of a call")
        } footer: {
            Text("Record up to 60 seconds. Test build: messages are not sent to the shop yet, and they do not change any rating.")
        }
    }
}
