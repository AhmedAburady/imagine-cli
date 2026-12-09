// The same mark as web/src/components/brand, drawn from the Paper file's
// Logo page. Keep the two in step.

import { cn } from "@/lib/utils";

// The pinwheel mark, from the brand's optical sizes: 6 blades with a heavy
// stroke at small sizes (favicon up to 96px), 8 lighter blades above that.
const SMALL = {
  blade: "M50 42 L50 6 C64.39 7.36 72 17.8 69.55 28.58 Z",
  count: 6,
  stroke: 4,
};
const LARGE = {
  blade: "M50 42 L50 6 C62.12 6.66 68.77 15.82 66.85 26.4 Z",
  count: 8,
  stroke: 2.4,
};

interface MarkProps {
  className?: string;
  /** Pick the 8-blade drawing for sizes past 96px. */
  large?: boolean;
  /** Spin slowly, as the brand's working state does. */
  spinning?: boolean;
}

// Mark draws in currentColor: set it with a text-* class.
export function Mark({ className, large, spinning }: MarkProps) {
  const { blade, count, stroke } = large ? LARGE : SMALL;
  return (
    <svg
      viewBox="0 0 100 100"
      aria-hidden
      className={cn(
        "shrink-0",
        spinning && "animate-spin [animation-duration:1.6s]",
        className,
      )}
    >
      {Array.from({ length: count }, (_, i) => (
        <path
          key={i}
          d={blade}
          transform={`rotate(${(360 / count) * i} 50 50)`}
          fill="currentColor"
          stroke="currentColor"
          strokeWidth={stroke}
          strokeLinejoin="round"
        />
      ))}
    </svg>
  );
}

const wordmarkSizes = {
  md: { mark: "size-6", text: "text-xl tracking-tight" },
  lg: { mark: "size-8", text: "text-2xl tracking-tighter" },
} as const;

// Wordmark is the mark with "imagine" set beside it, in the foreground with
// a lime mark on dark; pass className and markClassName to recolour it.
export function Wordmark({
  size = "md",
  className,
  markClassName,
}: {
  size?: keyof typeof wordmarkSizes;
  className?: string;
  markClassName?: string;
}) {
  const s = wordmarkSizes[size];
  return (
    <span className={cn("flex items-center gap-3", className)}>
      <Mark
        className={cn("text-foreground dark:text-lime", s.mark, markClassName)}
      />
      <span className={cn("font-heading font-extrabold", s.text)}>imagine</span>
    </span>
  );
}
