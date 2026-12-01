/** Server-side access to the owner APIs. The browser never reaches them. */
type Env = Record<string, string | undefined>;

export const COOKIE = "gb_owner";

export const configured = (env: Env = process.env): boolean => !!env.OWNER_CRM_URL && !!env.OWNER_NOTIFIER_URL;

/**
 * The session cookie: unreadable by scripts and never sent from another site.
 * Secure unless switched off for plain-http testing on a local network.
 */
export const sessionCookie = (token: string, maxAge: number, env: Env = process.env): string =>
  `${COOKIE}=${token}; Path=/; HttpOnly; SameSite=Strict; Max-Age=${maxAge}` +
  (env.OWNER_COOKIE_SECURE === "false" ? "" : "; Secure");

/**
 * True only for a form posted by this site. Browsers send Origin on every POST;
 * a missing or different one is refused. A proxy in front must keep Host.
 */
export function sameOrigin(request: Request): boolean {
  const origin = request.headers.get("origin");
  try {
    return !!origin && new URL(origin).host === request.headers.get("host");
  } catch {
    return false;
  }
}

export const cookieValue = (header: string | null): string =>
  header?.split(";").map((p) => p.trim()).find((p) => p.startsWith(`${COOKIE}=`))?.slice(COOKIE.length + 1) ?? "";

/** Thrown when the session is missing, expired or ended. */
export class SignedOut extends Error {}

type Service = "crm" | "notifier";
const base = (s: Service) => (s === "crm" ? process.env.OWNER_CRM_URL! : process.env.OWNER_NOTIFIER_URL!).replace(/\/+$/, "");

export function call(service: Service, path: string, token: string, body?: unknown): Promise<Response> {
  const headers: Record<string, string> = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  return fetch(`${base(service)}${path}`, {
    method: body === undefined ? "GET" : "POST",
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: "no-store",
    signal: AbortSignal.timeout(6000),
  });
}

async function read<T>(service: Service, path: string, token: string): Promise<T> {
  const res = await call(service, path, token);
  if (res.status === 401) throw new SignedOut();
  if (!res.ok) throw new Error(`${service} answered ${res.status}`);
  return (await res.json()) as T;
}

export type Branch = { id: string; name: string; locality: string };
export type Ticket = { number: string; branchId: string; kind: string; product: string; urgent: boolean; status: string; createdAt: string };
export type Item = { id: number; branchId: string; kind: string; urgent: boolean; body: string; at: string; heard: boolean };
export type Dashboard = { name: string; branches: Branch[]; tickets: Ticket[]; items: Item[] };

export async function dashboard(token: string): Promise<Dashboard> {
  const [shop, tickets, inbox] = await Promise.all([
    read<{ name: string; branches: Branch[] }>("crm", "/v1/owner/me", token),
    read<{ tickets: Ticket[] }>("crm", "/v1/owner/tickets", token),
    read<{ items: Item[] }>("notifier", "/v1/owner/inbox", token),
  ]);
  return { name: shop.name, branches: shop.branches, tickets: tickets.tickets, items: inbox.items };
}

/** Back to the dashboard. The relative Location survives proxies. */
export const back = (query = "", cookie?: string): Response =>
  new Response(null, {
    status: 303,
    headers: { Location: `/${query}`, "Cache-Control": "no-store", ...(cookie ? { "Set-Cookie": cookie } : {}) },
  });

export const refused = (): Response => new Response("Refused.\n", { status: 403 });

/**
 * Runs a signed-in form action: checks the origin and session cookie, calls the
 * owner API, then returns to the dashboard.
 */
export async function act(request: Request, run: (form: FormData, token: string) => Promise<Response | null>): Promise<Response> {
  if (!configured() || !sameOrigin(request)) return refused();
  const token = cookieValue(request.headers.get("cookie"));
  if (!token) return back();
  try {
    const res = await run(await request.formData(), token);
    if (res === null) return back("?error=failed");
    if (res.status === 401) return back("", sessionCookie("", 0));
    return back(res.ok ? "" : "?error=failed");
  } catch {
    return back("?error=unavailable");
  }
}
