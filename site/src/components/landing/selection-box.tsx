import type { ReactNode } from "react";

import { cn } from "@/lib/utils";

/** The eight handles of a selection, corners then edge middles. */
const HANDLES = [
  "left-0 top-0",
  "left-1/2 top-0",
  "left-full top-0",
  "left-full top-1/2",
  "left-full top-full",
  "left-1/2 top-full",
  "left-0 top-full",
  "left-0 top-1/2",
];

/** Where a selection sits, in the picture's own units. Leave out the size
 * to fit the selection to its children. */
export type Box = { x: number; y: number; width?: number; height?: number };

const share = (value: number | undefined, of: number) =>
  value === undefined ? undefined : `${(value / of) * 100}%`;

/**
 * A vector editor's selection around one item of a picture: a thin violet
 * frame, its eight handles and a tag naming the item. `box` is in the
 * picture's own units, out of `width` × `height`, so the selection follows
 * the picture as it scales. Given children, it frames them, and without a
 * size it fits them. The parts carry data-select-frame, data-select-handle
 * and data-select-tag for a scene to animate.
 */
export function SelectionBox({
  box,
  width,
  height,
  label,
  children,
  className,
}: {
  box: Box;
  width: number;
  height: number;
  label: string;
  children?: ReactNode;
  className?: string;
}) {
  return (
    <div
      data-select
      style={{
        left: share(box.x, width),
        top: share(box.y, height),
        width: share(box.width, width),
        height: share(box.height, height),
      }}
      className={cn("pointer-events-none absolute", className)}
    >
      {children}
      <div aria-hidden className="absolute inset-0">
        <div
          data-select-frame
          className="absolute inset-0 border-[1.5px] border-violet"
        />
        {HANDLES.map((place) => (
          <span
            key={place}
            data-select-handle
            className={cn(
              "absolute size-2 -translate-x-1/2 -translate-y-1/2 border-[1.5px] border-violet bg-white",
              place,
            )}
          />
        ))}
        <span
          data-select-tag
          className="absolute bottom-full -left-px mb-1.5 bg-violet px-1.5 py-0.5 font-mono text-[11px] leading-4 font-bold whitespace-pre text-white sm:text-[13px] sm:leading-5"
        >
          {label}
        </span>
      </div>
    </div>
  );
}
