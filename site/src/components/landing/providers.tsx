import { useRef, useState } from "react";

import { gsap, useGSAP } from "@/lib/gsap";
import { cn } from "@/lib/utils";

import { PROVIDERS } from "./content";
import { rise } from "./heading";
import { playOnEnter, reducedMotion } from "./scene";

const MODELS = PROVIDERS.models;

/**
 * Providers: one prompt, three models. The picture of the model picked
 * fills the right; on the left, the command that made it, set large, and
 * the three models to pick from. Picking one changes the flag and the
 * picture at once.
 */
export function Providers() {
  const root = useRef<HTMLElement>(null);
  const [active, setActive] = useState(0);

  useGSAP(
    () => {
      const section = root.current;
      if (!section || reducedMotion()) return;
      const tl = gsap.timeline({ paused: true });
      rise(tl, section);
      tl.from(
        "[data-command]",
        { autoAlpha: 0, y: 24, duration: 0.7, ease: "power3.out" },
        0.3,
      )
        .from(
          "[data-model]",
          {
            autoAlpha: 0,
            y: 16,
            duration: 0.5,
            ease: "power3.out",
            stagger: 0.08,
          },
          0.5,
        )
        .from(
          "[data-picture]",
          {
            clipPath: "inset(0% 0% 100% 0% round 26px)",
            duration: 1.1,
            ease: "power4.inOut",
          },
          0.2,
        );
      playOnEnter(section, tl, "top 70%");
    },
    { scope: root },
  );

  return (
    <section ref={root} className="bg-ink py-24 text-white sm:py-32">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-10 px-5 sm:px-8 lg:flex-row lg:items-stretch lg:gap-20 lg:px-10">
        <div className="flex min-w-0 flex-1 flex-col justify-between gap-10">
          <div className="@container flex flex-col gap-8">
            <h2 className="font-heading text-[clamp(2.5rem,4.4vw,4rem)] leading-[1] font-extrabold tracking-[-0.045em]">
              {["Providers", "are", "just", "flags"].map((word, index) => (
                <span key={word}>
                  {index > 0 && " "}
                  <span className="-mb-[0.12em] inline-block overflow-hidden pb-[0.12em] align-top">
                    <span data-rise className="inline-block">
                      {word}
                    </span>
                  </span>
                </span>
              ))}
            </h2>
            {/* Two lines, sized so the longest flag fits the column. */}
            <p
              data-command
              aria-live="polite"
              className="flex flex-col font-mono text-[min(76px,calc(100cqi/10.2))] leading-[1.1] font-extrabold tracking-[-0.04em] whitespace-pre"
            >
              <span className="text-green">imagine</span>
              <span className="text-pink">{MODELS[active].flag}</span>
            </p>
          </div>

          <ul className="flex flex-col border-t border-white/15">
            {MODELS.map((model, index) => (
              <li key={model.flag} data-model>
                <button
                  type="button"
                  aria-pressed={index === active}
                  onClick={() => setActive(index)}
                  className={cn(
                    "flex w-full cursor-pointer items-center justify-between gap-4 border-b border-white/15 py-4 text-left font-mono text-[15px] font-bold outline-none focus-visible:bg-white/5 sm:py-5 sm:text-[18px]",
                    index === active
                      ? "text-green"
                      : "text-white/55 hover:text-white",
                  )}
                >
                  <span className="flex items-center gap-3.5">
                    <span
                      aria-hidden
                      className={cn(
                        "size-2.5 rounded-full",
                        index === active ? "bg-green" : "bg-white/25",
                      )}
                    />
                    {model.model}
                  </span>
                  <span className="font-heading text-[15px] font-semibold sm:text-[16px]">
                    {model.provider}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </div>

        {/* All three load up front, so a pick shows at once. */}
        <div
          data-picture
          className="relative aspect-square w-full shrink-0 overflow-hidden rounded-[18px] bg-[#161616] sm:rounded-[26px] lg:w-[min(52%,640px)]"
        >
          {MODELS.map((model, index) => (
            <img
              key={model.flag}
              src={model.src}
              alt={
                index === active ? `${PROVIDERS.alt}, by ${model.model}` : ""
              }
              aria-hidden={index !== active || undefined}
              draggable={false}
              className={cn(
                "absolute inset-0 size-full object-cover",
                index !== active && "invisible",
              )}
            />
          ))}
        </div>
      </div>
    </section>
  );
}
