import { useRef } from "react";

import { gsap, ScrollTrigger, useGSAP } from "@/lib/gsap";
import { cn } from "@/lib/utils";

import { BATCH } from "./content";
import { Heading, Lede, Pill, rise } from "./heading";
import { playOnEnter, reducedMotion } from "./scene";
import { Highlighted } from "./terminal";

const ENTRIES = BATCH.entries;
const LAST = Math.max(...ENTRIES.map((entry) => entry.seconds));
// How long the run takes between one picture landing and the next.
const STEP = 0.9;
// How long each picture stays up once the run is over.
const DWELL = 2.6;
// The picture shown before anything plays.
const FIRST = 2;

/**
 * Batch: an editor with the batch file on the left and the pictures on the
 * right. Arriving at it, the file's lines come in, the command is run in
 * the status bar, and each picture slides in over the last as its entry
 * comes back, fastest first, with the clock and the count ticking. Then
 * the pictures take turns, in the file's order; picking an entry, or one
 * of the marks under the picture, shows its picture.
 */
export function Batch() {
  const root = useRef<HTMLElement>(null);

  // Puts entry `index` up: its picture slides in over the one showing, and
  // its lines, its name and its mark light up.
  const show = useRef<(index: number, instant?: boolean) => void>(null);
  const cycle = useRef<gsap.core.Tween>(null);

  const { contextSafe } = useGSAP(
    () => {
      const section = root.current;
      if (!section) return;
      const pictures = [
        ...section.querySelectorAll<HTMLElement>("[data-picture]"),
      ];
      const entries = [...section.querySelectorAll("[data-entry]")];
      const marks = [...section.querySelectorAll("[data-mark]")];
      const names = section.querySelectorAll("[data-name]");
      const count = section.querySelector("[data-count]");
      const clock = section.querySelector("[data-clock]");
      if (!count || !clock) return;

      let showing = FIRST;
      let layer = 1;
      show.current = (index, instant = false) => {
        if (index === showing && !instant) return;
        const previous = pictures[showing];
        showing = index;
        layer += 1;
        const picture = pictures[index];
        gsap.set(picture, { zIndex: layer, autoAlpha: 1, scale: 1 });
        if (instant) {
          gsap.set(picture, { xPercent: 0 });
        } else {
          gsap.fromTo(
            picture,
            { xPercent: 100 },
            { xPercent: 0, duration: 0.8, ease: "power3.inOut" },
          );
          // The one underneath sinks back, like a card under a new one.
          if (previous && previous !== picture)
            gsap.fromTo(
              previous,
              { scale: 1 },
              { scale: 0.92, duration: 0.8, ease: "power3.inOut" },
            );
        }
        entries.forEach((entry, at) =>
          entry.toggleAttribute("data-active", at === index),
        );
        marks.forEach((mark, at) =>
          mark.toggleAttribute("data-active", at === index),
        );
        for (const name of names)
          name.textContent = `${ENTRIES[index].name}.png`;
      };

      // Takes turns through the pictures, in the file's order, while the
      // editor is on screen.
      const turn = () => {
        cycle.current = gsap.delayedCall(DWELL, () => {
          show.current?.((showing + 1) % ENTRIES.length);
          turn();
        });
      };

      // The turns run once the run is over, and only while the editor is
      // on screen.
      let over = false;
      ScrollTrigger.create({
        trigger: section,
        start: "top bottom",
        end: "bottom top",
        onToggle: ({ isActive }) => {
          if (!over) return;
          cycle.current?.kill();
          if (isActive) turn();
        },
      });

      if (reducedMotion()) return () => cycle.current?.kill();

      // Nothing has run yet: no pictures, an empty count, a blank clock.
      gsap.set(pictures, { autoAlpha: 0 });
      gsap.set("[data-preview]", { autoAlpha: 0 });
      entries.forEach((entry) => entry.removeAttribute("data-active"));
      marks.forEach((mark) => mark.removeAttribute("data-active"));
      count.textContent = "";
      clock.textContent = "";

      const tl = gsap.timeline({ paused: true });
      rise(tl, section);
      tl.from(
        "[data-line]",
        {
          autoAlpha: 0,
          x: -12,
          duration: 0.4,
          ease: "power2.out",
          stagger: 0.04,
        },
        0.4,
      ).from("[data-run]", { autoAlpha: 0, duration: 0.3 }, ">");

      // The run: the pictures land one after another, fastest first, and
      // between landings the clock runs on to the second the next entry
      // really came back.
      const start = tl.duration() + 0.2;
      const timer = { seconds: 0 };
      const tick = () => {
        clock.textContent = `${timer.seconds.toFixed(1)}s`;
      };
      tl.call(
        () => {
          count.textContent = `0/${ENTRIES.length}`;
        },
        [],
        start,
      );
      ENTRIES.map((entry, index) => ({ index, seconds: entry.seconds }))
        .sort((a, b) => a.seconds - b.seconds)
        .forEach(({ index, seconds }, done) => {
          tl.to(timer, {
            seconds,
            duration: STEP,
            ease: "none",
            onUpdate: tick,
          }).call(() => {
            gsap.set("[data-preview]", { autoAlpha: 1 });
            show.current?.(index);
            count.textContent = `${done + 1}/${ENTRIES.length}`;
          });
        });
      tl.call(
        () => {
          count.textContent = `${ENTRIES.length}/${ENTRIES.length} done`;
          over = true;
          turn();
        },
        [],
        "+=0.8",
      );
      playOnEnter(
        section.querySelector("[data-editor]") ?? section,
        tl,
        "top 75%",
      );
      return () => cycle.current?.kill();
    },
    { scope: root },
  );

  // The visitor picks: that picture comes up, and the turns wait a full
  // dwell before going on from it.
  const pick = (index: number) => {
    contextSafe(() => {
      show.current?.(index);
      cycle.current?.restart(true);
    })();
  };

  return (
    <section ref={root} className="bg-pink py-24 text-ink sm:py-32">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-12 px-5 sm:gap-16 sm:px-8 lg:px-10">
        <div className="flex flex-col gap-7">
          <Heading text="Run a batch" />
          <Lede>
            Write every picture into one file and run
            <Pill>
              <Highlighted text={`imagine -p ${BATCH.file}`} />
            </Pill>
          </Lede>
        </div>

        <div
          data-editor
          className="flex flex-col overflow-hidden rounded-[18px] bg-ink text-white sm:rounded-[26px] lg:h-[680px]"
        >
          <Tabs />

          <div className="flex min-h-0 flex-1 flex-col-reverse lg:flex-row">
            <div className="flex min-w-0 flex-col justify-center py-4 lg:flex-1 lg:border-r lg:border-white/10 lg:py-0">
              {ENTRIES.map((entry, index) => (
                <button
                  key={entry.name}
                  type="button"
                  data-entry
                  data-active={index === FIRST || undefined}
                  onClick={() => pick(index)}
                  aria-label={`Show ${entry.name}.png`}
                  className="group block w-full cursor-pointer text-left font-mono text-[13px] leading-[30px] outline-none focus-visible:bg-white/10 sm:text-[17px] sm:leading-[36px] xl:text-[20px] xl:leading-[42px] data-active:bg-[#232323]"
                >
                  <Line number={index * 2 + 1}>
                    <span className="font-bold text-lime">{entry.name}:</span>
                  </Line>
                  <Line number={index * 2 + 2}>
                    {"  "}
                    <span className="text-lime">prompt:</span>{" "}
                    <span className="text-green">"{entry.example}"</span>
                  </Line>
                </button>
              ))}
            </div>

            {/* The pictures are 3:4, and the pane is too, so each shows whole. */}
            <div className="relative aspect-[3/4] w-full shrink-0 overflow-hidden bg-ink max-lg:mx-auto max-lg:max-w-md lg:h-[568px] lg:w-[426px]">
              {/* The pictures stack in their own layer, under the marks. */}
              <div className="absolute inset-0 isolate">
                {ENTRIES.map((entry, index) => (
                  <img
                    key={entry.name}
                    data-picture
                    src={entry.src}
                    alt={entry.alt}
                    loading="lazy"
                    draggable={false}
                    className={cn(
                      "absolute inset-0 size-full object-cover",
                      index === FIRST ? "z-1" : "invisible",
                    )}
                  />
                ))}
              </div>
              <div
                data-preview
                className="absolute inset-x-4 bottom-4 flex items-center gap-4 sm:inset-x-6 sm:bottom-[22px]"
              >
                <span
                  data-name
                  className="shrink-0 rounded-full bg-lime px-3 py-1.5 font-mono text-[12px] leading-[18px] font-bold text-ink sm:text-[14px]"
                >
                  {ENTRIES[FIRST].name}.png
                </span>
                <span className="flex flex-1 gap-1.5">
                  {ENTRIES.map((entry, index) => (
                    <button
                      key={entry.name}
                      type="button"
                      data-mark
                      data-active={index === FIRST || undefined}
                      onClick={() => pick(index)}
                      aria-label={`Show ${entry.name}.png`}
                      className="h-5 flex-1 cursor-pointer outline-none after:block after:h-1 after:rounded-full after:bg-white/45 after:transition-colors focus-visible:after:bg-white data-active:after:bg-lime"
                    />
                  ))}
                </span>
              </div>
            </div>
          </div>

          <div className="flex h-[52px] shrink-0 items-center justify-between gap-4 border-t border-white/10 px-5 font-mono text-[12px] leading-[18px] font-semibold sm:px-7 sm:text-[15px]">
            <span className="overflow-hidden text-ellipsis whitespace-pre">
              <span className="text-violet">$ </span>
              <Highlighted text={BATCH.command} />
            </span>
            <span data-run className="shrink-0 whitespace-pre">
              <span data-count className="text-green">
                {ENTRIES.length}/{ENTRIES.length} done
              </span>
              {"   "}
              <span data-clock>{LAST.toFixed(1)}s</span>
            </span>
          </div>
        </div>
      </div>
    </section>
  );
}

