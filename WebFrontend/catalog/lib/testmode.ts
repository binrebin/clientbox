/** Settings for the manual test page. Everything here is off unless TEST_PAGE_ENABLED=true. */
type Env = Record<string, string | undefined>;

const E164 = /^\+[1-9]\d{7,14}$/;

export const isTestPageEnabled = (env: Env = process.env): boolean => env.TEST_PAGE_ENABLED === "true";

/**
 * The tester's own number, used so a scan can be followed all the way to a real call.
 * It comes only from server settings, never from the URL.
 */
export const testCallNumber = (env: Env = process.env): string | null =>
  isTestPageEnabled(env) && E164.test(env.TEST_CALL_NUMBER ?? "") ? env.TEST_CALL_NUMBER! : null;

/** True when a phone on another device could not open this address. */
export function isLoopbackUrl(url: string): boolean {
  const host = new URL(url).hostname;
  return host === "localhost" || host === "0.0.0.0" || host === "[::1]" || host.startsWith("127.");
}

export type Target = { name: string; url: string };

/** Parses "name=url,name=url". */
export const healthTargets = (env: Env = process.env): Target[] =>
  (env.TEST_HEALTH_TARGETS ?? "")
    .split(",")
    .map((pair) => {
      const [name, ...rest] = pair.trim().split("=");
      return { name, url: rest.join("=") };
    })
    .filter((t) => t.name && /^https?:\/\//.test(t.url));

export async function probe(target: Target, fetcher: typeof fetch = fetch) {
  try {
    const res = await fetcher(target.url, { cache: "no-store", signal: AbortSignal.timeout(2000) });
    return { name: target.name, ok: res.ok };
  } catch {
    return { name: target.name, ok: false };
  }
}
