import { type ReactNode, useRef } from "react";

import { gsap, ScrollTrigger, useGSAP } from "@/lib/gsap";
import { cn } from "@/lib/utils";

import { BATCH } from "./content";
import { DocsLink, Heading, Lede, Pill, SectionHead, rise } from "./heading";
import { playOnEnter, reducedMotion } from "./scene";
import { Shader, type ShaderHandle } from "./shader";
import { FIRE_DITHER } from "./shaders";
import { Highlighted } from "./terminal";

const ENTRIES = BATCH.entries;
const SOURCES = ENTRIES.map((entry) => entry.src);
const LAST = Math.max(...ENTRIES.map((entry) => entry.seconds));
// The picture showing before anything plays, and without JavaScript.
const FIRST = 2;
// How long the run takes between one picture landing and the next.
const STEP = 1.4;
// How long one picture takes to burn into the next.
const BURN = 1.3;
// How long each picture stays up once the run is over.
const DWELL = 3.4;

/**
 * Batch: an editor with the batch file on the left and the pictures on the
 * right. Arriving at it, the file's lines come in, the command runs in the
 * status bar, and each picture burns in over the last as its entry comes
 * back, fastest first, the clock and the count ticking. Then the pictures
 * take turns, in the file's order; picking an entry, or one of the marks
 * under the picture, shows its picture.
 */
