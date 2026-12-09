// Mirrors providers.MaskSpec: a base holds minTiles to maxTiles 32x32-px
// tiles (partial tiles count), at no more than maxRatio:1.

export interface Limits {
  minTiles: number;
  maxTiles: number;
  maxRatio: number;
}

export type Fit =
  | { ok: true; width: number; height: number; scaled: boolean }
  | { ok: false; reason: string };

// squareSide is the side of a square image of about this many tiles.
function squareSide(n: number): number {
  return Math.floor(Math.sqrt(n)) * 32;
}

export function tiles(w: number, h: number): number {
  return Math.ceil(w / 32) * Math.ceil(h / 32);
}

// fitToLimits picks the size the edit runs at: the image's own when it fits,
// else the largest same-shape size under the tile ceiling.
export function fitToLimits(w: number, h: number, limits: Limits): Fit {
  if (Math.max(w, h) > Math.min(w, h) * limits.maxRatio) {
    return {
      ok: false,
      reason: `${w}x${h} is wider than the 1:${limits.maxRatio} to ${limits.maxRatio}:1 a mask edit accepts.`,
    };
  }
  if (tiles(w, h) < limits.minTiles) {
    return {
      ok: false,
      reason: `${w}x${h} is too small for a mask edit (at least about ${squareSide(limits.minTiles)}x${squareSide(limits.minTiles)}).`,
    };
  }
  if (tiles(w, h) <= limits.maxTiles) {
    return { ok: true, width: w, height: h, scaled: false };
  }
  let scale = Math.sqrt((limits.maxTiles * 1024) / (w * h));
  let width = Math.floor(w * scale);
  let height = Math.floor(h * scale);
  while (tiles(width, height) > limits.maxTiles) {
    scale *= 0.995;
    width = Math.floor(w * scale);
    height = Math.floor(h * scale);
  }
  // Rounding both sides down can tip a shape at the ratio limit just past
  // it; trim the long side back.
  if (width > height * limits.maxRatio) width = height * limits.maxRatio;
  if (height > width * limits.maxRatio) height = width * limits.maxRatio;
  return { ok: true, width, height, scaled: true };
}
