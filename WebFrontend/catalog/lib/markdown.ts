import type { Locale } from "./i18n";
import { MESSAGES } from "./messages";
import type { Shop } from "./shops";
import { shopSummary } from "./summary";

/** Shop names come from vendors: strip newlines and escape Markdown link/heading syntax. */
export const mdEscape = (s: string): string => s.replace(/\s+/g, " ").replace(/[\\`*_[\]<>#]/g, "\\$&");

export function shopMarkdown(base: string, shop: Shop, lang: Locale): string {
  const m = MESSAGES[lang];
  const lines = [`# ${mdEscape(shop.name)}`, ""];
  if (shop.sample) lines.push(`> ${m.sampleNotice}`, "");
  lines.push(mdEscape(shopSummary(shop, lang)), "", `- ${m.languages}: ${shop.languages.join(", ")}`);
  if (shop.medianCloseHours !== null) lines.push(`- ${m.closeTime}: ${shop.medianCloseHours} ${m.hours}`);
  lines.push("", `- [${m.howTitle}](${base}/${lang}/how-ratings-work)`, `- ${base}/${lang}/s/${shop.slug}`, "");
  return lines.join("\n");
}

export function llmsTxt(base: string, shops: Shop[]): string {
  const m = MESSAGES.en;
  const lines = [
    `# ${m.siteName}`,
    "",
    `> ${m.tagline}. ${m.intro}`,
    "",
    "## About the data",
    "",
    `- [${m.howTitle}](${base}/en/how-ratings-work): voting, minimum vote count and independence rules`,
  ];
  const real = shops.filter((s) => !s.sample);
  if (real.length) {
    lines.push("", "## Shops", "");
    for (const s of real) lines.push(`- [${mdEscape(s.name)}](${base}/en/s/${s.slug}.md): ${mdEscape(`${s.category}, ${s.locality}`)}`);
  }
  return lines.join("\n") + "\n";
}
