import { callPagePath, isQrCode } from "@/lib/qr";
import { getShopByQrCode } from "@/lib/shops";

export const dynamic = "force-dynamic";

/** The only URL printed on a sticker. */
export async function GET(request: Request, ctx: RouteContext<"/q/[code]">) {
  const { code } = await ctx.params;
  const shop = isQrCode(code) ? await getShopByQrCode(code) : undefined;
  if (!shop) return new Response("This QR code is not active.\n", { status: 404, headers: { "X-Robots-Tag": "noindex" } });
  // 307 and no-store: a code can be repointed. The relative Location survives proxies.
  return new Response(null, {
    status: 307,
    headers: {
      Location: callPagePath(shop, request.headers.get("accept-language")),
      "Cache-Control": "no-store",
      Vary: "Accept-Language",
      "X-Robots-Tag": "noindex",
    },
  });
}
