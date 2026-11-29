import { describe, expect, it } from "vitest";
import { GET } from "@/app/q/[code]/route";
import { callPagePath, isQrCode, telHref } from "@/lib/qr";
import { listShops, type Shop } from "@/lib/shops";

const scan = (code: string, lang?: string) =>
  GET(new Request(`http://x.test/q/${code}`, lang ? { headers: { "accept-language": lang } } : {}), {
    params: Promise.resolve({ code }),
  });

describe("QR scan", () => {
  it("redirects to the call page in the phone's language, uncached", async () => {
    const res = await scan("DEMO2KC", "ml-IN,en;q=0.5");
    expect(res.status).toBe(307);
    expect(res.headers.get("location")).toBe("/ml/s/sample-appliance-care-kochi/call");
    expect(res.headers.get("cache-control")).toBe("no-store");
  });
  it("answers 404 for unknown and malformed codes", async () => {
    for (const code of ["zzzzzz", "../etc", "ab", ""]) expect((await scan(code)).status).toBe(404);
  });
  it("gives every shop a distinct, well-formed code", async () => {
    const codes = (await listShops()).map((s) => s.qrCode);
    expect(codes.every(isQrCode)).toBe(true);
    expect(new Set(codes).size).toBe(codes.length);
  });
});

describe("call button", () => {
  const shop = { slug: "a", phone: "+910000000000", sample: false } as Shop;
  it("builds a dialer link for a real shop", () => {
    expect(telHref(shop)).toBe("tel:+910000000000");
    expect(callPagePath(shop, null)).toBe("/en/s/a/call");
  });
  it("offers none for sample shops, missing or malformed numbers", () => {
    expect(telHref({ ...shop, sample: true })).toBeNull();
    expect(telHref({ ...shop, phone: null })).toBeNull();
    expect(telHref({ ...shop, phone: "12;ext=9" })).toBeNull();
  });
});
