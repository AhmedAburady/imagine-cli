import type { RegionLayer } from "./painter";

export interface Region {
  id: number;
  color: string; // its tint, on the card and over the image
  prompt: string;
  layer: RegionLayer;
}

// Base is the image a round edits, drawn upright at the size the edit runs
// at. In round 1 it is the -i image; later it is a result or that image.
export interface Base {
  canvas: HTMLCanvasElement;
  src: string; // the canvas as an image: "before" in the result view
  width: number;
  height: number;
  unscaled: { width: number; height: number }; // the file's own size
  scaled: boolean; // whether width x height is smaller than unscaled
}

export interface SavedFile {
  name: string;
  path: string;
  folder: string; // for display, home as ~
  src: string; // an object URL of the saved file
}

export interface RunResult {
  results: SavedFile[];
  focus: number; // where the before/after divider opens, in percent
  seconds?: number; // unknown when a reloaded page picked the run up
}

export type Phase =
  | { kind: "editing" }
  | { kind: "running" }
  | ({ kind: "ready" } & RunResult)
  | { kind: "failed"; error: string }
  | { kind: "cancelled" };

export type ResultView = "compare" | "before" | "after";
