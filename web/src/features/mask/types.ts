import type { RegionLayer } from "./painter";

export interface Region {
  id: number;
  color: string; // its tint, on the card and over the image
  prompt: string;
  layer: RegionLayer;
}

// Base is the image the edit runs on, drawn upright at the edit's size.
export interface Base {
  canvas: HTMLCanvasElement;
  src: string; // the canvas as an image, for the before/after view
  width: number;
  height: number;
  original: { width: number; height: number };
  scaled: boolean;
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
  | ({ kind: "done" } & RunResult)
  | { kind: "failed"; error: string }
  | { kind: "cancelled" };

export type ResultView = "compare" | "before" | "after";
