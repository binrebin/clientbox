import type { MetadataRoute } from "next";
import { robotsRules } from "@/lib/crawlers";
import { isIndexable, siteUrl } from "@/lib/site";

export const dynamic = "force-dynamic";

export default function robots(): MetadataRoute.Robots {
  return robotsRules(siteUrl(), isIndexable());
}
