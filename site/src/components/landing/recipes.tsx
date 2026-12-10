import { useId, useRef, useState } from "react";

import { gsap, useGSAP } from "@/lib/gsap";
import { cn } from "@/lib/utils";

import { RECIPES } from "./content";
import { DocsLink, Heading, Lede, Pill, SectionHead, rise } from "./heading";
import { LayerFan, assembleFan, openFan } from "./layer-fan";
import { RecipeTabs } from "./recipe-tabs";
import { playOnEnter, reducedMotion } from "./scene";
import { Highlighted } from "./terminal";

const VIEWS = ["photo", "layers", "depth", "normals"] as const;
type View = (typeof VIEWS)[number];

/** 99 → "1m39s", as imagine prints a run's time. */
function duration(seconds: number) {
  const minutes = Math.floor(seconds / 60);
  const rest = String(seconds % 60).padStart(2, "0");
  return minutes ? `${minutes}m${rest}s` : `${seconds}s`;
}

/** The run that made a view, and what it took. */
function run(view: View) {
  switch (view) {
    case "photo":
      return { command: "imagine -i kitchen.png", took: "" };
    case "layers":
      return {
        command: "imagine -i kitchen.png --recipe layers",
        took: `${RECIPES.layers.pictures.length} layers · ${duration(RECIPES.layers.seconds)}`,
      };
    default:
      return {
        command: `imagine -i kitchen.png --recipe ${view}`,
        took: duration(RECIPES[view].seconds),
      };
  }
}

/**
 * Recipes: a cook in his kitchen, and what the three official recipes made
 * of the photo, one tab each. A tab shows its picture in place of the
 * photo, and the run that made it; layers lifts the photo apart into its
 * layers.
 */
export function Recipes() {
  const root = useRef<HTMLElement>(null);
  const [view, setView] = useState<View>("photo");
  const id = useId();
  const panelId = `${id}-panel`;
  const tabId = (name: View) => `${id}-tab-${name}`;

  useGSAP(
    () => {
      const section = root.current;
      if (!section || reducedMotion()) return;
      rise(section);
      const tl = gsap.timeline({ paused: true });
      tl.set("[data-stage]", { autoAlpha: 1 }, 0)
        .from(
          "[data-stage]",
          {
            clipPath: "inset(0% 0% 100% 0% round 26px)",
            duration: 1.1,
            ease: "power4.inOut",
          },
          0,
        )
        .from(
          "[data-control]",
          {
            autoAlpha: 0,
            y: 16,
            duration: 0.5,
            ease: "power3.out",
            stagger: 0.08,
          },
          0.7,
        );
      playOnEnter(section, tl, "top 70%");
    },
    { scope: root },
  );

  return (
    <section ref={root} className="bg-white py-24 text-ink sm:py-32">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-12 px-5 sm:gap-14 sm:px-8 lg:px-10">
        <SectionHead
          link={<DocsLink page="guides/recipes">Recipes guide</DocsLink>}
        >
          <Heading text="Cook from a recipe" />
          <Lede>
            Save your flags and prompt once, then run
            <Pill>
              <Highlighted text="imagine -i photo.png --recipe depth" />
            </Pill>
          </Lede>
        </SectionHead>

        {/* The controls come first, so Tab goes from the tabs into the
            panel, as the tabs pattern asks; flex-col-reverse puts them
            back under the stage, and from lg up they sit over its foot,
            once the tabs and the command fit side by side there. */}
        <div className="relative flex flex-col-reverse gap-3">
          <div className="flex flex-col gap-3 lg:pointer-events-none lg:absolute lg:inset-x-7 lg:bottom-7 lg:z-10 lg:flex-row lg:items-end lg:justify-between">
            <div data-control data-enter className="lg:pointer-events-auto">
              <RecipeTabs
                names={VIEWS}
                value={view}
                onChange={setView}
                label="The photo and what each recipe made of it"
                tabId={tabId}
                panelId={panelId}
              />
            </div>
            <div data-control data-enter className="lg:pointer-events-auto">
              <RunLine {...run(view)} />
            </div>
          </div>

          <Stage view={view} id={panelId} labelledBy={tabId(view)} />
        </div>
      </div>
    </section>
  );
}

