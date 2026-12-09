import { useEffect, useEffectEvent, useRef, useState } from "react";

import { drawTinted, type RegionLayer, type Tool } from "./painter";

export interface StageRegion {
  id: number;
  color: string;
  layer: RegionLayer;
}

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
  const scratch = useRef<HTMLCanvasElement | null>(null);
  const drawing = useRef(false);
  const frame = useRef(0);
  const [cursor, setCursor] = useState<{
    x: number;
    y: number;
    d: number;
  } | null>(null);

  const active = regions.find((r) => r.id === activeId);

  const [boxRef, fit] = useFit(base.width, base.height);

  const paint = () => {
    cancelAnimationFrame(frame.current);
    frame.current = requestAnimationFrame(() => {
      const canvas = canvasRef.current;
      const ctx = canvas?.getContext("2d");
      if (!canvas || !ctx) return;
      scratch.current ??= document.createElement("canvas");
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      ctx.drawImage(base, 0, 0);
      if (!showMasks) return;
      for (const r of regions) {
        drawTinted(
          ctx,
          r.layer,
          r.color,
          r.id === activeId ? 0.55 : 0.35,
          scratch.current,
        );
      }
    });
  };

  // Repaint when what is drawn changes, not on every render: the brush
  // cursor re-renders on each pointer move.
  const repaint = useEffectEvent(paint);
  useEffect(() => repaint(), [base, regions, activeId, showMasks, revision]);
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
          data-revision={revision}
          className="block touch-none rounded-2xl select-none"
          style={{
            cursor: disabled ? "default" : "none",
            width: fit?.width,
            height: fit?.height,
            visibility: fit ? "visible" : "hidden",
          }}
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

// useFit sizes a width x height picture to fill the box it is given,
// enlarging as well as shrinking, so the editor and the result it turns into
// show at the same size.
export function useFit(width: number, height: number) {
  const boxRef = useRef<HTMLDivElement>(null);
  const [fit, setFit] = useState<{ width: number; height: number } | null>(
    null,
  );
  useEffect(() => {
    const box = boxRef.current;
    if (!box) return;
    const observer = new ResizeObserver(([entry]) => {
      const { width: w, height: h } = entry.contentRect;
      const scale = Math.min(w / width, h / height);
      setFit({
        width: Math.floor(width * scale),
        height: Math.floor(height * scale),
      });
    });
    observer.observe(box);
    return () => observer.disconnect();
  }, [width, height]);
  return [boxRef, fit] as const;
}
