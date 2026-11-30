import { describe, expect, it } from "vitest";
import { androidAppUrl, appleAppUrl, appSiteAssociation, assetLinks, deviceKind, storeUrl } from "@/lib/applinks";

const FINGERPRINT = Array(32).fill("ab").join(":");

describe("app buttons", () => {
  it("matches the button to the phone, and shows both when unsure", () => {
    expect(deviceKind("Mozilla/5.0 (Linux; Android 15; Pixel 9)")).toBe("android");
    expect(deviceKind("Mozilla/5.0 (iPhone; CPU iPhone OS 19_0 like Mac OS X)")).toBe("apple");
    expect(deviceKind("Mozilla/5.0 (X11; Linux x86_64)")).toBe("other");
    expect(deviceKind(null)).toBe("other");
  });
  it("builds deep links that carry the QR code", () => {
    expect(appleAppUrl("demo2kc")).toBe("glovebox://q/demo2kc");
    expect(androidAppUrl("demo2kc", "https://x.test/en?a=1;b")).toBe(
      "intent://q/demo2kc#Intent;scheme=glovebox;package=com.bytetale.glovebox;" +
        "S.browser_fallback_url=https%3A%2F%2Fx.test%2Fen%3Fa%3D1%3Bb;end",
    );
  });
  it("links to a store only for an https address", () => {
    expect(storeUrl("android", { ANDROID_STORE_URL: "https://store.test/a" })).toBe("https://store.test/a");
    expect(storeUrl("apple", { APPLE_STORE_URL: "javascript:alert(1)" })).toBeNull();
    expect(storeUrl("apple", {})).toBeNull();
  });
});

describe("app link verification files", () => {
  it("stay absent until configured with well-formed values", () => {
    expect(assetLinks({})).toBeNull();
    expect(assetLinks({ ANDROID_CERT_SHA256: "not-a-fingerprint" })).toBeNull();
    expect(appSiteAssociation({})).toBeNull();
    expect(appSiteAssociation({ APPLE_TEAM_ID: "short" })).toBeNull();
  });
  it("name the app once configured", () => {
    const [link] = assetLinks({ ANDROID_CERT_SHA256: FINGERPRINT })!;
    expect(link.target.package_name).toBe("com.bytetale.glovebox");
    expect(link.target.sha256_cert_fingerprints).toEqual([FINGERPRINT.toUpperCase()]);
    expect(appSiteAssociation({ APPLE_TEAM_ID: "ABCDE12345" })!.applinks.details[0].appIDs).toEqual([
      "ABCDE12345.com.bytetale.glovebox",
    ]);
  });
});
