/**
 * Command highlighting for the landing page, in the docs' dark code colours
 * (source.config.ts): commands in lime, flags in pink, quoted text in green,
 * the rest in white. Typed text is highlighted again as each key lands, so
 * a prompt turns green with its opening quote.
 */

export type Token = {
  text: string;
  kind: "command" | "flag" | "string" | "plain";
};

export const TOKEN_CLASS: Record<Token["kind"], string> = {
  command: "text-lime",
  flag: "text-pink",
  string: "text-green",
  plain: "text-white",
};

// A quoted run (closed, or still being typed), whitespace, or a bare word.
const SHELL_PART = /"[^"]*"?|\s+|[^\s"]+/g;

/** Splits a command line. The word after a pipe starts a new command. */
export function tokens(line: string): Token[] {
  let expectCommand = true;
  return (line.match(SHELL_PART) ?? []).map((text) => {
    if (/^\s/.test(text)) return { text, kind: "plain" };
    if (text.startsWith('"')) return { text, kind: "string" };
    if (text === "|" || text === "&&") {
      expectCommand = true;
      return { text, kind: "plain" };
    }
    if (expectCommand) {
      expectCommand = false;
      return { text, kind: "command" };
    }
    if (text.startsWith("-")) return { text, kind: "flag" };
    return { text, kind: "plain" };
  });
}

/** Replaces an element's content with highlighted spans, for typing. */
export function paint(element: HTMLElement, text: string) {
  element.replaceChildren(
    ...tokens(text).map((token) => {
      const span = document.createElement("span");
      span.className = TOKEN_CLASS[token.kind];
      span.textContent = token.text;
      return span;
    }),
  );
}
