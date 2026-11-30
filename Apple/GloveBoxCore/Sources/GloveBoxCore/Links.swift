import Foundation

/// Returns the shop code in a sticker URL (https://host/q/CODE) or an app link
/// (glovebox://q/CODE), or nil for anything else. The code is only ever looked up in
/// the shop list; the scanned address is never opened.
public func qrCode(from link: String) -> String? {
    let trimmed = link.trimmingCharacters(in: .whitespacesAndNewlines)
    guard let url = URLComponents(string: trimmed) else { return nil }
    let segments = url.path.split(separator: "/").map(String.init)
    let code: String
    switch url.scheme?.lowercased() {
    case "glovebox":
        guard url.host == "q", segments.count == 1 else { return nil }
        code = segments[0]
    // http is accepted for stickers printed by a local test server.
    case "https", "http":
        guard segments.count == 2, segments[0] == "q" else { return nil }
        code = segments[1]
    default:
        return nil
    }
    guard code.wholeMatch(of: #/[A-Za-z0-9]{6,16}/#) != nil else { return nil }
    return code.lowercased()
}

public enum SendResult: Sendable {
    case sent
    case notSupported
}

/// Delivers a recording to a shop.
public protocol VoiceMessageSender: Sendable {
    func send(shopSlug: String, recording: URL) -> SendResult
}

/// The server has no upload endpoint yet, so nothing leaves the phone.
public struct UnsupportedSender: VoiceMessageSender {
    public init() {}

    public func send(shopSlug: String, recording: URL) -> SendResult { .notSupported }
}
