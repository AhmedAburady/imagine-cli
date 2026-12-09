import { gsap } from "@/lib/gsap";

import { paint } from "./command";
import type { Progress, Run } from "./content";
import { BAR_CELLS } from "./terminal";

/**
 * The pieces of a terminal scene, added to a paused GSAP timeline: typing,
 * a live run, and the feed following new output. They add tweens only, so
 * a timeline can play, or jump straight to its end.
 */

type Timeline = gsap.core.Timeline;

// mulberry32: the same seed types the same way on every visit.
function random(seed: number) {
  let state = seed >>> 0;
  return () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let t = state;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const ROWS = ["qwertyuiop", "asdfghjkl", "zxcvbnm"];

// A key next to the one meant, for a slip of the finger.
function slip(key: string, chance: () => number) {
  for (const row of ROWS) {
    const at = row.indexOf(key);
    if (at === -1) continue;
    const near = [row[at - 1], row[at + 1]].filter(Boolean);
    return near[Math.floor(chance() * near.length)];
  }
  return key;
}

/** What the line shows after each key, and when (in seconds). */
export type Keystrokes = { frames: string[]; times: number[] };

/**
 * How a person types `text` after `from`: uneven gaps, a beat between
 * words, a longer one before a flag, and now and then a wrong key, noticed,
 * deleted and fixed. `speed` divides every gap.
 */
export function keystrokes(
  text: string,
  {
    from = "",
    seed = 1,
    speed = 1,
    slips = 1,
  }: { from?: string; seed?: number; speed?: number; slips?: number } = {},
): Keystrokes {
  const chance = random(seed);
  const frames = [from];
  const times = [0];
  let time = 0;
  const press = (shown: string, gap: number) => {
    time += gap / speed;
    frames.push(shown);
    times.push(time);
  };

  let left = slips;
  for (let at = from.length; at < text.length; at++) {
    const key = text[at];
    const before = text.slice(0, at);
    const previous = text[at - 1] ?? "";
    let gap = 0.06 + chance() * 0.09;
    if (previous === " ") gap += 0.04 + chance() * 0.1;
    if (key === "-" && previous === " ") gap += 0.18 + chance() * 0.22;
    if (/[,.:]/.test(previous)) gap += 0.12 + chance() * 0.12;

    if (
      left > 0 &&
      /[a-z]/.test(key) &&
      at > from.length + 8 &&
      chance() < 0.05
    ) {
      left--;
      press(before + slip(key, chance), gap);
      press(before, 0.28 + chance() * 0.18);
      press(before + key, 0.1 + chance() * 0.06);
      continue;
    }
    press(before + key, gap);
  }
  return { frames, times };
}

function pair(root: Element, name: string) {
  const typing = root.querySelector<HTMLElement>(`[data-typing="${name}"]`);
  const typed = root.querySelector<HTMLElement>(`[data-typed="${name}"]`);
  if (!typing || !typed) throw new Error(`no typed text named ${name}`);
  return { typing, typed };
}

/**
 * Sets a <Typed> pair up when the scene is built: the finished text gives
 * way to its twin, which starts out showing `from`.
 */
export function prepare(root: Element, name: string, from = "") {
  const { typing, typed } = pair(root, name);
  gsap.set(typed, { display: "none" });
  gsap.set(typing, { display: "inline" });
  paint(typing, from);
}

/** Plays keystrokes into a prepared <Typed> pair. Returns how long they take. */
export function type(
  tl: Timeline,
  root: Element,
  name: string,
  strokes: Keystrokes,
  at: gsap.Position,
) {
  const { typing } = pair(root, name);
  const { frames, times } = strokes;
  const duration = times[times.length - 1];
  let shown = -1;
  const clock = { time: 0 };
  tl.to(
    clock,
    {
      time: duration,
      duration,
      ease: "none",
      onUpdate: () => {
        let frame = 0;
        while (frame + 1 < times.length && times[frame + 1] <= clock.time)
          frame++;
        if (frame === shown) return;
        shown = frame;
        paint(typing, frames[frame]);
      },
    },
    at,
  );
  return duration;
}

/** Puts the finished text back once its typing is over. */
export function settle(
  tl: Timeline,
  root: Element,
  name: string,
  at: gsap.Position,
) {
  const { typing, typed } = pair(root, name);
  tl.set(typing, { display: "none" }, at).set(
    typed,
    { display: "inline" },
    "<",
  );
}

/** Turns a command line's caret on or off. */
export function caret(
  tl: Timeline,
  root: Element,
  name: string,
  on: boolean,
  at: gsap.Position,
) {
  tl.set(
    root.querySelector(`[data-caret="${name}"]`),
    { visibility: on ? "visible" : "hidden" },
    at,
  );
}

/**
 * A progress line, played in `duration` seconds. It counts images as they
 * finish: the pill and the clock tick, and the bar loads steadily across
 * the run, reaching each image's share as that image finishes. The mark
 * turns in steps like a spinner. Once the bar is full the line clears, as
 * imagine clears it. Returns how long the line is on screen.
 */
export function progress(
  tl: Timeline,
  root: Element,
  name: string,
  data: Progress,
  duration: number,
  at: gsap.Position,
) {
  const line = root.querySelector<HTMLElement>(`[data-progress="${name}"]`);
  if (!line) throw new Error(`no progress line named ${name}`);
  const count = line.querySelector<HTMLElement>("[data-count]");
  const clock = line.querySelector<HTMLElement>("[data-clock]");
  const cells = [...line.querySelectorAll<HTMLElement>("[data-cell]")];
  const total = data.done.length;
  const finishes = [...data.done].sort((a, b) => a - b);
  const seconds = finishes[finishes.length - 1];

  const state = { elapsed: 0, fill: 0 };
  const draw = () => {
    const finished = finishes.filter(
      (second) => second <= state.elapsed,
    ).length;
    if (count) count.textContent = ` ${finished}/${total} `;
    if (clock) clock.textContent = `${Math.floor(state.elapsed)}s`;
    const filled = Math.round(BAR_CELLS * state.fill);
    cells.forEach((cell, index) => {
      const on = index < filled;
      cell.textContent = on ? "█" : "░";
      cell.style.color = on ? "var(--fill)" : "";
    });
  };

  const start = `progress-${name}`;
  const shown = duration + 0.15;
  const turns = Math.max(1, Math.round(shown / 0.8));
  tl.addLabel(start, at)
    .set(line, { display: "block" }, start)
    .call(draw, undefined, start)
    .to(
      state,
      { elapsed: seconds, duration, ease: "none", onUpdate: draw },
      start,
    )
    .fromTo(
      line.querySelector("[data-spin]"),
      { rotation: 0 },
      { rotation: 360 * turns, duration: shown, ease: `steps(${turns * 8})` },
      start,
    );
  // The bar loads steadily, reaching each image's share as it finishes.
  finishes.forEach((second, index) => {
    const from = index === 0 ? 0 : finishes[index - 1];
    tl.to(
      state,
      {
        fill: (index + 1) / total,
        duration: ((second - from) / seconds) * duration,
        ease: "none",
        onUpdate: draw,
      },
      `${start}+=${((from / seconds) * duration).toFixed(3)}`,
    );
  });
  tl.set(line, { display: "none" }, `${start}+=${shown}`);
  return shown;
}

/** A whole run: the progress line, then the table and folder it prints. */
export function run(
  tl: Timeline,
  root: Element,
  name: string,
  data: Run,
  duration: number,
  at: gsap.Position,
) {
  const result = root.querySelector<HTMLElement>(`[data-result="${name}"]`);
  if (!result) throw new Error(`no run named ${name}`);
  // Not printed yet when the scene starts.
  gsap.set(result, { display: "none" });
  progress(tl, root, name, data, duration, at);
  tl.set(result, { display: "block" }, "<");
}

/** Scrolls a terminal's feed to its newest line. */
export function follow(
  tl: Timeline,
  viewport: HTMLElement,
  at: gsap.Position,
  duration = 0.35,
) {
  tl.to(
    viewport,
    {
      scrollTop: () => viewport.scrollHeight - viewport.clientHeight,
      duration,
      ease: "power2.out",
    },
    at,
  );
}
