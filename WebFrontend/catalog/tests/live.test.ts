import { afterEach, describe, expect, it, vi } from "vitest";
import { POST } from "@/app/api/reserve/[slug]/route";
import { clientAddress, poolEnabled } from "@/lib/pool";
import { getShop, getShopByQrCode, listShops, usingSampleData, type Shop } from "@/lib/shops";
import { isIndexable } from "@/lib/site";

const shop: Shop = {
  slug: "real-shop-kochi-abcde", qrCode: "abcd2345", name: "Real Shop", category: "Repair", locality: "Kochi",
  region: "Kerala", lat: 9.9, lng: 76.2, phone: null, languages: ["ml"], rating: null, votes: 0,
  resolutionRate: null, medianCloseHours: null, updatedAt: "2026-12-01", sample: false,
};
const api = (answer: (url: string) => Response) => {
  vi.stubEnv("CATALOG_API_URL", "http://catalog.test/");
  const fetcher = vi.fn(async (url: string | URL | Request, _init?: RequestInit) => answer(String(url)));
  vi.stubGlobal("fetch", fetcher);
  return fetcher;
};

afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});

describe("live catalog", () => {
  it("shows samples, never indexed, until an API address is set", async () => {
    expect(usingSampleData({})).toBe(true);
    expect(isIndexable({ SITE_INDEXABLE: "true" })).toBe(false);
    expect(isIndexable({ SITE_INDEXABLE: "true", CATALOG_API_URL: "http://catalog.test" })).toBe(true);
    expect((await listShops()).every((s) => s.sample)).toBe(true);
  });
  it("reads the list, a shop and a QR code from the API", async () => {
    const fetcher = api((url) => Response.json(url.endsWith("/v1/shops") ? { shops: [shop] } : shop));
    expect(await listShops()).toEqual([shop]);
    expect(await getShop(shop.slug)).toEqual(shop);
    expect(await getShopByQrCode("ABCD2345")).toEqual(shop);
    expect(fetcher.mock.calls.map((c) => c[0])).toEqual([
      "http://catalog.test/v1/shops",
      `http://catalog.test/v1/shops/${shop.slug}`,
      "http://catalog.test/v1/qr/abcd2345",
    ]);
  });
  it("treats 404 as no shop, and an outage or bad reply as an error", async () => {
    api(() => new Response("", { status: 404 }));
    expect(await getShop("gone")).toBeUndefined();
    api(() => new Response("", { status: 503 }));
    await expect(listShops()).rejects.toThrow("503");
    api(() => Response.json({ shops: [{ ...shop, sample: true }] }));
    await expect(listShops()).rejects.toThrow("unexpected");
  });
  it("never puts a malformed slug or code into a request", async () => {
    const fetcher = api(() => Response.json(shop));
    expect(await getShop("../v1/qr/x")).toBeUndefined();
    expect(await getShopByQrCode("../x")).toBeUndefined();
    expect(fetcher).not.toHaveBeenCalled();
  });
});

describe("number reservation", () => {
  const post = (type = "application/json") =>
    POST(new Request("http://x.test", { method: "POST", headers: { "content-type": type, "x-forwarded-for": "6.6.6.6, 203.0.113.9" }, body: "{}" }), {
      params: Promise.resolve({ slug: shop.slug }),
    });

  it("is off without both live data and the switch", async () => {
    expect(poolEnabled({ CALL_POOL_ENABLED: "true" })).toBe(false);
    expect((await post()).status).toBe(404);
  });
  it("forwards the proxy-added address with the server's token", async () => {
    const fetcher = api(() => Response.json({ number: "+910000000001" }, { status: 201 }));
    vi.stubEnv("CALL_POOL_ENABLED", "true");
    vi.stubEnv("CATALOG_PROXY_TOKEN", "secret");
    expect((await post("text/plain")).status).toBe(415);
    expect((await post()).status).toBe(201);
    expect(fetcher.mock.calls[0][1]!.headers).toMatchObject({ "X-Client-IP": "203.0.113.9", "X-Proxy-Token": "secret" });
    expect(clientAddress(null)).toBe("");
  });
});
