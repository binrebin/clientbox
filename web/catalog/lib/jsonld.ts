import type { Shop } from "./shops";

type Node = Record<string, unknown>;

/**
 * Off: scores are inferred by AI from calls, not stars that users chose. Turn on
 * only after confirming that search engines' review-markup policies allow that.
 */
export const RATING_MARKUP: boolean = false;

export function localBusiness(shop: Shop, url: string, ratingMarkup = RATING_MARKUP): Node {
  const node: Node = {
    "@context": "https://schema.org",
    "@type": "LocalBusiness",
    "@id": `${url}#business`,
    name: shop.name,
    url,
    address: { "@type": "PostalAddress", addressLocality: shop.locality, addressRegion: shop.region, addressCountry: "IN" },
    geo: { "@type": "GeoCoordinates", latitude: shop.lat, longitude: shop.lng },
    knowsLanguage: shop.languages,
  };
  if (shop.phone) node.telephone = shop.phone;
  // Rating markup only for real, publicly rated shops.
  if (ratingMarkup && shop.rating !== null && !shop.sample) {
    node.aggregateRating = {
      "@type": "AggregateRating",
      ratingValue: Number(shop.rating.toFixed(1)),
      ratingCount: shop.votes,
      bestRating: 5,
      worstRating: 1,
    };
  }
  return node;
}

export const breadcrumbs = (items: { name: string; url: string }[]): Node => ({
  "@context": "https://schema.org",
  "@type": "BreadcrumbList",
  itemListElement: items.map((it, i) => ({ "@type": "ListItem", position: i + 1, name: it.name, item: it.url })),
});

export const faqPage = (faq: { q: string; a: string }[]): Node => ({
  "@context": "https://schema.org",
  "@type": "FAQPage",
  mainEntity: faq.map((f) => ({ "@type": "Question", name: f.q, acceptedAnswer: { "@type": "Answer", text: f.a } })),
});

export const website = (base: string, name: string): Node => ({
  "@context": "https://schema.org",
  "@graph": [
    { "@type": "Organization", "@id": `${base}/#org`, name, url: base },
    { "@type": "WebSite", "@id": `${base}/#site`, name, url: base, publisher: { "@id": `${base}/#org` } },
  ],
});

/** Serialises for a <script> tag; shop names are untrusted, so "<" is escaped. */
export const serialize = (node: Node): string => JSON.stringify(node).replace(/</g, "\\u003c");
