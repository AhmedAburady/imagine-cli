import { Link } from "@tanstack/react-router";
import { ArrowRight, Book } from "lucide-react";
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

/**
 * A section's head: its heading and lede on the left, and on the right,
 * level with the lede's foot, the link to its docs. On a phone the link
 * comes under the lede.
 */
export function SectionHead({
  link,
  children,
}: {
  link?: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-7 lg:flex-row lg:items-end lg:justify-between lg:gap-12">
      <div className="flex min-w-0 flex-col gap-7">{children}</div>
      {link && <div className="lg:shrink-0 lg:pb-1">{link}</div>}
    </div>
  );
}

/**
 * The way from a section to its page in the docs, beside the lede: a
 * compact button in the finale's family, naming where it goes. Ink on the
 * light sections, white on the dark ones (`onDark`). `page` is the docs
 * path after /docs; `hash` a heading on it.
 */
export function DocsLink({
  page,
  hash,
  onDark,
  children,
}: {
  page: string;
  hash?: string;
  onDark?: boolean;
  children: ReactNode;
}) {
  return (
    <Link
      to="/docs/$"
      params={{ _splat: page }}
      hash={hash}
      data-docs-link
      data-enter
      className={cn(
        "group flex h-11 w-fit items-center gap-2.5 rounded-[14px] px-4.5 font-heading text-[16px] leading-none font-bold outline-none focus-visible:ring-4",
        onDark
          ? "bg-white text-ink hover:bg-white/85 focus-visible:ring-white/30"
          : "bg-ink text-white hover:bg-ink/85 focus-visible:ring-ink/30",
      )}
    >
      <Book aria-hidden className="size-[18px]" />
      {children}
      <ArrowRight
        aria-hidden
        className="size-[18px] transition-transform duration-200 group-hover:translate-x-0.5 motion-reduce:transition-none"
      />
    </Link>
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
 * Raises a section's heading words into place, then brings its lede and
 * its docs link up, when the heading comes into view. Call it inside the section's useGSAP.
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
  const docs = root.querySelector("[data-docs-link]");
  if (docs)
    tl.from(
      docs,
      { autoAlpha: 0, y: 12, duration: 0.5, ease: "power3.out" },
      "<0.15",
    );
  playOnEnter(heading, tl, "top 85%");
}
