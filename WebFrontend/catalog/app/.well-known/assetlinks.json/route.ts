import { assetLinks } from "@/lib/applinks";

// Read at request time: the certificate fingerprint is a deployment setting.
export const dynamic = "force-dynamic";

export function GET() {
  const body = assetLinks();
  return body ? Response.json(body) : new Response("Not configured.\n", { status: 404 });
}
