import { back, call, configured, refused, sameOrigin, sessionCookie } from "@/lib/owner";

export const dynamic = "force-dynamic";

export async function POST(request: Request) {
  if (!configured() || !sameOrigin(request)) return refused();
  const form = await request.formData();
  try {
    const res = await call("crm", "/v1/owner/login", "", {
      username: String(form.get("username") ?? ""),
      password: String(form.get("password") ?? ""),
    });
    if (res.status === 401) return back("?error=refused");
    const body = (await res.json()) as { token?: string; expiresInSeconds?: number };
    if (!res.ok || !/^[A-Za-z0-9_-]{40,}$/.test(body.token ?? "")) return back("?error=unavailable");
    return back("", sessionCookie(body.token!, Math.floor(body.expiresInSeconds ?? 0)));
  } catch {
    return back("?error=unavailable");
  }
}
