import { describe, expect, it } from "vite-plus/test";

import { fitToLimits, tiles } from "./geometry";

const limits = { minTiles: 256, maxTiles: 4096, maxRatio: 8 };

// The same bounds providers.MaskSpec enforces, probed live on 2026-12-09.
describe("fitToLimits", () => {
  it("keeps an image that fits", () => {
    expect(fitToLimits(1024, 768, limits)).toEqual({
      ok: true,
      width: 1024,
      height: 768,
      scaled: false,
    });
    expect(fitToLimits(2048, 2048, limits).ok).toBe(true);
    expect(fitToLimits(1024, 256, limits).ok).toBe(true);
  });

  it("scales a large image down to the tile ceiling, keeping its shape", () => {
    const fit = fitToLimits(4032, 3024, limits);
    if (!fit.ok) throw new Error(fit.reason);
    expect(fit.scaled).toBe(true);
    expect(tiles(fit.width, fit.height)).toBeLessThanOrEqual(4096);
    expect(tiles(fit.width, fit.height)).toBeGreaterThan(3800);
    expect(fit.width / fit.height).toBeCloseTo(4032 / 3024, 2);
  });

  it("refuses what no scaling fixes", () => {
    expect(fitToLimits(500, 400, limits)).toMatchObject({ ok: false });
    expect(fitToLimits(3000, 300, limits)).toMatchObject({ ok: false });
  });
});
