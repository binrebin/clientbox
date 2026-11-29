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

/** M0 serves fixtures. M5 replaces this module with a catalog-api client. */
export const USING_SAMPLE_DATA: boolean = true;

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

export const listShops = async (): Promise<Shop[]> => SHOPS;
export const getShopByQrCode = async (code: string): Promise<Shop | undefined> =>
  SHOPS.find((s) => s.qrCode === code.toLowerCase());
export const getShop = async (slug: string): Promise<Shop | undefined> => SHOPS.find((s) => s.slug === slug);
