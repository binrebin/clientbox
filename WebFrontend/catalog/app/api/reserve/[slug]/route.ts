import { clientAddress, poolEnabled } from "@/lib/pool";

export const dynamic = "force-dynamic";

/** The call page's only way to the number pool: the browser never reaches catalog-api. */
export async function POST(request: Request, ctx: RouteContext<"/api/reserve/[slug]">) {
  const { slug } = await ctx.params;
  if (!poolEnabled() || !/^[a-z0-9-]{1,80}$/.test(slug)) return Response.json({}, { status: 404 });
  // A cross-site HTML form cannot send this type.
  if (!request.headers.get("content-type")?.startsWith("application/json")) return Response.json({}, { status: 415 });
  const base = process.env.CATALOG_API_URL!.replace(/\/+$/, "");
  try {
    const res = await fetch(`${base}/v1/shops/${slug}/reservations`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Proxy-Token": process.env.CATALOG_PROXY_TOKEN ?? "",
        "X-Client-IP": clientAddress(request.headers.get("x-forwarded-for")),
      },
      body: "{}",
      cache: "no-store",
      signal: AbortSignal.timeout(6000),
    });
    return Response.json(await res.json(), { status: res.status, headers: { "Cache-Control": "no-store" } });
  } catch {
    return Response.json({}, { status: 503 });
  }
}
