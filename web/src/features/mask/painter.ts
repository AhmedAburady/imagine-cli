// Painting model of the mask editor, kept out of React: each region owns an
// offscreen canvas at the size the edit runs at, where strokes are drawn in
// white and erased to transparent. Exported masks are those strokes on
// black, so white means "edit" exactly as the API reads it.

export type Tool = "brush" | "eraser";

// History keeps, per change, only the rectangle it touched, and at most
// this many bytes of them per region: a 2048x2048 canvas is 16 MiB, so
// whole-canvas copies would run to gigabytes over a few regions.
const HISTORY_BYTES = 48 * 1024 * 1024;

// A patch is a rectangle of a layer's pixels as they were.
interface Patch {
  x: number;
  y: number;
  data: ImageData;
}

// The smallest brush, in image pixels.
export const MIN_BRUSH = 2;

// Region tints, in the order regions are added: the brand palette.
export const REGION_TONES = [
  "#ff7ad9", // pink
  "#3ee86b", // green
  "#dfff2e", // lime
  "#8b2cff", // violet
] as const;

export class RegionLayer {
  readonly canvas: HTMLCanvasElement;
  private readonly ctx: CanvasRenderingContext2D;
  private undoStack: Patch[] = [];
  private redoStack: Patch[] = [];
  private last: { x: number; y: number } | null = null;
  // While a stroke runs: the layer before it, and the box it has touched.
  private before: ImageData | null = null;
  private box: { x0: number; y0: number; x1: number; y1: number } | null = null;

  constructor(width: number, height: number) {
    this.canvas = document.createElement("canvas");
    this.canvas.width = width;
    this.canvas.height = height;
    const ctx = this.canvas.getContext("2d", { willReadFrequently: true });
    if (!ctx) throw new Error("this browser cannot draw on a canvas");
    this.ctx = ctx;
  }

  get canUndo() {
    return this.undoStack.length > 0;
  }

  get canRedo() {
    return this.redoStack.length > 0;
  }

  // isEmpty reports whether nothing is painted (no pixel would be white).
  isEmpty(): boolean {
    const { data } = this.ctx.getImageData(
      0,
      0,
      this.canvas.width,
      this.canvas.height,
    );
    for (let i = 3; i < data.length; i += 4) if (data[i] > 127) return false;
    return true;
  }

  begin(x: number, y: number, size: number, tool: Tool) {
    this.before = this.read();
    this.box = null;
    this.last = { x, y };
    this.stroke(x, y, size, tool);
  }

  extend(x: number, y: number, size: number, tool: Tool) {
    if (this.last) this.stroke(x, y, size, tool);
  }

  // end keeps what the stroke changed: its box as it was before.
  end() {
    this.last = null;
    const { before, box } = this;
    this.before = this.box = null;
    if (!before || !box) return;
    const x = Math.max(0, Math.floor(box.x0));
    const y = Math.max(0, Math.floor(box.y0));
    const w = Math.min(this.canvas.width, Math.ceil(box.x1)) - x;
    const h = Math.min(this.canvas.height, Math.ceil(box.y1)) - y;
    if (w <= 0 || h <= 0) return;
    this.record({ x, y, data: crop(before, x, y, w, h) });
  }

