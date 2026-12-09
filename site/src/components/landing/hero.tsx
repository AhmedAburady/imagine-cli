import { type ReactNode, useRef } from "react";

import { Mark } from "@/components/brand/mark";
import { gsap, ScrollTrigger, useGSAP } from "@/lib/gsap";
import { cn } from "@/lib/utils";

import { HERO, INSTALL } from "./content";
import { CopyCommand } from "./copy-command";
import { Nav } from "./nav";
import { Reveal } from "./reveal";
import { reducedMotion } from "./scene";
import {
  caret,
  follow,
  keystrokes,
  prepare,
  run,
  settle,
  type,
} from "./sequence";
import { Shader, type ShaderHandle } from "./shader";
import { DOT_FIELD } from "./shaders";
import { CommandLine, ProgressLine, RunResult, Window } from "./terminal";

const FIRST = HERO.first.command;
const MORE = FIRST + HERO.more.addition;
const FINAL_ONLY =
  "[data-final]{visibility:visible!important}[data-intro]{display:none!important}";

/**
 * The page opens on the mark. It spins up and opens into a terminal, where
 * someone types a prompt and runs it, and the image condenses out of dots
 * under the output; then they bring the command back, add -n 3 and get
 * three more. The terminal then gives way to the page itself: the headline,
 * the install command and the pictures.
 */
