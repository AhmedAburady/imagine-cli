// Painting model of the mask editor, kept out of React: each region owns an
// offscreen canvas at the size the edit runs at, where strokes are drawn in
// white and erased to transparent. Exported masks are those strokes on
// black, so white means "edit" exactly as the API reads it.

export type Tool = "brush" | "eraser";

const HISTORY_LIMIT = 40;

// Region fills, in the order regions are added: the brand palette, each
// with the ink that reads on it.
export const REGION_TONES = [
  { color: "#ff7ad9", ink: "#0a0a0a" }, // pink
  { color: "#3ee86b", ink: "#0a0a0a" }, // green
  { color: "#dfff2e", ink: "#0a0a0a" }, // lime
  { color: "#8b2cff", ink: "#ffffff" }, // violet
] as const;

export class RegionLayer {
  readonly canvas: HTMLCanvasElement;
  private readonly ctx: CanvasRenderingContext2D;
  private undoStack: ImageData[] = [];
  private redoStack: ImageData[] = [];
  private last: { x: number; y: number } | null = null;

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
    this.snapshot();
    this.last = { x, y };
    this.stroke(x, y, size, tool);
  }

  extend(x: number, y: number, size: number, tool: Tool) {
    if (this.last) this.stroke(x, y, size, tool);
  }

  end() {
    this.last = null;
  }

  clear() {
    this.snapshot();
    this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);
  }

  undo() {
    const prev = this.undoStack.pop();
    if (!prev) return;
    this.redoStack.push(this.read());
    this.ctx.putImageData(prev, 0, 0);
  }

  redo() {
    const next = this.redoStack.pop();
    if (!next) return;
    this.undoStack.push(this.read());
    this.ctx.putImageData(next, 0, 0);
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
    this.last = { x, y };
  }

  private snapshot() {
    this.undoStack.push(this.read());
    if (this.undoStack.length > HISTORY_LIMIT) this.undoStack.shift();
    this.redoStack = [];
  }

  private read() {
    return this.ctx.getImageData(0, 0, this.canvas.width, this.canvas.height);
  }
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