  clear() {
    this.settle();
    this.record({ x: 0, y: 0, data: this.read() });
    this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);
  }

  undo() {
    this.settle();
    const p = this.undoStack.pop();
    if (p) this.redoStack.push(this.swap(p));
  }

  redo() {
    this.settle();
    const p = this.redoStack.pop();
    if (p) this.undoStack.push(this.swap(p));
  }

  // paintedSpan is the horizontal extent of the strokes, in pixels, or
  // null when nothing is painted.
  paintedSpan(): { left: number; right: number } | null {
    const { width, height } = this.canvas;
    const { data } = this.ctx.getImageData(0, 0, width, height);
    let left = width;
    let right = -1;
    for (let y = 0; y < height; y++) {
      for (let x = 0; x < width; x++) {
        if (data[(y * width + x) * 4 + 3] > 127) {
          if (x < left) left = x;
          if (x > right) right = x;
        }
      }
    }
    return right < 0 ? null : { left, right };
  }

  // exportMask is the strokes as a black-and-white PNG.
  exportMask(): Promise<Blob> {
    const out = document.createElement("canvas");
    out.width = this.canvas.width;
    out.height = this.canvas.height;
    const ctx = out.getContext("2d");
    if (!ctx) throw new Error("this browser cannot draw on a canvas");
    ctx.fillStyle = "#000";
    ctx.fillRect(0, 0, out.width, out.height);
    ctx.drawImage(this.canvas, 0, 0);
    return toPNG(out);
  }

  private stroke(x: number, y: number, size: number, tool: Tool) {
    const from = this.last ?? { x, y };
    const ctx = this.ctx;
    ctx.save();
    ctx.globalCompositeOperation =
      tool === "eraser" ? "destination-out" : "source-over";
    ctx.strokeStyle = "#fff";
    ctx.fillStyle = "#fff";
    ctx.lineWidth = size;
    ctx.lineCap = "round";
    ctx.lineJoin = "round";
    ctx.beginPath();
    if (from.x === x && from.y === y) {
      ctx.arc(x, y, size / 2, 0, Math.PI * 2);
      ctx.fill();
    } else {
      ctx.moveTo(from.x, from.y);
      ctx.lineTo(x, y);
      ctx.stroke();
    }
    ctx.restore();
    // Grow the stroke's box by the segment, the brush and its antialiasing.
    const pad = size / 2 + 2;
    const b = this.box;
    this.box = {
      x0: Math.min(b?.x0 ?? Infinity, from.x - pad, x - pad),
      y0: Math.min(b?.y0 ?? Infinity, from.y - pad, y - pad),
      x1: Math.max(b?.x1 ?? -Infinity, from.x + pad, x + pad),
      y1: Math.max(b?.y1 ?? -Infinity, from.y + pad, y + pad),
    };
    this.last = { x, y };
  }

  // settle finishes a stroke still being drawn, so history changes (undo,
  // redo, clear) apply after it rather than under it. The pointer then
  // draws nothing more until it is lifted.
  private settle() {
    if (this.before) this.end();
  }

  // record adds a change to the history, dropping the oldest ones past the
  // byte budget; a new change ends the redo line.
  private record(p: Patch) {
    this.undoStack.push(p);
    this.redoStack = [];
    let bytes = this.undoStack.reduce((n, q) => n + q.data.data.byteLength, 0);
    while (bytes > HISTORY_BYTES && this.undoStack.length > 1) {
      bytes -= this.undoStack.shift()!.data.data.byteLength;
    }
  }

  // swap puts p's pixels back and returns the ones it replaced, the patch
  // that undoes it.
  private swap(p: Patch): Patch {
    const now = this.ctx.getImageData(p.x, p.y, p.data.width, p.data.height);
    this.ctx.putImageData(p.data, p.x, p.y);
    return { x: p.x, y: p.y, data: now };
  }

  private read() {
    return this.ctx.getImageData(0, 0, this.canvas.width, this.canvas.height);
  }
}

// crop copies a w x h rectangle at (x, y) out of src.
function crop(src: ImageData, x: number, y: number, w: number, h: number) {
  const out = new ImageData(w, h);
  for (let row = 0; row < h; row++) {
    const from = ((y + row) * src.width + x) * 4;
    out.data.set(src.data.subarray(from, from + w * 4), row * w * 4);
  }
  return out;
}

// drawTinted paints a region's strokes onto ctx in its colour.
export function drawTinted(
  ctx: CanvasRenderingContext2D,
  layer: RegionLayer,
  color: string,
  alpha: number,
  scratch: HTMLCanvasElement,
) {
  const s = scratch.getContext("2d");
  if (!s) return;
  if (
    scratch.width !== layer.canvas.width ||
    scratch.height !== layer.canvas.height
  ) {
    scratch.width = layer.canvas.width;
    scratch.height = layer.canvas.height;
  }
  s.globalCompositeOperation = "source-over";
  s.clearRect(0, 0, scratch.width, scratch.height);
  s.drawImage(layer.canvas, 0, 0);
  s.globalCompositeOperation = "source-in";
  s.fillStyle = color;
  s.fillRect(0, 0, scratch.width, scratch.height);
  ctx.save();
  ctx.globalAlpha = alpha;
  ctx.drawImage(scratch, 0, 0);
  ctx.restore();
}

// loadBase draws the image upright (EXIF orientation applied, as the API
// reads it) at the size the edit runs at, and reports transparency, which a
// mask edit refuses.
export async function loadBase(
  blob: Blob,
): Promise<{ bitmap: ImageBitmap; width: number; height: number }> {
  const bitmap = await createImageBitmap(blob, {
    imageOrientation: "from-image",
  });
  return { bitmap, width: bitmap.width, height: bitmap.height };
}

export function renderBase(
  bitmap: ImageBitmap,
  width: number,
  height: number,
): { canvas: HTMLCanvasElement; opaque: boolean } {
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d", { willReadFrequently: true });
  if (!ctx) throw new Error("this browser cannot draw on a canvas");
  ctx.imageSmoothingQuality = "high";
  ctx.drawImage(bitmap, 0, 0, width, height);
  const { data } = ctx.getImageData(0, 0, width, height);
  let opaque = true;
  for (let i = 3; i < data.length; i += 4) {
    if (data[i] < 255) {
      opaque = false;
      break;
    }
  }
  return { canvas, opaque };
}

export function toPNG(canvas: HTMLCanvasElement): Promise<Blob> {
  return new Promise((resolve, reject) =>
    canvas.toBlob(
      (b) => (b ? resolve(b) : reject(new Error("could not encode a PNG"))),
      "image/png",
    ),
  );
}
