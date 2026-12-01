import { back, call, configured, cookieValue, refused, sameOrigin, sessionCookie } from "@/lib/owner";

export const dynamic = "force-dynamic";

export async function POST(request: Request) {
  if (!configured() || !sameOrigin(request)) return refused();
  const token = cookieValue(request.headers.get("cookie"));
  const clear = sessionCookie("", 0);
  if (!token) return back("", clear);
  try {
    const res = await call("crm", "/v1/owner/logout", token, {});
    // If the server could not end it, say so: the session may still be live.
    return back(res.ok || res.status === 401 ? "" : "?error=logout", clear);
  } catch {
    return back("?error=logout", clear);
  }
}
