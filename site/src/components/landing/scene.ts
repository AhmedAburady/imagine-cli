import { ScrollTrigger } from "@/lib/gsap";

/** True when the visitor has asked for less motion. */
export function reducedMotion() {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/**
 * Plays a timeline once, when `trigger` comes into view (by default when
 * its top passes 70% of the screen), and once the pictures inside it have
 * loaded, so no scene plays over an empty frame; a picture slower than
 * 1.5s does not hold it up longer. Scrolling starts it and never scrubs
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
    onEnter: () => {
      const pictures = [...trigger.querySelectorAll("img")].map((image) =>
        image.decode().catch(() => undefined),
      );
      const patience = new Promise((done) => setTimeout(done, 1500));
      // Gone from the page while it waited (the visitor navigated away):
      // the scene was cleaned up, so it must not start.
      void Promise.race([Promise.all(pictures), patience]).then(() => {
        if (trigger.isConnected) tl.play();
      });
    },
  });
}
