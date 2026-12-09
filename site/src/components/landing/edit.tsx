import { useRef, useState } from "react";

import { BeforeAfterSlider } from "@/components/motion/before-after-slider";
import { gsap, useGSAP } from "@/lib/gsap";

import { EDIT } from "./content";
import { Heading, Lede, Pill, rise } from "./heading";
import { playOnEnter, reducedMotion } from "./scene";

/**
 * Edit: the alley at noon and the same alley at night, one photo split
 * down the middle by beUI's before-after slider. Arriving at it, the
 * heading rises, then night wipes in from the right and stops halfway;
 * the divider is then the visitor's to drag, or to move with the keys.
 */
export function Edit() {
  const root = useRef<HTMLElement>(null);
  const stage = useRef<HTMLDivElement>(null);
  // Where the divider stands, in percent from the left: noon is left of it.
  const [split, setSplit] = useState(50);
  const wipe = useRef({ at: 50 });

  useGSAP(
    () => {
      const section = root.current;
      if (!section || !stage.current) return;
      // All noon until the scene plays (it shows its end at once when the
      // visitor asks for less motion).
      if (!reducedMotion()) setSplit(100);
      const tl = gsap.timeline({ paused: true });
      rise(tl, section);
      tl.fromTo(
        wipe.current,
        { at: 100 },
        {
          at: 50,
          duration: 1.6,
          ease: "power3.inOut",
          onUpdate: () => setSplit(wipe.current.at),
        },
        0.5,
      );
      playOnEnter(stage.current, tl, "top 75%");
    },
    { scope: root },
  );

  return (
    <section ref={root} className="bg-lime py-24 text-ink sm:py-32">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-12 px-5 sm:gap-14 sm:px-8 lg:px-10">
        <div className="flex flex-col gap-7">
          <Heading
            text="Editing is one command away"
            className="max-w-[9.2em]"
          />
          <Lede>
            Pass a photo with
            <Pill>
              <span className="text-pink">-i</span>
            </Pill>
            and say what should change.
          </Lede>
        </div>

        <div ref={stage} className="relative">
          <BeforeAfterSlider
            value={split}
            onValueChange={(value) => {
              // The visitor takes over: a wipe still running stops here.
              gsap.killTweensOf(wipe.current);
              setSplit(value);
            }}
            hint={false}
            labels={{ before: "Noon", after: "Night" }}
            className="aspect-[3/2] rounded-[18px] bg-ink sm:aspect-[1360/760] sm:rounded-[26px]"
            before={
              <img
                src={EDIT.before.src}
                alt={EDIT.before.alt}
                draggable={false}
                loading="lazy"
                className="size-full object-cover"
              />
            }
            after={
              <img
                src={EDIT.after.src}
                alt={EDIT.after.alt}
                draggable={false}
                loading="lazy"
                className="size-full object-cover"
              />
            }
          />
          <span className="pointer-events-none absolute bottom-4 left-4 rounded-full bg-white px-4 py-1.5 font-heading text-lg font-extrabold tracking-[-0.02em] sm:bottom-6 sm:left-6 sm:px-5 sm:py-2 sm:text-[28px] sm:leading-[34px]">
            Noon
          </span>
          <span className="pointer-events-none absolute right-4 bottom-4 rounded-full bg-lime px-4 py-1.5 font-heading text-lg font-extrabold tracking-[-0.02em] sm:right-6 sm:bottom-6 sm:px-5 sm:py-2 sm:text-[28px] sm:leading-[34px]">
            Night
          </span>
        </div>
      </div>
    </section>
  );
}
