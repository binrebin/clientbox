import type { MetadataRoute } from "next";
import { sitemapEntries } from "@/lib/crawlers";
import { listShops } from "@/lib/shops";
import { isIndexable, siteUrl } from "@/lib/site";

export const dynamic = "force-dynamic";

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  return sitemapEntries(siteUrl(), await listShops(), isIndexable());
}
