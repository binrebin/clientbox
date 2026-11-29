import type { Locale } from "./i18n";
import { MESSAGES } from "./messages";
import type { Shop } from "./shops";

/** One self-contained factual sentence set, shown on the page and reused in metadata and Markdown. */
export function shopSummary(shop: Shop, lang: Locale): string {
  const m = MESSAGES[lang];
  const parts = [`${shop.name} — ${shop.category}, ${shop.locality}, ${shop.region}.`];
  parts.push(shop.rating === null ? `${m.newShop}.` : `${m.rating}: ${shop.rating.toFixed(1)}/5 (${shop.votes} ${m.calls}). ${m.scoreNote}.`);
  if (shop.resolutionRate !== null) parts.push(`${m.resolved}: ${Math.round(shop.resolutionRate * 100)}%.`);
  parts.push(`${m.updated}: ${shop.updatedAt}.`);
  return parts.join(" ");
}
