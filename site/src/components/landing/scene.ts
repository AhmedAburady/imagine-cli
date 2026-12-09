import { ScrollTrigger } from "@/lib/gsap";

/** True when the visitor has asked for less motion. */
export function reducedMotion() {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/**
 * Plays a timeline once, when `trigger` comes into view (by default when
 * its top passes 70% of the screen). Scrolling starts it and never scrubs
 * it. With reduced motion it shows its end at once.
 */
export function playOnEnter(
  trigger: Element,
  tl: gsap.core.Timeline,
  start = "top 70%",
) {
  if (reducedMotion()) {
    tl.progress(1);
    return;
  }
  ScrollTrigger.create({
    trigger,
    start,
    once: true,
    onEnter: () => tl.play(),
  });
}
