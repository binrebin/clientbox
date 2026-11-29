import jsQR from "jsqr";
import QRCode from "qrcode";
import { describe, expect, it } from "vitest";
import { qrSvg, scanUrl } from "@/lib/qrimage";
import { healthTargets, isLoopbackUrl, isTestPageEnabled, probe, testCallNumber } from "@/lib/testmode";

describe("test page gate", () => {
  it("is off unless enabled exactly", () => {
    expect(isTestPageEnabled({})).toBe(false);
    expect(isTestPageEnabled({ TEST_PAGE_ENABLED: "1" })).toBe(false);
    expect(isTestPageEnabled({ TEST_PAGE_ENABLED: "true" })).toBe(true);
  });
  it("uses a test number only when enabled and well formed", () => {
    const on = { TEST_PAGE_ENABLED: "true", TEST_CALL_NUMBER: "+910000000000" };
    expect(testCallNumber(on)).toBe("+910000000000");
    expect(testCallNumber({ ...on, TEST_PAGE_ENABLED: "false" })).toBeNull();
    expect(testCallNumber({ ...on, TEST_CALL_NUMBER: "98765" })).toBeNull();
  });
});

describe("test page helpers", () => {
  it("spots addresses another phone cannot open", () => {
    expect(isLoopbackUrl("http://localhost:3000")).toBe(true);
    expect(isLoopbackUrl("http://127.0.0.1:3000")).toBe(true);
    expect(isLoopbackUrl("http://192.168.1.20:3000")).toBe(false);
  });
  it("parses health targets and reports failures without throwing", async () => {
    const targets = healthTargets({ TEST_HEALTH_TARGETS: "a=http://a/readyz, bad=ftp://x,," });
    expect(targets).toEqual([{ name: "a", url: "http://a/readyz" }]);
    const down = (async () => { throw new Error("refused"); }) as typeof fetch;
    expect(await probe(targets[0], down)).toEqual({ name: "a", ok: false });
  });
});

describe("QR image", () => {
  it("decodes back to the scan link at the printed error-correction level", async () => {
    const url = scanUrl("https://example.test", "demo2kc");
    expect(await qrSvg(url)).toContain("<svg");
    const { modules } = QRCode.create(url, { errorCorrectionLevel: "Q" });
    const scale = 4, quiet = 4, side = (modules.size + quiet * 2) * scale;
    const pixels = new Uint8ClampedArray(side * side * 4).fill(255);
    for (let y = 0; y < side; y++)
      for (let x = 0; x < side; x++) {
        const mx = Math.floor(x / scale) - quiet, my = Math.floor(y / scale) - quiet;
        if (mx >= 0 && my >= 0 && mx < modules.size && my < modules.size && modules.get(my, mx))
          pixels.fill(0, (y * side + x) * 4, (y * side + x) * 4 + 3);
      }
    expect(jsQR(pixels, side, side)?.data).toBe(url);
  });
});
