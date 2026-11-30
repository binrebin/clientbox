/** Links between a scanned QR code and the GloveBox phone apps. */
type Env = Record<string, string | undefined>;

export const APP_ID = "com.bytetale.glovebox";
export const APP_SCHEME = "glovebox";

export type Device = "android" | "apple" | "other";

/** Only picks which app button to show. iPadOS reports itself as a Mac, so it gets both. */
export function deviceKind(userAgent: string | null): Device {
  const ua = userAgent ?? "";
  if (/android/i.test(ua)) return "android";
  if (/iphone|ipad|ipod/i.test(ua)) return "apple";
  return "other";
}

/** Chrome on Android opens the app, or goes to fallbackUrl when the app is missing. */
export const androidAppUrl = (code: string, fallbackUrl: string): string =>
  `intent://q/${code}#Intent;scheme=${APP_SCHEME};package=${APP_ID};` +
  `S.browser_fallback_url=${encodeURIComponent(fallbackUrl)};end`;

/** iOS has no fallback for a custom scheme: without the app, Safari shows an error. */
export const appleAppUrl = (code: string): string => `${APP_SCHEME}://q/${code}`;

/** Empty until the apps are published. Only https addresses are accepted. */
export function storeUrl(device: "android" | "apple", env: Env = process.env): string | null {
  const value = device === "android" ? env.ANDROID_STORE_URL : env.APPLE_STORE_URL;
  return value?.startsWith("https://") ? value : null;
}

const FINGERPRINT = /^([0-9A-F]{2}:){31}[0-9A-F]{2}$/;

/** Android App Links. Null until a signing certificate fingerprint is configured. */
export function assetLinks(env: Env = process.env) {
  const prints = (env.ANDROID_CERT_SHA256 ?? "")
    .split(",")
    .map((s) => s.trim().toUpperCase())
    .filter((s) => FINGERPRINT.test(s));
  if (prints.length === 0) return null;
  return [
    {
      relation: ["delegate_permission/common.handle_all_urls"],
      target: { namespace: "android_app", package_name: APP_ID, sha256_cert_fingerprints: prints },
    },
  ];
}

/** Apple universal links. Null until a developer team ID is configured. */
export function appSiteAssociation(env: Env = process.env) {
  const team = env.APPLE_TEAM_ID ?? "";
  if (!/^[A-Z0-9]{10}$/.test(team)) return null;
  return { applinks: { details: [{ appIDs: [`${team}.${APP_ID}`], components: [{ "/": "/q/*" }] }] } };
}
