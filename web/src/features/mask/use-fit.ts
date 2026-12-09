import { useState } from "react";

// useFit sizes a width x height picture to fill the box it is given,
// enlarging as well as shrinking, so the editor and the result it turns
// into show at the same size. Pass boxRef as the box's ref: a React 19 ref
// callback whose cleanup stops watching the box. style is hidden until the
// box is measured.
export function useFit(width: number, height: number) {
  const [fit, setFit] = useState<{ width: number; height: number } | null>(
    null,
  );
  const boxRef = (box: HTMLDivElement | null) => {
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
  };
  const style = {
    width: fit?.width,
    height: fit?.height,
    visibility: fit ? ("visible" as const) : ("hidden" as const),
  };
  return { boxRef, style };
}

// The stage frame both the painting and the result sit in.
export const stageFrame = "rounded-2xl";
