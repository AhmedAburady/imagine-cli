import { useRef } from "react";

import { useGSAP } from "@/lib/gsap";

import { GeminiBadge } from "./gemini-badge";
import { DocsLink, Heading, Lede, rise } from "./heading";
import { reducedMotion } from "./scene";
import { SvgPoster } from "./svg-poster";

/**
 * SVG: what `--svg` gives back, shown as the browser draws it from the
 * file's own layers, with an editor's selection on each item.
 */
export function Svg() {
  const root = useRef<HTMLElement>(null);

  useGSAP(
    () => {
      if (root.current && !reducedMotion()) rise(root.current);
    },
    { scope: root },
  );

  return (
    <section ref={root} className="bg-ink py-24 text-white sm:py-32">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-12 px-5 sm:px-8 lg:flex-row lg:items-stretch lg:justify-between lg:gap-20 lg:px-10">
        <div className="flex min-w-0 flex-1 flex-col justify-between gap-10">
          <div className="flex flex-col gap-7">
            <Heading
              text="Get it back as SVG"
              className="text-[clamp(3rem,6.1vw,5.5rem)] leading-[0.95]"
            />
            <Lede>
              Add
              <code className="rounded-xl bg-white px-3.5 py-1 font-mono text-[0.75em] leading-[1.6] font-bold tracking-normal text-violet">
                --svg
              </code>
              to a run
            </Lede>
          </div>
          {/* The poster fills the right, so the link sits at the column's
              foot, beside the model it needs. */}
          <div className="flex flex-wrap items-center gap-3">
            <GeminiBadge model="Nano Banana 3" />
            <DocsLink
              onDark
              page="providers/gemini"
              hash="transparent-assets-and-layered-svg-nb3"
            >
              Layered SVG on Gemini
            </DocsLink>
          </div>
        </div>

        <SvgPoster className="w-full shrink-0 lg:w-[min(56%,780px)]" />
      </div>
    </section>
  );
}
