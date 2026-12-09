import { Fragment, type ReactNode } from "react";

import { gsap } from "@/lib/gsap";
import { cn } from "@/lib/utils";

import { playOnEnter } from "./scene";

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
            <span data-rise data-enter className="inline-block">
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
      data-enter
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
    // On a phone a long command wraps between its words, never inside one.
    <code className="max-w-full rounded-xl bg-ink px-3.5 py-1 font-mono text-[0.75em] leading-[1.6] font-bold tracking-normal text-white sm:whitespace-nowrap [&_span]:whitespace-nowrap">
      {children}
    </code>
  );
}

/**
 * Raises a section's heading words into place, then brings its lede up,
 * when the heading comes into view. Call it inside the section's useGSAP.
 */
export function rise(root: Element) {
  const heading = root.querySelector("h2");
  if (!heading) return;
  const tl = gsap.timeline({ paused: true });
  tl.from(heading.querySelectorAll("[data-rise]"), {
    yPercent: 110,
    autoAlpha: 0,
    duration: 0.8,
    ease: "power4.out",
    stagger: 0.06,
  });
  const lede = root.querySelector("[data-lede]");
  if (lede)
    tl.from(
      lede,
      { autoAlpha: 0, y: 16, duration: 0.6, ease: "power3.out" },
      "<0.25",
    );
  playOnEnter(heading, tl, "top 85%");
}
