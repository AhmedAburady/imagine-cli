import { useId, useRef } from "react";

import { Mark } from "@/components/brand/mark";
import { gsap, useGSAP } from "@/lib/gsap";
import { cn } from "@/lib/utils";

import { SVG_POSTER as POSTER } from "./content";
import { playOnEnter } from "./scene";
import { SelectionBox } from "./selection-box";

/** The items an editor can select, back to front, as the SVG names them. */
const SELECTIONS = [
  { label: "<circle>", box: POSTER.circle.box },
  { label: "<path> flight-path", box: POSTER.path.box },
  { label: "<image> airplane", box: POSTER.airplane.box },
];

/**
 * Builds the poster the way the SVG stacks it, then selects it: the paper
 * shows, the sun pops in, the flight path draws itself, the airplane
 * lands at its end, the logo comes up, and an editor's selection snaps
 * onto each item in turn.
 */
function sequence(root: HTMLElement) {
  const q = gsap.utils.selector(root);
  // The path is dashed, so it draws through a solid twin in a mask.
  const draw = q<SVGPathElement>("[data-draw]")[0];
  const length = draw?.getTotalLength() ?? 0;

  const tl = gsap.timeline({ paused: true });
  tl.set(root, { autoAlpha: 1 }, 0)
    .from(
      root,
      {
        clipPath: "inset(0% 0% 100% 0% round 26px)",
        duration: 1,
        ease: "power4.inOut",
      },
      0,
    )
    .from(
      q("[data-circle]"),
      {
        scale: 0,
        transformOrigin: "50% 50%",
        duration: 0.6,
        ease: "back.out(2.2)",
      },
      0.6,
    )
    .fromTo(
      draw,
      { strokeDasharray: length, strokeDashoffset: length },
      { strokeDashoffset: 0, duration: 1.1, ease: "power2.inOut" },
      0.75,
    )
    .from(
      q("[data-airplane]"),
      {
        x: -140,
        y: 120,
        rotation: -8,
        transformOrigin: "50% 50%",
        autoAlpha: 0,
        duration: 0.9,
        ease: "power3.out",
      },
      1.45,
    )
    .from(
      q("[data-logo]"),
      {
        yPercent: 60,
        autoAlpha: 0,
        duration: 0.7,
        ease: "power3.out",
      },
      1.75,
    );

  // Selecting: each frame snaps on, its handles and tag a beat after.
  q("[data-select]").forEach((selection, index) => {
    const at = 2.6 + index * 0.22;
    const s = gsap.utils.selector(selection);
    tl.from(
      s("[data-select-frame]"),
      { autoAlpha: 0, scale: 1.04, duration: 0.25, ease: "power2.out" },
      at,
    )
      .from(
        s("[data-select-handle]"),
        { autoAlpha: 0, duration: 0.15, stagger: 0.015 },
        at + 0.08,
      )
      .from(
        s("[data-select-tag]"),
        { autoAlpha: 0, y: 4, duration: 0.2, ease: "power2.out" },
        at + 0.12,
      );
  });
  return tl;
}

/**
 * The poster as `--svg` returned it, drawn by the browser from its own
 * layers: the paper and the airplane are pictures, the sun and the flight
 * path are the SVG's circle and path, and the brand's wordmark stands in
 * for the type it set. An editor's selection frames each item. The scene
 * plays once it is on screen and its pictures have loaded.
 */
export function SvgPoster({ className }: { className?: string }) {
  const root = useRef<HTMLElement>(null);
  const mask = `svg-path-${useId().replace(/[^\w-]/g, "")}`;
  const { width, height, circle, path, logo } = POSTER;

  useGSAP(
    () => {
      const figure = root.current;
      if (!figure) return;
      playOnEnter(figure, sequence(figure), "top 70%", [
        POSTER.background.src,
        POSTER.airplane.src,
      ]);
    },
    { scope: root },
  );

  return (
    <figure
      ref={root}
      data-enter
      className={cn("@container relative aspect-[3/4]", className)}
    >
      <svg
        role="img"
        aria-label={POSTER.alt}
        viewBox={`0 0 ${width} ${height}`}
        className="absolute inset-0 size-full overflow-hidden rounded-[18px] sm:rounded-[26px]"
      >
        <defs>
          <mask id={mask} maskUnits="userSpaceOnUse">
            <path
              data-draw
              d={path.d}
              fill="none"
              stroke="white"
              strokeWidth={path.width + 6}
            />
          </mask>
        </defs>
        <image
          href={POSTER.background.src}
          width={width}
          height={height}
          preserveAspectRatio="xMidYMid slice"
        />
        <circle
          data-circle
          cx={circle.cx}
          cy={circle.cy}
          r={circle.r}
          fill={circle.fill}
        />
        <path
          d={path.d}
          fill="none"
          stroke={path.stroke}
          strokeWidth={path.width}
          strokeDasharray={path.dash}
          mask={`url(#${mask})`}
        />
        <image
          data-airplane
          href={POSTER.airplane.src}
          width={width}
          height={height}
          preserveAspectRatio="xMidYMid slice"
        />
      </svg>

      {SELECTIONS.map((selection) => (
        <SelectionBox
          key={selection.label}
          box={selection.box}
          width={width}
          height={height}
          label={selection.label}
        />
      ))}
      <SelectionBox
        box={{ x: logo.x, y: logo.y }}
        width={width}
        height={height}
        label="<g> logo"
      >
        <PosterLogo offset={logo.offset} />
      </SelectionBox>
    </figure>
  );
}

/**
 * The brand's wordmark as the poster sets it: the mark, the name and the
 * cli badge, in ink with a pink print offset. Sized from the poster's
 * width, so it scales with it.
 */
function PosterLogo({ offset }: { offset: string }) {
  return (
    <p
      data-logo
      aria-label="imagine cli"
      style={{ filter: `drop-shadow(0.035em 0.035em 0 ${offset})` }}
      className="flex items-center gap-[0.12em] pb-[0.2em] font-heading text-[11.5cqi] leading-[0.93] font-extrabold tracking-[-0.06em] text-ink"
    >
      <Mark large className="size-[0.8em]" />
      <span aria-hidden>imagine</span>
      <span
        aria-hidden
        className="flex h-[0.43em] items-center self-start rounded-full bg-ink px-[0.13em] tracking-[-0.02em] text-lime"
      >
        <span className="text-[0.27em] leading-none">cli</span>
      </span>
    </p>
  );
}
