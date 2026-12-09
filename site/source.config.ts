import { defineConfig } from "fumadocs-mdx/config";
import type { ThemeRegistration } from "shiki";

/**
 * The Shiki themes for code blocks in the docs, from the brand palette in
 * src/brand.css. The scopes are the ones Shiki's bash, YAML and JSON
 * grammars actually emit (checked with codeToTokens):
 *
 * - the command (`imagine`, `brew`, `curl`) and keys in YAML and JSON: the
 *   accent, `--signal` (violet on light, lime on dark);
 * - flags (`-p`, `--mask`): brand pink;
 * - quoted strings, which are nearly always prompts: brand green;
 * - comments and pipes: muted;
 * - everything else (subcommands, paths, sizes, plain values): the text
 *   colour.
 *
 * Colour and italics only: Fumadocs' shiki.css maps Shiki's colour and
 * font-style variables, not font-weight, so a bold token would not render.
 *
 * Unquoted YAML values and shell arguments are `string.unquoted` scopes, so
 * only `string.quoted` takes the string colour; otherwise every value in a
 * batch file would light up.
 */
interface Palette {
  text: string;
  muted: string;
  accent: string;
  flag: string;
  string: string;
}

function theme(
  name: string,
  type: "light" | "dark",
  c: Palette,
): ThemeRegistration {
  return {
    name,
    type,
    colors: {
      "editor.background": "#00000000",
      "editor.foreground": c.text,
    },
    tokenColors: [
      { settings: { foreground: c.text } },
      {
        scope: ["comment", "punctuation.definition.comment"],
        settings: { foreground: c.muted, fontStyle: "italic" },
      },
      {
        scope: ["entity.name.command", "entity.name.function.call"],
        settings: { foreground: c.accent },
      },
      {
        scope: ["constant.other.option"],
        settings: { foreground: c.flag },
      },
      {
        scope: [
          "entity.name.tag.yaml",
          "support.type.property-name.json",
          "punctuation.support.type.property-name",
        ],
        settings: { foreground: c.accent },
      },
      {
        scope: ["string.quoted", "punctuation.definition.string"],
        settings: { foreground: c.string },
      },
      {
        scope: [
          "keyword.operator.pipe",
          "keyword.operator.logical",
          "punctuation.separator.key-value",
          "punctuation.separator.dictionary",
          "punctuation.definition.dictionary",
          "punctuation.definition.array",
        ],
        settings: { foreground: c.muted },
      },
    ],
  };
}

const codeThemes = {
  light: theme("imagine-light", "light", {
    text: "#0a0a0a",
    muted: "#555555",
    accent: "#8b2cff",
    // Pink and green are fills in the brand; as text on white they take
    // deeper tones (pink is the light theme's --destructive).
    flag: "#d6006f",
    string: "#14803a",
  }),
  dark: theme("imagine-dark", "dark", {
    text: "#ffffff",
    muted: "#bdbdbd",
    accent: "#dfff2e",
    flag: "#ff7ad9",
    string: "#3ee86b",
  }),
};

/**
 * Fumadocs MDX's global options (fumadocs.dev/docs/mdx/global): the code
 * themes for Rehype Code (fumadocs.dev/docs/headless/mdx/rehype-code).
 */
export default defineConfig({
  mdxOptions: {
    rehypeCodeOptions: { themes: codeThemes },
  },
});
