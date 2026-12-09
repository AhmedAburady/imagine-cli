import { Link } from "@tanstack/react-router";
import { Book, Star } from "lucide-react";
import { useRef } from "react";

import { Mark } from "@/components/brand/mark";
import { buttonVariants } from "@/components/ui/button";
import { gsap, useGSAP } from "@/lib/gsap";
import { githubUrl } from "@/lib/shared";
import { cn } from "@/lib/utils";

import { INSTALL, KOI } from "./content";
import { CopyCommand } from "./copy-command";
import { Reveal } from "./reveal";
import { playOnEnter, reducedMotion } from "./scene";
import type { ShaderHandle } from "./shader";

const button = cn(
  buttonVariants({ size: "lg" }),
  "h-12 w-full gap-2.5 rounded-[14px] bg-ink font-heading text-[17px] font-bold text-white hover:bg-ink/85 focus-visible:ring-ink/30 sm:w-60",
);

/**
 * The close: a picture on the left, and on the right the wordmark set
 * large, the installer and where to go next. Arriving at it, the picture
 * develops out of dots while the wordmark rises; the mark keeps turning.
 */
export function Finale() {
  const root = useRef<HTMLElement>(null);
  const picture = useRef<ShaderHandle>(null);

  useGSAP(
    () => {
      const section = root.current;
      if (!section) return;
      if (!reducedMotion())
        gsap.to("[data-spin]", {
          rotation: 360,
          duration: 40,
          ease: "none",
          repeat: -1,
        });

      const tl = gsap.timeline({ paused: true });
      if (picture.current)
        tl.fromTo(
          picture.current.uniforms,
          { u_reveal: 0 },
          { u_reveal: 1, duration: 1.8, ease: "power1.inOut" },
          0,
        ).set("[data-developed]", { autoAlpha: 1 });
      tl.from(
        "[data-word]",
        {
          yPercent: 110,
          autoAlpha: 0,
          duration: 0.9,
          ease: "power4.out",
          stagger: 0.08,
        },
        0.2,
      ).from(
        "[data-after]",
        {
          autoAlpha: 0,
          y: 16,
          duration: 0.6,
          ease: "power3.out",
          stagger: 0.1,
        },
        0.7,
      );
      playOnEnter(section, tl, "top 65%");
    },
    { scope: root },
  );

  return (
    <section
      ref={root}
      id="install"
      className="bg-lime py-24 text-ink sm:py-32"
    >
      <div className="mx-auto flex max-w-[1360px] flex-col gap-12 px-5 sm:px-8 lg:px-10 xl:flex-row xl:items-center xl:gap-20">
        <Reveal
          src={KOI.src}
          alt={KOI.alt}
          ref={picture}
          className="aspect-[3/4] w-full shrink-0 rounded-[18px] sm:max-w-[560px] sm:rounded-[26px] xl:w-[41%]"
        />

        <div className="flex min-w-0 flex-col items-start">
          {/* The wordmark, as the brand sets it: the mark, the name, and
              the cli badge sitting low. Every size is a share of the
              name's. */}
          <h2
            aria-label="imagine cli"
            className="flex items-center gap-[0.12em] pb-[0.26em] font-heading text-[clamp(3.5rem,9.6vw,8.625rem)] leading-[0.93] font-extrabold tracking-[-0.06em]"
          >
            <span className="overflow-hidden">
              <span data-word data-enter className="block">
                <span data-spin className="block size-[0.8em]">
                  <Mark large className="size-full" />
                </span>
              </span>
            </span>
            <span className="-mb-[0.2em] overflow-hidden pb-[0.2em]">
              <span data-word data-enter className="block">
                imagine
              </span>
            </span>
            <span className="self-start overflow-hidden pt-[0.31em]">
              <span
                data-word
                data-enter
                className="flex h-[0.43em] items-center rounded-full bg-ink px-[0.13em] tracking-[-0.02em] text-lime"
              >
                <span className="text-[0.27em] leading-none">cli</span>
              </span>
            </span>
          </h2>

          <div data-after data-enter className="w-full sm:w-auto">
            <CopyCommand command={INSTALL} />
          </div>
          <div
            data-after
            data-enter
            className="mt-3 flex w-full flex-col gap-3 sm:w-auto sm:flex-row"
          >
            <Link
              to="/docs/$"
              params={{ _splat: "quick-start" }}
              className={button}
            >
              <Book aria-hidden className="size-[18px]" />
              Read the quick start
            </Link>
            <a href={githubUrl} className={button}>
              <Star aria-hidden className="size-[18px]" />
              Star it on GitHub
            </a>
          </div>
        </div>
      </div>
    </section>
  );
}