export function Batch() {
  const root = useRef<HTMLElement>(null);
  const fire = useRef<ShaderHandle>(null);
  // Puts entry `index` up; set up by the scene.
  const show = useRef<(index: number) => void>(null);
  const run = useRef<gsap.core.Timeline>(null);
  const cycle = useRef<gsap.core.Tween>(null);

  useGSAP(
    (_context, contextSafe) => {
      const section = root.current;
      const count = section?.querySelector("[data-count]");
      const clock = section?.querySelector("[data-clock]");
      const name = section?.querySelector("[data-name]");
      if (!section || !count || !clock || !name || !contextSafe) return;
      const pictures = [
        ...section.querySelectorAll<HTMLElement>("[data-picture]"),
      ];
      const entries = [...section.querySelectorAll("[data-entry]")];
      const marks = [...section.querySelectorAll("[data-mark]")];
      const motion = !reducedMotion();

      let showing = -1;
      let burning: gsap.core.Tween | null = null;
      show.current = contextSafe((index: number) => {
        if (index === showing) return;
        // The picture itself, under the fire: what shows without WebGL.
        pictures.forEach((picture, at) =>
          gsap.set(picture, { autoAlpha: at === index ? 1 : 0 }),
        );
        for (const [at, entry] of entries.entries())
          entry.toggleAttribute("data-active", at === index);
        for (const [at, mark] of marks.entries())
          mark.toggleAttribute("data-active", at === index);
        name.textContent = `${ENTRIES[index].name}.png`;

        const uniforms = fire.current?.uniforms;
        if (uniforms) {
          burning?.kill();
          uniforms.u_blank = showing < 0 ? 1 : 0;
          uniforms.u_from = Math.max(showing, 0);
          uniforms.u_to = index;
          if (motion)
            burning = gsap.fromTo(
              uniforms,
              { u_progress: 0 },
              { u_progress: 1, duration: BURN, ease: "power1.out" },
            );
          else uniforms.u_progress = 1;
        }
        showing = index;
      });

      // The pictures take turns once the run is over, while the editor is
      // on screen.
      let over = !motion;
      let onScreen = false;
      const turn = contextSafe(() => {
        cycle.current = gsap.delayedCall(DWELL, () => {
          show.current?.((showing + 1) % ENTRIES.length);
          turn();
        });
      });
      if (motion)
        ScrollTrigger.create({
          trigger: section,
          start: "top bottom",
          end: "bottom top",
          onToggle: ({ isActive }) => {
            onScreen = isActive;
            cycle.current?.kill();
            if (over && isActive) turn();
          },
        });

      if (!motion) {
        show.current(FIRST);
        return;
      }

      // Nothing has run yet: the lines, the pictures, the count and the
      // clock are hidden until the scene brings them in (data-enter).
      count.textContent = "";
      clock.textContent = "";
      if (fire.current)
        Object.assign(fire.current.uniforms, { u_blank: 1, u_progress: 0 });

      rise(section);
      const tl = gsap.timeline({ paused: true });
      run.current = tl;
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
      const timer = { seconds: 0 };
      tl.call(() => {
        count.textContent = `0/${ENTRIES.length}`;
      }, []);
      ENTRIES.map((entry, index) => ({ index, seconds: entry.seconds }))
        .sort((a, b) => a.seconds - b.seconds)
        .forEach(({ index, seconds }, done) => {
          tl.to(timer, {
            seconds,
            duration: STEP,
            ease: "none",
            onUpdate: () => {
              clock.textContent = `${timer.seconds.toFixed(1)}s`;
            },
          }).call(() => {
            if (done === 0)
              gsap.set(section.querySelectorAll("[data-overlay]"), {
                autoAlpha: 1,
              });
            show.current?.(index);
            count.textContent = `${done + 1}/${ENTRIES.length}`;
          });
        });
      tl.call(
        () => {
          count.textContent = `${ENTRIES.length}/${ENTRIES.length} done`;
          over = true;
          // Scrolled away before the run ended: the turns start when the
          // editor is back on screen.
          if (onScreen) turn();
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

  // The visitor picks: a run still playing finishes at once, that picture
  // comes up, and the turns wait a full dwell before going on from it.
  const pick = (index: number) => {
    const tl = run.current;
    if (tl && tl.progress() < 1) tl.progress(1, false);
    show.current?.(index);
    cycle.current?.restart(true);
  };

  return (
    <section ref={root} className="bg-pink py-24 text-ink sm:py-32">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-12 px-5 sm:gap-16 sm:px-8 lg:px-10">
        <SectionHead
          link={
            <DocsLink page="guides/batch-files">Batch files guide</DocsLink>
          }
        >
          <Heading text="Fire a batch" />
          <Lede>
            Write every picture into one file and run
            <Pill>
              <Highlighted text={`imagine -p ${BATCH.file}`} />
            </Pill>
          </Lede>
        </SectionHead>

        <div
          data-editor
          className="flex flex-col overflow-hidden rounded-[18px] bg-ink text-white sm:rounded-[26px] lg:h-[760px]"
        >
          <Tab />

          <div className="flex min-h-0 flex-1 flex-col-reverse lg:flex-row">
            <div className="flex flex-col justify-center py-4 lg:shrink-0 lg:border-r lg:border-white/10 lg:py-0 lg:pr-8">
              {ENTRIES.map((entry, index) => (
                <button
                  key={entry.name}
                  type="button"
                  data-entry
                  onClick={() => pick(index)}
                  aria-label={`Show ${entry.name}.png`}
                  className="group block w-full cursor-pointer text-left font-mono text-[13px] leading-[30px] outline-none focus-visible:bg-white/10 sm:text-[16px] sm:leading-[36px] xl:text-[18px] xl:leading-[40px] data-active:bg-[#232323]"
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

            <div className="relative aspect-[3/4] w-full overflow-hidden bg-ink max-lg:mx-auto max-lg:max-w-md lg:aspect-auto lg:min-w-0 lg:flex-1">
              {ENTRIES.map((entry, index) => (
                <img
                  key={entry.name}
                  data-picture
                  data-enter
                  src={entry.src}
                  alt={entry.alt}
                  draggable={false}
                  loading="lazy"
                  className={cn(
                    "absolute inset-0 size-full object-cover",
                    index !== FIRST && "invisible",
                  )}
                />
              ))}
              <Shader
                ref={fire}
                fragment={FIRE_DITHER}
                images={SOURCES}
                initial={{ u_from: FIRST, u_to: FIRST, u_progress: 1 }}
                className="absolute inset-0"
              />
              <span
                data-name
                data-overlay
                data-enter
                className="absolute top-4 right-4 rounded-full bg-lime px-3 py-1.5 font-mono text-[12px] leading-[18px] font-bold text-ink sm:top-5 sm:right-6 sm:text-[14px]"
              >
                {ENTRIES[FIRST].name}.png
              </span>
              <span
                data-overlay
                data-enter
                className="absolute inset-x-3 bottom-1 flex sm:inset-x-5 sm:bottom-2"
              >
                {ENTRIES.map((entry, index) => (
                  <button
                    key={entry.name}
                    type="button"
                    data-mark
                    data-active={index === FIRST || undefined}
                    onClick={() => pick(index)}
                    aria-label={`Show ${entry.name}.png`}
                    className="flex h-11 flex-1 cursor-pointer items-center px-[3px] outline-none after:h-1 after:flex-1 after:rounded-full after:bg-white/45 focus-visible:after:bg-white data-active:after:bg-lime"
                  />
                ))}
              </span>
            </div>
          </div>

          <div className="flex h-[52px] shrink-0 items-center justify-between gap-4 border-t border-white/10 px-5 font-mono text-[12px] leading-[18px] font-semibold sm:px-7 sm:text-[15px]">
            <span className="overflow-hidden text-ellipsis whitespace-pre">
              <span className="text-[#a35cff]">$ </span>
              <Highlighted text={BATCH.command} />
            </span>
            <span data-run data-enter className="shrink-0 whitespace-pre">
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
function Line({ number, children }: { number: number; children: ReactNode }) {
  return (
    <span data-line data-enter className="flex px-5 whitespace-pre sm:px-7">
      <span className="w-8 shrink-0 text-[#a35cff] group-data-active:text-lime sm:w-11">
        {number}
      </span>
      <span className="min-w-0 overflow-hidden text-ellipsis">{children}</span>
    </span>
  );
}

/** The editor's one tab, the file, raised into the editor on curved feet. */
function Tab() {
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
