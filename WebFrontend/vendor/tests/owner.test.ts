import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { POST as heard } from "@/app/api/heard/route";
import { POST as login } from "@/app/api/login/route";
import { POST as logout } from "@/app/api/logout/route";
import { POST as ticket } from "@/app/api/ticket/route";
import { cookieValue, dashboard, sameOrigin, sessionCookie, SignedOut } from "@/lib/owner";

const TOKEN = "t".repeat(43);

const post = (fields: Record<string, string>, headers: Record<string, string> = {}) =>
  new Request("http://shop.test/api", {
    method: "POST",
    headers: { host: "shop.test", origin: "http://shop.test", cookie: `gb_owner=${TOKEN}`, ...headers },
    body: new URLSearchParams(fields),
  });

let fetcher: ReturnType<typeof vi.fn<(url: string, init?: RequestInit) => Promise<Response>>>;
const answer = (res: () => Response) => {
  fetcher = vi.fn(async (_url: string, _init?: RequestInit) => res());
  vi.stubGlobal("fetch", fetcher);
};

beforeEach(() => {
  vi.stubEnv("OWNER_CRM_URL", "http://crm.test");
  vi.stubEnv("OWNER_NOTIFIER_URL", "http://notifier.test");
  answer(() => Response.json({ token: TOKEN, expiresInSeconds: 43200 }));
});
afterEach(() => {
  vi.unstubAllEnvs();
  vi.unstubAllGlobals();
});

describe("cross-site protection", () => {
  it("accepts only this site's own origin", () => {
    expect(sameOrigin(post({}))).toBe(true);
    for (const origin of ["http://evil.test", "http://shop.test.evil.test", "null", ""]) {
      expect(sameOrigin(post({}, { origin }))).toBe(false);
    }
  });
  it("refuses every action from another site without calling the server", async () => {
    for (const route of [login, logout, heard, ticket]) {
      const res = await route(post({ id: "1", number: "1234", status: "closed" }, { origin: "http://evil.test" }));
      expect(res.status).toBe(403);
    }
    expect(fetcher).not.toHaveBeenCalled();
  });
});

describe("session cookie", () => {
  it("is hidden from scripts, same-site only, and Secure unless switched off", () => {
    expect(sessionCookie("x", 10, {})).toBe("gb_owner=x; Path=/; HttpOnly; SameSite=Strict; Max-Age=10; Secure");
    expect(sessionCookie("x", 10, { OWNER_COOKIE_SECURE: "false" })).not.toContain("Secure");
    expect(cookieValue("a=1; gb_owner=abc; b=2")).toBe("abc");
    expect(cookieValue("not_gb_owner=abc")).toBe("");
  });
  it("is set only after a successful sign-in", async () => {
    const ok = await login(post({ username: "asha", password: "p" }));
    expect(ok.status).toBe(303);
    expect(ok.headers.get("set-cookie")).toContain(`gb_owner=${TOKEN}; Path=/; HttpOnly`);
    expect(ok.headers.get("location")).toBe("/");
    answer(() => Response.json({}, { status: 401 }));
    const no = await login(post({ username: "asha", password: "wrong" }));
    expect(no.headers.get("location")).toBe("/?error=refused");
    expect(no.headers.get("set-cookie")).toBeNull();
  });
  it("is cleared on sign-out, which also tells the server", async () => {
    const res = await logout(post({}));
    expect(res.headers.get("set-cookie")).toContain("Max-Age=0");
    expect(fetcher.mock.calls[0][0]).toBe("http://crm.test/v1/owner/logout");
    answer(() => new Response("", { status: 503 }));
    expect((await logout(post({}))).headers.get("location")).toBe("/?error=logout");
  });
});

describe("actions", () => {
  it("send the session, never a shop ID", async () => {
    await ticket(post({ number: "4071", status: "closed", vendorId: "someone-else" }));
    const [url, init] = fetcher.mock.calls[0];
    expect(url).toBe("http://crm.test/v1/owner/tickets/4071/status");
    expect(init!.headers).toMatchObject({ Authorization: `Bearer ${TOKEN}` });
    expect(init!.body).toBe('{"status":"closed"}');
  });
  it("never put a malformed number or ID into a request", async () => {
    await ticket(post({ number: "../../x", status: "closed" }));
    await heard(post({ id: "1/../2" }));
    expect(fetcher).not.toHaveBeenCalled();
  });
  it("clear a dead session", async () => {
    answer(() => new Response("", { status: 401 }));
    expect((await heard(post({ id: "1" }))).headers.get("set-cookie")).toContain("Max-Age=0");
    await expect(dashboard(TOKEN)).rejects.toBeInstanceOf(SignedOut);
  });
});
