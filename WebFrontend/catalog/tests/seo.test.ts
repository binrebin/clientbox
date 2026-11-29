import { describe, expect, it } from "vitest";
import { AI_CRAWLERS, robotsRules, sitemapEntries } from "@/lib/crawlers";
import { LOCALES, pickLocale } from "@/lib/i18n";
import { faqPage, localBusiness, serialize } from "@/lib/jsonld";
import { llmsTxt, shopMarkdown } from "@/lib/markdown";
import { MESSAGES } from "@/lib/messages";
import { listShops, type Shop } from "@/lib/shops";
import { isIndexable, pageMetadata, siteUrl } from "@/lib/site";
import { shopSummary } from "@/lib/summary";

const BASE = "https://example.test";
const real: Shop = {
  slug: "a", qrCode: "abc234", name: "A Stores", category: "Grocery", locality: "Kochi", region: "Kerala", lat: 1, lng: 2,
  phone: "+910000000000", languages: ["ml"], rating: 4.25, votes: 12, resolutionRate: 0.5,
  medianCloseHours: 20, updatedAt: "2026-11-01", sample: false,
};

describe("indexing switch", () => {
  it("is off by default and while serving sample data", () => {
    expect(isIndexable({} as NodeJS.ProcessEnv, false)).toBe(false);
    expect(isIndexable({ SITE_INDEXABLE: "true" } as unknown as NodeJS.ProcessEnv, true)).toBe(false);
    expect(isIndexable({ SITE_INDEXABLE: "true" } as unknown as NodeJS.ProcessEnv, false)).toBe(true);
  });
  it("strips trailing slashes from SITE_URL", () => {
    expect(siteUrl({ SITE_URL: `${BASE}//` } as unknown as NodeJS.ProcessEnv)).toBe(BASE);
  });
});

describe("robots and sitemap", () => {
  it("blocks everything and lists nothing when not indexable", () => {
    expect(robotsRules(BASE, false)).toEqual({ rules: [{ userAgent: "*", disallow: "/" }] });
    expect(sitemapEntries(BASE, [real], false)).toEqual([]);
  });
  it("names AI crawlers when indexable", () => {
    const r = robotsRules(BASE, true);
    expect(JSON.stringify(r.rules)).toContain(AI_CRAWLERS[0]);
    expect(r.sitemap).toBe(`${BASE}/sitemap.xml`);
  });
  it("lists each real page in every language and leaves out sample shops", () => {
    const entries = sitemapEntries(BASE, [real, { ...real, slug: "fake", sample: true }], true);
    expect(entries).toHaveLength(3 * LOCALES.length);
    expect(entries.some((e) => e.url.includes("fake"))).toBe(false);
    expect(Object.keys(entries[0].alternates!.languages!)).toEqual([...LOCALES]);
  });
});

describe("structured data", () => {
  it("keeps rating markup off by default, because scores are AI-inferred", () => {
    expect(localBusiness(real, BASE).aggregateRating).toBeUndefined();
  });
  it("builds the rating markup when switched on", () => {
    expect(localBusiness(real, BASE, true).aggregateRating).toMatchObject({ ratingValue: 4.3, ratingCount: 12 });
  });
  it("omits the rating for unrated and sample shops", () => {
    expect(localBusiness({ ...real, rating: null }, BASE, true).aggregateRating).toBeUndefined();
    expect(localBusiness({ ...real, sample: true }, BASE, true).aggregateRating).toBeUndefined();
  });
  it("cannot break out of the script tag", () => {
    const out = serialize(localBusiness({ ...real, name: "</script><script>x" }, BASE));
    expect(out).not.toContain("<");
    expect(JSON.parse(out).name).toBe("</script><script>x");
  });
  it("mirrors the visible FAQ", () => {
    expect((faqPage(MESSAGES.en.faq).mainEntity as unknown[]).length).toBe(MESSAGES.en.faq.length);
  });
});

describe("visible counts", () => {
  it("says in every language that AI calculated the score", () => {
    for (const l of LOCALES) expect(shopSummary(real, l)).toContain(MESSAGES[l].scoreNote);
  });
});

describe("AI-readable text", () => {
  it("llms.txt links real shops only", async () => {
    expect(llmsTxt(BASE, [real])).toContain(`${BASE}/en/s/a.md`);
    expect(llmsTxt(BASE, await listShops())).not.toContain("## Shops");
  });
  it("labels sample data and escapes vendor-controlled names", () => {
    const md = shopMarkdown(BASE, { ...real, sample: true, name: "X\n# [click](http://bad)" }, "en");
    expect(md).toContain(MESSAGES.en.sampleNotice);
    expect(md.split("\n").filter((l) => l.startsWith("# "))).toHaveLength(1);
    expect(md).not.toContain("[click]");
  });
});

describe("languages", () => {
  it("builds canonical and hreflang links", () => {
    const meta = pageMetadata("ta", "/s/a", "t", "d");
    expect(meta.alternates!.canonical).toBe("http://localhost:3000/ta/s/a");
    expect(Object.keys(meta.alternates!.languages!)).toEqual([...LOCALES, "x-default"]);
  });
  it("negotiates from Accept-Language", () => {
    expect(pickLocale("ml-IN,ml;q=0.9,en;q=0.8")).toBe("ml");
    expect(pickLocale("fr, ta;q=0.5, hi;q=0.9")).toBe("hi");
    expect(pickLocale(null)).toBe("en");
  });
  it("has the same number of FAQ entries in every language", () => {
    for (const l of LOCALES) expect(MESSAGES[l].faq).toHaveLength(MESSAGES.en.faq.length);
  });
});
