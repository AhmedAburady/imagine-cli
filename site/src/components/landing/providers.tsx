import { useRef, useState } from "react";

import { gsap, useGSAP } from "@/lib/gsap";
import { cn } from "@/lib/utils";

import { PROVIDERS } from "./content";
import { DocsLink, Heading, Lede, Pill, SectionHead, rise } from "./heading";
import { playOnEnter, reducedMotion } from "./scene";
import { Highlighted } from "./terminal";

const MODELS = PROVIDERS.models;

/**
 * Providers: one prompt, three models, side by side. Each answer is a
 * panel; the picked one widens to show its picture whole, with its model,
 * provider and time, and the command above takes its flag. On a phone the
 * panels stack.
 */
export function Providers() {
  const root = useRef<HTMLElement>(null);
  const [active, setActive] = useState(0);

  useGSAP(
    () => {
      const section = root.current;
      if (!section || reducedMotion()) return;
      rise(section);
      const tl = gsap.timeline({ paused: true });
      tl.set("[data-panel]", { autoAlpha: 1 }, 0).from(
        "[data-panel]",
        {
          clipPath: "inset(100% 0% 0% 0% round 26px)",
          duration: 1,
          ease: "power4.inOut",
          stagger: 0.1,
        },
        0,
      );
      playOnEnter(section, tl, "top 70%");
    },
    { scope: root },
  );

  return (
    <section ref={root} className="bg-white py-24 text-ink sm:py-32">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-12 px-5 sm:gap-14 sm:px-8 lg:px-10">
        <SectionHead
          link={<DocsLink page="guides/providers">Providers guide</DocsLink>}
        >
          <Heading text="Providers are just flags" />
          <Lede>
            One prompt, three models. Pick one with
            <Pill>
              <span aria-live="polite">
                <Highlighted text={`imagine ${MODELS[active].flag}`} />
              </span>
            </Pill>
          </Lede>
        </SectionHead>

        <div className="flex flex-col gap-3 lg:h-[640px] lg:flex-row lg:gap-4">
          {MODELS.map((model, index) => (
            <Panel
              key={model.flag}
              model={model}
              alt={`${PROVIDERS.alt}, by ${model.model}`}
              active={index === active}
              onSelect={() => setActive(index)}
            />
          ))}
        </div>
      </div>
    </section>
  );
}

function Panel({
  model,
  alt,
  active,
  onSelect,
}: {
  model: (typeof MODELS)[number];
  alt: string;
  active: boolean;
  onSelect: () => void;
}) {
  return (
    <button
      type="button"
      data-panel
      data-enter
      aria-pressed={active}
      onClick={onSelect}
      className={cn(
        "group relative aspect-[4/3] min-w-0 cursor-pointer overflow-hidden rounded-[18px] bg-[#161616] text-left outline-none focus-visible:ring-4 focus-visible:ring-violet sm:rounded-[26px] lg:aspect-auto",
        "transition-[flex-grow] duration-700 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none",
        // Zero basis only in the row: in the phone's column, a clipped
        // panel with no basis would shrink to nothing.
        "lg:basis-0",
        active ? "lg:grow-[2.4]" : "lg:grow",
      )}
    >
      <img
        src={model.src}
        alt={alt}
        draggable={false}
        loading="lazy"
        className={cn(
          "absolute inset-0 size-full object-cover transition-transform duration-700 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none",
          !active && "lg:group-hover:scale-[1.04]",
        )}
      />

      <span className="absolute inset-x-3 top-3 flex items-start justify-between gap-2 sm:inset-x-4 sm:top-4">
        <span
          className={cn(
            "rounded-full px-3.5 py-1.5 font-mono text-[14px] leading-5 font-bold whitespace-nowrap sm:text-[15px]",
            active ? "bg-lime text-ink" : "bg-ink text-white",
          )}
        >
          {model.flag}
        </span>
      </span>

      <span
        className={cn(
          "absolute inset-x-3 bottom-3 flex items-center justify-between gap-3 rounded-[14px] bg-ink px-4 py-3 text-white sm:inset-x-4 sm:bottom-4 sm:px-5",
          "transition-[opacity,translate] duration-500 motion-reduce:transition-none",
          !active && "lg:pointer-events-none lg:translate-y-2 lg:opacity-0",
        )}
      >
        <span className="flex min-w-0 flex-col">
          <span className="truncate font-mono text-[14px] leading-5 font-bold sm:text-[16px]">
            {model.model}
          </span>
          <span className="font-heading text-[13px] leading-5 font-semibold text-white/60 sm:text-[14px]">
            {model.provider}
          </span>
        </span>
        <span className="shrink-0 font-mono text-[14px] leading-5 font-semibold text-lime sm:text-[16px]">
          {model.seconds}s
        </span>
      </span>
    </button>
  );
}
