import { useEffect, useRef, useState } from "react";

import { cn } from "@/lib/utils";

import { drawTinted, type Tool } from "./painter";
import type { Region } from "./types";
import { stageFrame, useFit } from "./use-fit";

// What the stage needs of a region.
type StageRegion = Pick<Region, "id" | "color" | "layer">;

interface MaskStageProps {
  base: HTMLCanvasElement;
  regions: StageRegion[];
  activeId: number;
  tool: Tool;
  size: number; // brush diameter in image pixels
  showMasks: boolean;
  disabled: boolean;
  revision: number; // bumps whenever a layer changes outside a stroke
  onStrokeEnd: () => void;
}

// MaskStage shows the image with every region's strokes tinted over it and
// paints into the active region. The canvas runs at the edit's size; CSS
// fits it to the space, and pointer positions map back to image pixels.
export function MaskStage({
  base,
  regions,
  activeId,
  tool,
  size,
  showMasks,
  disabled,
  revision,
  onStrokeEnd,
}: MaskStageProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [scratch] = useState(() => document.createElement("canvas"));
  const drawing = useRef(false);
  const frame = useRef(0);
  const [cursor, setCursor] = useState<{
    x: number;
    y: number;
    d: number;
  } | null>(null);

  const active = regions.find((r) => r.id === activeId);

  const { boxRef, style: fitStyle } = useFit(base.width, base.height);

  // paint draws the stage on the next frame, at most once a frame: during
  // a stroke, from the pointer handlers.
  const paint = () => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    cancelAnimationFrame(frame.current);
    frame.current = requestAnimationFrame(() =>
      drawStage(canvas, base, regions, activeId, showMasks, scratch),
    );
  };

  // Otherwise the canvas follows what it shows. Layers change in place, so
  // revision stands in for them; the brush cursor's re-renders on every
  // pointer move don't repaint.
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const id = requestAnimationFrame(() =>
      drawStage(canvas, base, regions, activeId, showMasks, scratch),
    );
    return () => cancelAnimationFrame(id);
  }, [base, regions, activeId, showMasks, scratch, revision]);
  useEffect(() => () => cancelAnimationFrame(frame.current), []);

  // A stroke ends on pointer up, and also when the browser takes the
  // pointer away (a touch gesture, an OS dialog), so none stays armed.
  const endStroke = () => {
    if (!drawing.current || !active) return;
    drawing.current = false;
    active.layer.end();
    onStrokeEnd();
  };

  const toImage = (e: React.PointerEvent<HTMLCanvasElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    const scale = base.width / rect.width;
    return {
      x: (e.clientX - rect.left) * scale,
      y: (e.clientY - rect.top) * scale,
      scale,
      rect,
    };
  };

  const moveCursor = (e: React.PointerEvent<HTMLCanvasElement>) => {
    const { scale, rect } = toImage(e);
    setCursor({
      x: e.clientX - rect.left,
      y: e.clientY - rect.top,
      d: size / scale,
    });
  };

  return (
    <div
      ref={boxRef}
      className="flex size-full min-h-0 min-w-0 items-center justify-center"
    >
      <div className="relative leading-none">
        <canvas
          ref={canvasRef}
          width={base.width}
          height={base.height}
          aria-label="Image with the painted mask regions"
          className={cn("block touch-none select-none", stageFrame)}
          style={{ ...fitStyle, cursor: disabled ? "default" : "none" }}
          onPointerDown={(e) => {
            if (disabled || !active || e.button !== 0) return;
            e.currentTarget.setPointerCapture(e.pointerId);
            drawing.current = true;
            const p = toImage(e);
            active.layer.begin(p.x, p.y, size, tool);
            paint();
          }}
          onPointerMove={(e) => {
            moveCursor(e);
            if (!drawing.current || !active) return;
            const p = toImage(e);
            active.layer.extend(p.x, p.y, size, tool);
            paint();
          }}
          onPointerUp={endStroke}
          onPointerCancel={() => {
            endStroke();
            setCursor(null);
          }}
          onPointerLeave={() => setCursor(null)}
        />
        {cursor && !disabled && (
          <div
            aria-hidden
            className="pointer-events-none absolute rounded-full border-2 border-white mix-blend-difference"
            style={{
              left: cursor.x - cursor.d / 2,
              top: cursor.y - cursor.d / 2,
              width: cursor.d,
              height: cursor.d,
              borderStyle: tool === "eraser" ? "dashed" : "solid",
            }}
          />
        )}
      </div>
    </div>
  );
}

// drawStage draws the base and, unless hidden, every region's strokes
// tinted in its colour, the active one stronger.
function drawStage(
  canvas: HTMLCanvasElement,
  base: HTMLCanvasElement,
  regions: StageRegion[],
  activeId: number,
  showMasks: boolean,
  scratch: HTMLCanvasElement,
) {
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  ctx.drawImage(base, 0, 0);
  if (!showMasks) return;
  for (const r of regions) {
    drawTinted(ctx, r.layer, r.color, r.id === activeId ? 0.55 : 0.35, scratch);
  }
}
