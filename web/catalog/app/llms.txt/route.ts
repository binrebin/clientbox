import { llmsTxt } from "@/lib/markdown";
import { listShops } from "@/lib/shops";
import { siteUrl } from "@/lib/site";

export const dynamic = "force-dynamic";

export async function GET() {
  return new Response(llmsTxt(siteUrl(), await listShops()), {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
}
