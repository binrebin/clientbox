import { appSiteAssociation } from "@/lib/applinks";

// Read at request time: the team ID is a deployment setting.
export const dynamic = "force-dynamic";

export function GET() {
  const body = appSiteAssociation();
  return body ? Response.json(body) : new Response("Not configured.\n", { status: 404 });
}
