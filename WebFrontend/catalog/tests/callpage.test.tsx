import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, describe, expect, it, vi } from "vitest";
import CallPage, { generateMetadata } from "@/app/[lang]/s/[slug]/call/page";
import { MESSAGES } from "@/lib/messages";

vi.mock("next/headers", () => ({ headers: async () => new Headers({ "user-agent": "Android" }) }));

const params = () => Promise.resolve({ lang: "en", slug: "sample-appliance-care-kochi" });
const render = async () => renderToStaticMarkup(await CallPage({ params: params(), searchParams: Promise.resolve({}) }));

describe("call page", () => {
  afterEach(() => vi.unstubAllEnvs());

  it("has a title naming the shop", async () => {
    const meta = await generateMetadata({ params: params(), searchParams: Promise.resolve({}) });
    expect(meta.title).toBe("Call this shop — Sample Appliance Care");
    expect(meta.robots).toEqual({ index: false, follow: true });
  });
  it("offers no dialer, app button or call notice for a shop with no number", async () => {
    vi.stubEnv("TEST_PAGE_ENABLED", "false");
    const html = await render();
    expect(html).toContain(MESSAGES.en.callUnavailable);
    expect(html).not.toContain("tel:");
    expect(html).not.toContain("intent://");
    expect(html).not.toContain(MESSAGES.en.openAndroid);
    expect(html).not.toContain("opens your phone");
  });
  it("offers all three when there is a number to call", async () => {
    vi.stubEnv("TEST_PAGE_ENABLED", "true");
    vi.stubEnv("TEST_CALL_NUMBER", "+910000000000");
    const html = await render();
    expect(html).toContain('href="tel:+910000000000"');
    expect(html).toContain("intent://q/demo2kc");
    expect(html).toContain("opens your phone");
    expect(html).not.toContain(MESSAGES.en.callUnavailable);
  });
});