export function Hero() {
  const root = useRef<HTMLElement>(null);
  const first = useRef<ShaderHandle>(null);
  // One handle per picture of the second run, set by each one's ref.
  const more = useRef<(ShaderHandle | null)[]>([]);
  const intro = useRef<gsap.core.Timeline>(null);

  useGSAP(
    () => {
      const section = root.current;
      if (!section) return;
      const $ = (selector: string) => {
        const found = section.querySelector<HTMLElement>(selector);
        if (!found) throw new Error(`hero: no ${selector}`);
        return found;
      };
      const stage = $("[data-intro]");
      const emblem = $("[data-emblem]");
      const terminal = $("[data-terminal]");
      const viewport = $("[data-viewport]");
      const final = $("[data-final]");
      const moreLine = $("[data-line='more']");
      const firstShots = $("[data-shots='first']");
      const moreShots = $("[data-shots='more']");
      const rise = [...final.querySelectorAll("[data-rise]")];

      // Where the scene starts.
      gsap.set(terminal, { autoAlpha: 0, scale: 0.94 });
      gsap.set([moreLine, firstShots, moreShots], { display: "none" });
      gsap.set([...firstShots.children, ...moreShots.children], {
        autoAlpha: 0,
        y: 20,
      });
      prepare(section, "first");
      prepare(section, "more", FIRST);
      const idle = gsap.to(emblem, {
        rotation: 360,
        duration: 7,
        ease: "none",
        repeat: -1,
      });

      const tl = gsap.timeline({ paused: true });
      intro.current = tl;

      // The mark winds up and opens into the terminal.
      tl.add(() => idle.pause(), 0.25)
        .to(
          emblem,
          { rotation: "+=495", scale: 0.12, duration: 0.85, ease: "power3.in" },
          0.25,
        )
        .to(emblem, { autoAlpha: 0, duration: 0.15 }, ">-0.1")
        .to(
          terminal,
          { autoAlpha: 1, scale: 1, duration: 0.7, ease: "expo.out" },
          "<-0.05",
        );
      caret(tl, section, "first", true, "<");

      // The prompt, typed by hand, then run.
      type(
        tl,
        section,
        "first",
        keystrokes(FIRST, { seed: 7, speed: 2.6 }),
        ">0.3",
      );
      settle(tl, section, "first", ">");
      caret(tl, section, "first", false, ">0.15");
      run(tl, section, "first", HERO.first.run, 1.6, "<");
      tl.set(firstShots, { display: "flex" }, ">");
      follow(tl, viewport, "<");
      tl.to(
        firstShots.children,
        { autoAlpha: 1, y: 0, duration: 0.45, ease: "power3.out" },
        "<",
      );
      if (first.current) {
        tl.to(
          first.current.uniforms,
          { u_reveal: 1, duration: 1.3, ease: "power1.inOut" },
          "<0.1",
        ).set(firstShots.querySelectorAll("[data-developed]"), {
          autoAlpha: 1,
        });
      }

      // The same command back from history, with -n 3 on the end.
      tl.set(moreLine, { display: "block" }, ">0.6");
      follow(tl, viewport, "<");
      caret(tl, section, "more", true, "<");
      type(
        tl,
        section,
        "more",
        keystrokes(MORE, { from: FIRST, seed: 3, speed: 1.2, slips: 0 }),
        ">0.25",
      );
      settle(tl, section, "more", ">");
      caret(tl, section, "more", false, ">0.15");
      run(tl, section, "more", HERO.more.run, 1.8, "<");
      tl.set(moreShots, { display: "flex" }, ">");
      follow(tl, viewport, "<");
      tl.to(
        moreShots.children,
        {
          autoAlpha: 1,
          y: 0,
          duration: 0.45,
          ease: "power3.out",
          stagger: 0.12,
        },
        "<",
      );
      more.current.forEach((handle, index) => {
        if (handle) {
          tl.to(
            handle.uniforms,
            { u_reveal: 1, duration: 1.1, ease: "power1.inOut" },
            index === 0 ? "<0.1" : "<0.15",
          );
        }
      });
      tl.set(moreShots.querySelectorAll("[data-developed]"), { autoAlpha: 1 });

      // The page itself.
      tl.to(
        stage,
        { autoAlpha: 0, duration: 0.5, ease: "power2.inOut" },
        ">0.9",
      )
        // Gone from layout, so the intro's shaders stop drawing.
        .set(stage, { display: "none" })
        .set(final, { visibility: "visible" }, "<-0.25")
        .from(
          rise,
          {
            autoAlpha: 0,
            y: 36,
            duration: 0.8,
            ease: "power3.out",
            stagger: 0.07,
            // Hand the text back to normal layout once it has risen, so it
            // isn't left on its own GPU layers over the dot field.
            clearProps: "opacity,visibility,transform",
          },
          "<",
        );

      if (reducedMotion()) {
        tl.progress(1);
        return;
      }
      tl.play();
      // Scrolling on means they have seen enough.
      ScrollTrigger.create({
        trigger: section,
        start: "top+=60 top",
        once: true,
        onEnter: () => tl.progress(1),
      });
    },
    { scope: root },
  );

  const skip = () => intro.current?.progress(1);

  return (
    <section
      ref={root}
      className="relative isolate overflow-hidden bg-ink text-white"
    >
      <Shader
        fragment={DOT_FIELD}
        continuous
        className="absolute inset-0 -z-10"
      />
      <Nav />
      {/* No intro without JavaScript or with reduced motion: the page
          itself shows from the first paint. */}
      <noscript>
        <style>{FINAL_ONLY}</style>
      </noscript>
      <style>{`@media (prefers-reduced-motion: reduce){${FINAL_ONLY}}`}</style>

      <div
        data-final
        className="invisible mx-auto grid min-h-svh max-w-[1360px] content-center items-center gap-12 px-5 pt-28 pb-16 sm:px-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,0.92fr)] lg:gap-16 lg:px-10 lg:pt-24"
      >
        <div className="flex min-w-0 flex-col items-start gap-8">
          <h1 className="font-heading text-[clamp(3.4rem,8.4vw,8.5rem)] leading-[0.9] font-extrabold tracking-[-0.055em]">
            <span data-rise className="block">
              Prompt.
            </span>
            <span data-rise className="block">
              Iterate.
            </span>
            <span data-rise className="block text-lime">
              Automate.
            </span>
          </h1>
          <p
            data-rise
            className="max-w-[28rem] text-lg/relaxed font-medium sm:text-xl/relaxed"
          >
            Generate and edit images with Gemini, Vertex&nbsp;AI and OpenAI,
            right from your terminal.
          </p>
          <div data-rise className="w-full sm:w-auto">
            <CopyCommand command={INSTALL} />
          </div>
        </div>

        <div className="grid grid-cols-3 gap-3 lg:h-[min(74svh,720px)] lg:grid-cols-[1.3fr_1fr] lg:grid-rows-2 lg:gap-4">
          {HERO.showcase.map((image, index) => (
            <img
              key={image.src}
              data-rise
              src={image.src}
              alt={image.alt}
              className={cn(
                "aspect-[4/5] size-full rounded-2xl object-cover lg:aspect-auto",
                index === 0 && "lg:row-span-2",
              )}
            />
          ))}
        </div>
      </div>

      <div
        data-intro
        className="absolute inset-0 z-10 flex items-center justify-center px-3 pt-20 pb-12 sm:px-6"
      >
        <div
          data-emblem
          aria-hidden
          className="absolute top-1/2 left-1/2 -mt-16 -ml-16 size-32 text-lime"
        >
          <Mark large className="size-full" />
        </div>

        <div
          data-terminal
          data-enter
          aria-hidden
          className="h-full max-h-[880px] w-full max-w-[1320px]"
        >
          <Window
            title={HERO.first.run.folder}
            className="size-full ring-1 ring-white/15"
            bodyClassName="relative"
          >
            <div
              data-viewport
              className="@container absolute inset-0 overflow-hidden"
            >
              {/* Line after line, as a terminal prints them, sized so the
                  longer prompt (with -n 3) and its caret fit the width where
                  they can, between 16px and 26px. */}
              <div className="@container flex flex-col px-4 py-4 font-mono text-[clamp(16px,calc((100cqi-72px)/53),26px)] leading-[1.45] sm:px-7 sm:py-6 lg:px-9 lg:py-8">
                <CommandLine command={FIRST} name="first" />
                <ProgressLine run={HERO.first.run} name="first" />
                <RunResult run={HERO.first.run} name="first" />
                <Shots name="first">
                  <Shot
                    name={HERO.first.image.name}
                    className="w-[min(40%,300px)]"
                  >
                    <Reveal
                      src={HERO.first.image.src}
                      alt=""
                      ref={first}
                      className="aspect-[4/5]"
                    />
                  </Shot>
                </Shots>
                <CommandLine command={MORE} name="more" />
                <ProgressLine run={HERO.more.run} name="more" />
                <RunResult run={HERO.more.run} name="more" />
                <Shots name="more">
                  {HERO.more.images.map((image, index) => (
                    <Shot
                      key={image.src}
                      name={image.name}
                      className="w-[min(31%,260px)]"
                    >
                      <Reveal
                        src={image.src}
                        alt=""
                        ref={(handle) => {
                          more.current[index] = handle;
                        }}
                        className="aspect-[4/5]"
                      />
                    </Shot>
                  ))}
                </Shots>
              </div>
            </div>
          </Window>
        </div>

        <button
          type="button"
          onClick={skip}
          className="absolute right-5 bottom-3 rounded-lg px-3 py-2 font-heading text-sm font-bold text-white outline-none hover:text-lime focus-visible:ring-3 focus-visible:ring-ring/30 sm:right-8"
        >
          Skip intro
        </button>
      </div>
    </section>
  );
}

/** The images a run saved, shown under its output, flush with the prompt. */
function Shots({ name, children }: { name: string; children: ReactNode }) {
  return (
    <div data-shots={name} className="flex shrink-0 gap-[2%] py-[0.75em]">
      {children}
    </div>
  );
}

function Shot({
  name,
  className,
  children,
}: {
  name: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <figure className={className}>
      <div className="overflow-hidden rounded-xl ring-1 ring-white/20">
        {children}
      </div>
      <figcaption className="pt-2 font-mono text-[13px] font-medium text-white">
        {name}
      </figcaption>
    </figure>
  );
}
