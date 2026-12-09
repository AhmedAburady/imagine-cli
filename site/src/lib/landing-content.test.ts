import { existsSync } from "node:fs";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vite-plus/test";

import { type Token, tokens } from "@/components/landing/command";
import * as content from "@/components/landing/content";
import { keystrokes } from "@/components/landing/sequence";

/**
 * The landing page's data and the pure helpers its terminal scenes run on:
 * the pictures it names exist, commands highlight the way a shell reads
 * them, and typing is believable and the same on every visit.
 */

const PUBLIC = fileURLToPath(new URL("../../public", import.meta.url));

/** Every `src` string anywhere in a value. */
function sources(value: unknown): string[] {
  if (Array.isArray(value)) return value.flatMap(sources);
  if (value && typeof value === "object")
    return Object.entries(value).flatMap(([key, item]) =>
      key === "src" && typeof item === "string" ? [item] : sources(item),
    );
  return [];
}

describe("content", () => {
  const images = sources(content);

  it("names pictures", () => {
    expect(images.length).toBeGreaterThan(10);
  });

  it.each(images)("%s is in public/", (src) => {
    expect(src.startsWith("/")).toBe(true);
    expect(existsSync(`${PUBLIC}${src}`)).toBe(true);
  });
});

const kinds = (line: string) =>
  tokens(line)
    .filter((token) => token.text.trim())
    .map((token): [string, Token["kind"]] => [token.text, token.kind]);

describe("tokens", () => {
  it("highlights the command, its flags and the rest", () => {
    expect(kinds("imagine -s 2K describe")).toEqual([
      ["imagine", "command"],
      ["-s", "flag"],
      ["2K", "plain"],
      ["describe", "plain"],
    ]);
  });

  it("keeps a quoted prompt in one piece", () => {
    expect(kinds('imagine -p "a cat -n 3" -n 2')).toEqual([
      ["imagine", "command"],
      ["-p", "flag"],
      ['"a cat -n 3"', "string"],
      ["-n", "flag"],
      ["2", "plain"],
    ]);
  });

  it("reads a quote still being typed as a string", () => {
    expect(kinds('imagine -p "an astro')).toEqual([
      ["imagine", "command"],
      ["-p", "flag"],
      ['"an astro', "string"],
    ]);
  });

  it("starts a new command after | and &&", () => {
    expect(kinds("curl -fsSL https://x.sh | sh && imagine -v")).toEqual([
      ["curl", "command"],
      ["-fsSL", "flag"],
      ["https://x.sh", "plain"],
      ["|", "plain"],
      ["sh", "command"],
      ["&&", "plain"],
      ["imagine", "command"],
      ["-v", "flag"],
    ]);
  });

  it("loses no character, whitespace included", () => {
    const line = content.INSTALL;
    expect(
      tokens(line)
        .map((token) => token.text)
        .join(""),
    ).toBe(line);
  });
});

describe("keystrokes", () => {
  const text = content.HERO.first.command;
  const from = "imagine -p ";

  it("starts at `from` and ends at the text", () => {
    const { frames, times } = keystrokes(text, { from, seed: 7 });
    expect(frames[0]).toBe(from);
    expect(times[0]).toBe(0);
    expect(frames.at(-1)).toBe(text);
    expect(frames).toHaveLength(times.length);
  });

  it("moves time forward with every key", () => {
    for (const seed of [1, 2, 3, 42, 1234]) {
      const { times } = keystrokes(text, { seed, slips: 3 });
      for (let at = 1; at < times.length; at++)
        expect(times[at]).toBeGreaterThan(times[at - 1]);
    }
  });

  it("types the same way for the same seed", () => {
    expect(keystrokes(text, { seed: 5 })).toEqual(
      keystrokes(text, { seed: 5 }),
    );
  });

  it("types differently for another seed", () => {
    expect(keystrokes(text, { seed: 5 }).times).not.toEqual(
      keystrokes(text, { seed: 6 }).times,
    );
  });
});