/** One line of the file: its number, then its text. */
function Line({
  number,
  children,
}: {
  number: number;
  children: React.ReactNode;
}) {
  return (
    <span data-line className="flex px-5 whitespace-pre sm:px-7">
      <span className="w-8 shrink-0 text-violet group-data-active:text-lime sm:w-11">
        {number}
      </span>
      <span className="min-w-0 overflow-hidden text-ellipsis">{children}</span>
    </span>
  );
}

/**
 * The editor's tabs: the file, raised into the editor with curved feet,
 * and the picture showing beside it.
 */
function Tabs() {
  return (
    <div className="flex h-[52px] shrink-0 items-end bg-[#232323] px-4 font-mono text-[13px] leading-[18px] sm:h-[60px] sm:px-5 sm:text-[15px]">
      <span className="relative flex h-[40px] items-center gap-8 rounded-t-2xl bg-ink px-5 font-semibold sm:h-[46px] sm:gap-12 sm:px-[22px]">
        {BATCH.file}
        <span aria-hidden className="font-sans text-[16px]">
          ×
        </span>
        <Foot className="-left-4" d="M16 0 L16 16 L0 16 A16 16 0 0 0 16 0 Z" />
        <Foot className="-right-4" d="M0 0 L0 16 L16 16 A16 16 0 0 1 0 0 Z" />
      </span>
      <span className="flex h-[40px] items-center gap-8 pr-[22px] pl-[38px] font-medium sm:h-[46px] sm:gap-12">
        <span data-name>{ENTRIES[FIRST].name}.png</span>
        <span aria-hidden className="font-sans text-[16px]">
          ×
        </span>
      </span>
    </div>
  );
}

function Foot({ className, d }: { className: string; d: string }) {
  return (
    <svg
      aria-hidden
      viewBox="0 0 16 16"
      className={cn("absolute bottom-0 size-4", className)}
    >
      <path d={d} className="fill-ink" />
    </svg>
  );
}
