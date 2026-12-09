import { ApiError, beacon, getBlob, getJSON, post } from "@/lib/api";

export interface MaskSession {
  round: number; // 1, then +1 per round after it
  name: string;
  prompt: string;
  model: string;
  modelName: string; // "Nano Banana 3"
  provider: string; // gemini or vertex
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
  state: "editing" | "running" | "done" | "failed" | "cancelled" | "closed";
  error?: string;
  prompts?: string[]; // of the edit sent last
  results?: MaskResult[];
}

export const fetchSession = () => getJSON<MaskSession>("/mask/session");
export const fetchImage = () => getBlob("/mask/image");
export const fetchStatus = () => getJSON<MaskStatus>("/mask/status");
export const fetchResult = (url: string) => getBlob(url);

// The page's object URLs (the base and the results), revoked when the
// editor goes away.
const objectURLs = new Set<string>();
export function objectURL(blob: Blob): string {
  const url = URL.createObjectURL(blob);
  objectURLs.add(url);
  return url;
}
export function revokeObjectURLs(): void {
  for (const url of objectURLs) URL.revokeObjectURL(url);
  objectURLs.clear();
}

// SubmitError is an edit the server refused before running it: the page
// is still editing, so the fix is to change the edit and send it again.
export class SubmitError extends Error {}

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
  try {
    await post("/mask/submit", form);
  } catch (err) {
    if (err instanceof ApiError && err.status !== 409) {
      throw new SubmitError(err.message);
    }
    throw err;
  }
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
// The page is unloading: closed, or reloading and about to come back.
export const leaveSession = () => beacon("/mask/leave");
