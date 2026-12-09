import { Fragment, type ReactNode } from "react";

import { cn } from "@/lib/utils";

/**
 * A section's heading, set large. Each word sits in its own mask, so a
 * scene can raise the words into place one after another (see rise). The
 * spaces are text between the masks, so the line breaks like a sentence.
 */
export function Heading({
  text,
  className,
}: {
  text: string;
  className?: string;
}) {
  return (
    <h2
      className={cn(
        "font-heading text-[clamp(3rem,7.8vw,7rem)] leading-[0.93] font-extrabold tracking-[-0.05em] text-balance",
        className,
      )}
    >
      {text.split(" ").map((word, index) => (
        <Fragment key={index}>
          {index > 0 && " "}
          {/* The mask reaches below the baseline, so descenders show. */}
          <span className="-mb-[0.12em] inline-block overflow-hidden pb-[0.12em] align-top">
            <span data-rise className="inline-block">
              {word}
            </span>
          </span>
        </Fragment>
      ))}
    </h2>
  );
}

/** The one-line lede under a heading: words, with a command pill inline. */
export function Lede({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <p
      data-lede
      className={cn(
        "flex flex-wrap items-center gap-x-3.5 gap-y-2 font-heading text-[clamp(1.25rem,2.1vw,1.875rem)] leading-[1.2] font-bold tracking-[-0.02em]",
        className,
      )}
    >
      {children}
    </p>
  );
}

/** A command set inside a lede, on an ink pill. */
export function Pill({ children }: { children: ReactNode }) {
  return (
    <code className="rounded-xl bg-ink px-3.5 py-1 font-mono text-[0.75em] leading-[1.6] font-bold tracking-normal whitespace-nowrap text-white">
      {children}
    </code>
  );
}

/**
 * Raises a heading's words into place and brings its lede up after them,
 * from `at` in `tl`.
 */
export function rise(
  tl: gsap.core.Timeline,
  root: Element,
  at: gsap.Position = 0,
) {
  const words = root.querySelectorAll("[data-rise]");
  tl.from(
    words,
    { yPercent: 110, duration: 0.8, ease: "power4.out", stagger: 0.06 },
    at,
  );
  const lede = root.querySelector("[data-lede]");
  if (lede)
    tl.from(
      lede,
      { autoAlpha: 0, y: 16, duration: 0.6, ease: "power3.out" },
      "<0.25",
    );
}
