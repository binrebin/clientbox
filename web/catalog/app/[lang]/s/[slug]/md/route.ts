import { isLocale } from "@/lib/i18n";
import { shopMarkdown } from "@/lib/markdown";
import { getShop } from "@/lib/shops";
import { isIndexable, siteUrl } from "@/lib/site";

export const dynamic = "force-dynamic";

export async function GET(_req: Request, ctx: RouteContext<"/[lang]/s/[slug]/md">) {
  const { lang, slug } = await ctx.params;
  const shop = await getShop(slug);
  if (!isLocale(lang) || !shop) return new Response("Not found\n", { status: 404 });
  const headers: Record<string, string> = {
    "Content-Type": "text/markdown; charset=utf-8",
    // The HTML page is the canonical copy.
    Link: `<${siteUrl()}/${lang}/s/${slug}>; rel="canonical"`,
  };
  if (!isIndexable()) headers["X-Robots-Tag"] = "noindex";
  return new Response(shopMarkdown(siteUrl(), shop, lang), { headers });
}
