import { ScrollTrigger } from "@/lib/gsap";

/** True when the visitor has asked for less motion. */
export function reducedMotion() {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/**
 * Plays a timeline once, when `trigger` comes into view (by default when
 * its top passes 70% of the screen), and once the pictures inside it have
 * loaded, so no scene plays over an empty frame; a picture slower than
 * 1.5s does not hold it up longer. `pictures` names more to wait for, such
 * as an SVG's <image> layers, which are not <img> elements. Scrolling starts it and never scrubs
 * it. With reduced motion it shows its end at once.
 */
export function playOnEnter(
  trigger: Element,
  tl: gsap.core.Timeline,
  start = "top 70%",
  pictures: string[] = [],
) {
  if (reducedMotion()) {
    tl.progress(1);
    return;
  }
  ScrollTrigger.create({
    trigger,
    start,
    once: true,
    onEnter: () => {
      const images = [
        ...trigger.querySelectorAll("img"),
        ...pictures.map((src) => Object.assign(new Image(), { src })),
      ];
      const decoded = images.map((image) =>
        image.decode().catch(() => undefined),
      );
      const patience = new Promise((done) => setTimeout(done, 1500));
      // Gone from the page while it waited (the visitor navigated away):
      // the scene was cleaned up, so it must not start.
      void Promise.race([Promise.all(decoded), patience]).then(() => {
        if (trigger.isConnected) tl.play();
      });
    },
  });
}
