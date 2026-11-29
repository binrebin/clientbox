import type { MetadataRoute } from "next";
import { LOCALES } from "./i18n";
import type { Shop } from "./shops";

/**
 * AI search and assistant crawlers, named so the policy is explicit.
 * Some (Google-Extended, Applebot-Extended, GPTBot, ClaudeBot) also or only control model
 * training; review this list against each vendor's current documentation before launch.
 */
export const AI_CRAWLERS = [
  "OAI-SearchBot", "ChatGPT-User", "GPTBot",
  "Claude-SearchBot", "Claude-User", "ClaudeBot",
  "PerplexityBot", "Perplexity-User",
  "Google-Extended", "Applebot-Extended", "CCBot",
];

export function robotsRules(base: string, indexable: boolean): MetadataRoute.Robots {
  if (!indexable) return { rules: [{ userAgent: "*", disallow: "/" }] };
  // /q/ links come from printed QR stickers and are not content.
  const open = { allow: "/", disallow: ["/api/", "/q/", "/test"] };
  return {
    rules: [{ userAgent: "*", ...open }, { userAgent: AI_CRAWLERS, ...open }],
    sitemap: `${base}/sitemap.xml`,
    host: base,
  };
}

export function sitemapEntries(base: string, shops: Shop[], indexable: boolean): MetadataRoute.Sitemap {
  if (!indexable) return [];
  const pages: { path: string; lastModified?: string }[] = [
    { path: "" },
    { path: "/how-ratings-work" },
    ...shops.filter((s) => !s.sample).map((s) => ({ path: `/s/${s.slug}`, lastModified: s.updatedAt })),
  ];
  return pages.flatMap(({ path, lastModified }) => {
    const languages = Object.fromEntries(LOCALES.map((l) => [l, `${base}/${l}${path}`]));
    return LOCALES.map((l) => ({ url: languages[l], lastModified, alternates: { languages } }));
  });
}
