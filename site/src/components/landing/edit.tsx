import { useRef } from "react";

import { BeforeAfterSlider } from "@/components/motion/before-after-slider";
import { gsap, useGSAP } from "@/lib/gsap";

import { EDIT } from "./content";
import { DocsLink, Heading, Lede, Pill, SectionHead, rise } from "./heading";
import { playOnEnter } from "./scene";

const label =
  "pointer-events-none absolute bottom-4 rounded-full px-4 py-1.5 font-heading text-lg font-extrabold tracking-[-0.02em] sm:bottom-6 sm:px-5 sm:py-2 sm:text-[28px] sm:leading-[34px]";

/**
 * Edit: the alley at noon and the same alley at night, one photo split
 * down the middle by beUI's before-after slider, which rests at half. On
 * arrival the noon photo lies over it whole, then night wipes in from the
 * right up to the divider and the slider is the visitor's to drag.
 */
export function Edit() {
  const root = useRef<HTMLElement>(null);

  useGSAP(
    () => {
      const section = root.current;
      const stage = section?.querySelector("[data-stage]");
      if (!section || !stage) return;
      rise(section);
      const tl = gsap.timeline({ paused: true });
      tl.fromTo(
        "[data-noon]",
        { clipPath: "inset(0% 0% 0% 0%)" },
        {
          clipPath: "inset(0% 50% 0% 0%)",
          duration: 1.6,
          ease: "power3.inOut",
        },
        0.2,
      ).set("[data-noon]", { display: "none" });
      playOnEnter(stage, tl, "top 75%");
    },
    { scope: root },
  );

  return (
    <section ref={root} className="bg-lime py-24 text-ink sm:py-32">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-12 px-5 sm:gap-14 sm:px-8 lg:px-10">
        <SectionHead
          link={<DocsLink page="guides/edit">Editing guide</DocsLink>}
        >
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
        </SectionHead>

        <div data-stage className="relative">
          <BeforeAfterSlider
            hint={false}
            showLabels={false}
            labels={{ label: "Noon and night: drag to compare" }}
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
          {/* Noon over the whole slider until night has wiped in; it is
              there only when the scene will play (see app.css). */}
          <img
            data-noon
            src={EDIT.before.src}
            alt=""
            aria-hidden
            draggable={false}
            loading="lazy"
            className="pointer-events-none absolute inset-0 hidden size-full rounded-[18px] object-cover sm:rounded-[26px] [.motion_&]:block"
          />
          <span className={`${label} left-4 bg-white sm:left-6`}>Noon</span>
          <span className={`${label} right-4 bg-lime sm:right-6`}>Night</span>
        </div>
      </div>
    </section>
  );
}
