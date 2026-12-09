import { getBlob, getJSON, post } from "@/lib/api";

export interface MaskSession {
  round: number; // 1, then +1 per "edit again"
  name: string;
  prompt: string;
  model: string;
  modelName: string; // "Nano Banana 3"
  provider: string; // gemini or vertex
  outputs: number;
  minTiles: number;
  maxTiles: number;
  maxRatio: number;
  maxRegions: number;
}

export interface MaskResult {
  name: string;
  path: string;
  folder: string; // for display, home as ~
  url: string;
}

export interface MaskStatus {
  state: "editing" | "running" | "done" | "failed" | "cancelled";
  error?: string;
  results?: MaskResult[];
}

export const fetchSession = () => getJSON<MaskSession>("/mask/session");
export const fetchImage = () => getBlob("/mask/image");
export const fetchStatus = () => getJSON<MaskStatus>("/mask/status");
export const fetchResult = (url: string) => getBlob(url.replace(/^\/api/, ""));

export async function submitEdit(
  base: Blob,
  regions: { mask: Blob; prompt: string }[],
): Promise<void> {
  const form = new FormData();
  form.append("base", base, "base.png");
  regions.forEach((r, i) => {
    form.append(`mask${i}`, r.mask, `mask${i}.png`);
    form.append(`prompt${i}`, r.prompt);
  });
  await post("/mask/submit", form);
}

export const cancelEdit = () => post("/mask/cancel");

// RoundSource is what another round edits: a result of the last round, the
// image the session opened on, or, after a failure, the same image again.
export type RoundSource =
  | { from: "result"; index: number }
  | { from: "original" }
  | { from: "same" };

export const startRound = (source: RoundSource) =>
  post("/mask/again", JSON.stringify(source));
export const closeSession = () => post("/mask/close");
