import { useRef } from "react";

import { gsap, useGSAP } from "@/lib/gsap";

import type { Picture } from "./content";
import { reducedMotion } from "./scene";

/**
 * Where each layer lands when the fan opens, as the Paper design places
 * them: the first (the background) at the back, top right, each next one a
 * step down and left in front of it. Percentages of the stage.
 */
const FAN: [x: number, y: number][] = [
  [36.76, 2.65],
  [28.68, 10.36],
  [20.59, 18.08],
  [12.5, 25.8],
  [4.41, 33.52],
];

/** The size of a fanned layer, as a share of the stage. */
const SCALE = 0.5956;

/** Every layer stacked where it stands: the picture, whole. */
const ASSEMBLED = {
  xPercent: 0,
  yPercent: 0,
  scale: 1,
  borderRadius: 0,
  borderColor: "rgb(255 255 255 / 0)",
  backgroundColor: "rgb(139 44 255 / 0)",
};

const sheets = (fan: Element) => fan.querySelectorAll("[data-layer]");

/**
 * Lifts a fan's layers apart, back to front, into a cascade of sheets. The
 * cut-outs get a faint violet sheet, so one that is mostly transparent
 * still reads as a layer.
 */
export function openFan(fan: Element) {
  return gsap.to(sheets(fan), {
    xPercent: (index: number) => FAN[index % FAN.length][0],
    yPercent: (index: number) => FAN[index % FAN.length][1],
    scale: SCALE,
    borderRadius: 24,
    borderColor: "rgb(255 255 255 / 0.3)",
    backgroundColor: (index: number) =>
      index === 0 ? "rgb(139 44 255 / 0)" : "rgb(139 44 255 / 0.07)",
    duration: reducedMotion() ? 0 : 0.9,
    ease: "power3.inOut",
    stagger: reducedMotion() ? 0 : 0.06,
  });
}

/** Puts a fan's layers back together, front to back. */
export function assembleFan(fan: Element) {
  return gsap.to(sheets(fan), {
    ...ASSEMBLED,
    duration: reducedMotion() ? 0 : 0.7,
    ease: "power3.inOut",
    stagger: reducedMotion() ? 0 : { each: 0.05, from: "end" },
  });
}

/**
 * Full-canvas layers of one picture, stacked where they stand, so they
 * show the picture whole until openFan lifts them apart. Fills its
 * positioned parent; the parent's timelines open and assemble it.
 */
export function LayerFan({ layers }: { layers: Picture[] }) {
  const root = useRef<HTMLDivElement>(null);

  useGSAP(
    () => {
      gsap.set("[data-layer]", { transformOrigin: "0 0", ...ASSEMBLED });
    },
    { scope: root },
  );

  return (
    <div ref={root} data-fan className="absolute inset-0">
      {layers.map((layer) => (
        <div
          key={layer.src}
          data-layer
          className="absolute inset-0 overflow-hidden border-2 border-transparent"
        >
          <img
            src={layer.src}
            alt={layer.alt}
            draggable={false}
            loading="lazy"
            className="size-full object-cover"
          />
        </div>
      ))}
    </div>
  );
}