const pane = (view: View) => `[data-pane="${view}"]`;

/**
 * The photo and every recipe's result, stacked, one shown. A new tab's
 * picture fades in over the last one; leaving layers first puts the
 * layers back together into the photo, and opening layers fades the
 * stacked layers in, then lifts them apart. A tab picked mid-change
 * finishes the change at once and starts its own. Everything loads up
 * front, so a pick shows at once.
 */
function Stage({
  view,
  id,
  labelledBy,
}: {
  view: View;
  id: string;
  labelledBy: string;
}) {
  const root = useRef<HTMLDivElement>(null);
  const shown = useRef<View>(view);
  const change = useRef<gsap.core.Timeline>(null);

  useGSAP(
    () => {
      const from = shown.current;
      const fan = root.current?.querySelector("[data-fan]");
      if (from === view || !fan) return;
      change.current?.progress(1).kill();
      shown.current = view;

      const fade = reducedMotion() ? 0 : 0.45;
      const tl = gsap.timeline();
      if (from === "layers") tl.add(assembleFan(fan));
      tl.set(pane(from), { zIndex: 1 })
        .set(pane(view), { zIndex: 2 })
        .fromTo(
          pane(view),
          { autoAlpha: 0 },
          { autoAlpha: 1, duration: fade, ease: "power2.out" },
        )
        .set(pane(from), { autoAlpha: 0, zIndex: 0 });
      if (view === "layers") tl.add(openFan(fan));
      change.current = tl;
    },
    { scope: root, dependencies: [view] },
  );

  return (
    <div
      ref={root}
      id={id}
      role="tabpanel"
      aria-labelledby={labelledBy}
      // The panel holds nothing focusable, so it takes focus itself, as
      // the WAI-ARIA tabs pattern asks.
      tabIndex={0}
      data-stage
      data-enter
      className="relative isolate aspect-[3/2] overflow-hidden rounded-[18px] bg-[#111111] outline-none focus-visible:ring-4 focus-visible:ring-violet sm:rounded-[26px]"
    >
      {/* The photo shows first; the rest wait, hidden, for their tab. */}
      <Shot {...RECIPES.photo} name="photo" shown={view === "photo"} />
      <Shot {...RECIPES.depth} name="depth" shown={view === "depth"} />
      <Shot {...RECIPES.normals} name="normals" shown={view === "normals"} />
      <div
        data-pane="layers"
        aria-hidden={view !== "layers" || undefined}
        className="invisible absolute inset-0"
      >
        <LayerFan layers={RECIPES.layers.pictures} />
      </div>
    </div>
  );
}

function Shot({
  src,
  alt,
  name,
  shown,
}: {
  src: string;
  alt: string;
  name: View;
  shown: boolean;
}) {
  return (
    <img
      data-pane={name}
      src={src}
      alt={shown ? alt : ""}
      aria-hidden={!shown || undefined}
      draggable={false}
      loading="lazy"
      className={cn(
        "absolute inset-0 size-full object-cover",
        name !== "photo" && "invisible",
      )}
    />
  );
}

/** A run as the terminal shows it: the command, then what it took. */
function RunLine({ command, took }: { command: string; took: string }) {
  return (
    <p
      aria-live="polite"
      className="flex w-fit max-w-full flex-wrap items-center gap-x-3.5 rounded-[18px] bg-ink px-4 py-2.5 font-mono text-[13px] leading-6 font-semibold sm:px-5 sm:py-3 sm:text-[17px] lg:rounded-full"
    >
      <span className="whitespace-pre-wrap">
        <Highlighted text={command} />
      </span>
      {took && <span className="font-medium text-white/60">{took}</span>}
    </p>
  );
}
