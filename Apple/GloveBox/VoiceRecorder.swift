import AVFoundation
import Foundation

struct Recording {
    let url: URL
    let seconds: Int
}

/// Records AAC audio into the app's temporary folder.
@MainActor
final class VoiceRecorder: NSObject, ObservableObject, AVAudioRecorderDelegate {
    static let maxSeconds: TimeInterval = 60

    @Published private(set) var isRecording = false
    @Published private(set) var recording: Recording?
    @Published private(set) var problem: String?

    private var recorder: AVAudioRecorder?
    private var startedAt = Date()

    func start() async {
        discard()
        problem = nil
        guard await AVAudioApplication.requestRecordPermission() else {
            problem = "Allow the microphone to record a voice message."
            return
        }
        let url = FileManager.default.temporaryDirectory
            .appendingPathComponent("voice-\(UUID().uuidString).m4a")
        let settings: [String: Any] = [
            AVFormatIDKey: kAudioFormatMPEG4AAC,
            AVSampleRateKey: 16_000,
            AVNumberOfChannelsKey: 1,
            AVEncoderBitRateKey: 32_000,
        ]
        do {
            let session = AVAudioSession.sharedInstance()
            try session.setCategory(.record, mode: .default)
            try session.setActive(true)
            let next = try AVAudioRecorder(url: url, settings: settings)
            next.delegate = self
            guard next.record(forDuration: Self.maxSeconds) else {
                throw CocoaError(.fileWriteUnknown)
            }
            recorder = next
            startedAt = Date()
            isRecording = true
        } catch {
            try? FileManager.default.removeItem(at: url)
            problem = "Recording failed. Try again."
        }
    }

    func stop() {
        guard let active = recorder else { return }
        recorder = nil
        isRecording = false
        let seconds = Int(min(Date().timeIntervalSince(startedAt), Self.maxSeconds))
        active.delegate = nil
        active.stop()
        try? AVAudioSession.sharedInstance().setActive(false)
        recording = Recording(url: active.url, seconds: seconds)
    }

    /// Stops any recording and deletes the audio.
    func discard() {
        stop()
        if let url = recording?.url {
            try? FileManager.default.removeItem(at: url)
        }
        recording = nil
    }

    /// Runs when the time limit ends the recording.
    nonisolated func audioRecorderDidFinishRecording(_ finished: AVAudioRecorder, successfully flag: Bool) {
        Task { @MainActor in
            self.stop()
        }
    }
}
