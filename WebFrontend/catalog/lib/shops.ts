export type Shop = {
  slug: string;
  /** Printed on the shop's QR sticker. Permanent: it survives renames and number changes. */
  qrCode: string;
  name: string;
  category: string;
  locality: string;
  region: string;
  lat: number;
  lng: number;
  phone: string | null; // platform DID
  languages: string[];
  rating: number | null; // null below the minimum vote count
  votes: number; // callers who expressed an opinion
  resolutionRate: number | null; // 0..1
  medianCloseHours: number | null;
  updatedAt: string; // ISO date
  /** Sample shops are never indexed and never get rating markup. */
  sample: boolean;
};

type Env = Record<string, string | undefined>;

/** With no catalog-api address the site shows the built-in samples, clearly labelled. */
export const usingSampleData = (env: Env = process.env): boolean => !env.CATALOG_API_URL;

const SHOPS: Shop[] = [
  {
    slug: "sample-appliance-care-kochi",
    qrCode: "demo2kc",
    name: "Sample Appliance Care",
    category: "Appliance repair",
    locality: "Kochi",
    region: "Kerala",
    lat: 9.9312,
    lng: 76.2673,
    phone: null,
    languages: ["ml", "en"],
    rating: 4.3,
    votes: 27,
    resolutionRate: 0.82,
    medianCloseHours: 30,
    updatedAt: "2026-11-29",
    sample: true,
  },
  {
    slug: "sample-mobile-point-chennai",
    qrCode: "demo3mp",
    name: "Sample Mobile Point",
    category: "Mobile repair",
    locality: "Chennai",
    region: "Tamil Nadu",
    lat: 13.0827,
    lng: 80.2707,
    phone: null,
    languages: ["ta", "en"],
    rating: null,
    votes: 3,
    resolutionRate: null,
    medianCloseHours: null,
    updatedAt: "2026-11-29",
    sample: true,
  },
];

const apiBase = (env: Env = process.env): string => (env.CATALOG_API_URL ?? "").replace(/\/+$/, "");

const isShop = (v: unknown): v is Shop => {
  const s = v as Shop;
  return typeof s?.slug === "string" && typeof s.qrCode === "string" && typeof s.name === "string" &&
    Number.isFinite(s.lat) && Number.isFinite(s.lng) && Array.isArray(s.languages) && s.sample === false;
};

/**
 * Reads from catalog-api. null means "no such shop". Any other failure throws, so
 * an outage shows an error page and never an empty or made-up catalog.
 */
async function read(path: string): Promise<unknown> {
  const res = await fetch(`${apiBase()}${path}`, { cache: "no-store", signal: AbortSignal.timeout(6000) });
  if (res.status === 404) return null;
  if (!res.ok) throw new Error(`catalog-api answered ${res.status}`);
  return res.json();
}

async function readShop(path: string): Promise<Shop | undefined> {
  const body = await read(path);
  if (body === null) return undefined;
  if (!isShop(body)) throw new Error("catalog-api sent an unexpected shop");
  return body;
}

export async function listShops(): Promise<Shop[]> {
  if (usingSampleData()) return SHOPS;
  const shops = ((await read("/v1/shops")) as { shops?: unknown } | null)?.shops;
  if (!Array.isArray(shops) || !shops.every(isShop)) throw new Error("catalog-api sent an unexpected list");
  return shops;
}

export async function getShopByQrCode(code: string): Promise<Shop | undefined> {
  const wanted = code.toLowerCase();
  if (usingSampleData()) return SHOPS.find((s) => s.qrCode === wanted);
  return /^[a-z0-9]{6,16}$/.test(wanted) ? readShop(`/v1/qr/${wanted}`) : undefined;
}

export async function getShop(slug: string): Promise<Shop | undefined> {
  if (usingSampleData()) return SHOPS.find((s) => s.slug === slug);
  // The pattern keeps "..", "/" and the like out of the request path.
  return /^[a-z0-9-]{1,80}$/.test(slug) ? readShop(`/v1/shops/${slug}`) : undefined;
}
