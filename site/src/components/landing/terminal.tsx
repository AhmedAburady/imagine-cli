import type { CSSProperties, ReactNode } from "react";

import { Mark } from "@/components/brand/mark";
import { cn } from "@/lib/utils";

import { TOKEN_CLASS, tokens } from "./command";
import type { Progress, Run } from "./content";

/**
 * The terminal on the landing page. Every piece renders its finished state,
 * so the page reads the same without JavaScript; a scene hides what has not
 * happened yet and plays it back. The pieces a scene drives carry data-*
 * attributes it looks up by name.
 *
 * Text sits on one character grid: every line starts at the prompt's left
 * edge, and output wider than a narrow terminal shrinks to fit rather than
 * wrapping (see Fitted).
 */

export const BAR_CELLS = 28;
// Columns of the progress line: the spinner with its space, the gap
// between its parts, and the clock ("12s").
const SPINNER = 2;
const GAP = 2;
const CLOCK = 4;

/** A window: three dots, a title, then the content. */
export function Window({
  title,
  children,
  className,
  bodyClassName,
}: {
  title: string;
  children: ReactNode;
  className?: string;
  bodyClassName?: string;
}) {
  return (
    <div
      className={cn(
        "flex flex-col overflow-hidden rounded-2xl bg-ink text-white",
        className,
      )}
    >
      <div className="relative flex h-10 shrink-0 items-center gap-2 border-b border-white/10 px-4">
        <span className="size-3 rounded-full bg-pink" />
        <span className="size-3 rounded-full bg-lime" />
        <span className="size-3 rounded-full bg-green" />
        <span className="absolute inset-x-20 truncate text-center font-mono text-[13px] font-medium">
          {title}
        </span>
      </div>
      <div className={cn("min-h-0 flex-1", bodyClassName)}>{children}</div>
    </div>
  );
}

/** Highlighted text, as React renders it. */
export function Highlighted({ text }: { text: string }) {
  return tokens(text).map((token, index) => (
    <span key={index} className={TOKEN_CLASS[token.kind]}>
      {token.text}
    </span>
  ));
}

/**
 * Text a scene types. React renders the finished text; while the scene
 * types, that is hidden and the keystrokes land in its empty twin.
 */
function Typed({ text, name }: { text: string; name: string }) {
  return (
    <>
      <span data-typing={name} aria-hidden className="hidden" />
      <span data-typed={name}>
        <Highlighted text={text} />
      </span>
    </>
  );
}

/** The caret, shown while a line is being typed. */
function Caret({ name }: { name: string }) {
  return (
    <span
      data-caret={name}
      aria-hidden
      className="invisible inline-block h-[1.2em] w-[1ch] animate-caret bg-lime align-[-0.25em]"
    />
  );
}

/** The shell prompt and a command typed at it. Long commands wrap. */
export function CommandLine({
  command,
  name,
  className,
}: {
  command: string;
  name: string;
  className?: string;
}) {
  return (
    <p
      data-line={name}
      className={cn(
        "font-semibold [overflow-wrap:anywhere] whitespace-pre-wrap",
        className,
      )}
    >
      <span className="text-violet select-none">$ </span>
      <Typed text={command} name={name} />
      <Caret name={name} />
    </p>
  );
}

/**
 * Monospace output that never wraps: it shrinks so `columns` characters fit
 * the width of the nearest @container (a JetBrains Mono character is 0.6em
 * wide), and never grows past the terminal's own size.
 */
function Fitted({
  columns,
  children,
  className,
  ...data
}: {
  columns: number;
  children: ReactNode;
  className?: string;
} & Record<`data-${string}`, string>) {
  return (
    <pre
      {...data}
      className={cn("font-mono leading-[1.45] whitespace-pre", className)}
      style={{
        fontSize: `min(1em, calc(100cqi / ${(columns * 0.6).toFixed(1)}))`,
      }}
    >
      {children}
    </pre>
  );
}

/**
 * imagine's live progress line, laid out as imagine lays it out: spinner,
 * header, the n/total pill, the 28-cell bar and the elapsed clock, two
 * spaces apart. The spinner is the imagine mark, one column wide plus its
 * space, flush with the prompt above. Hidden until a scene runs it; imagine
 * clears the line when the run ends.
 */
export function ProgressLine({ run, name }: { run: Progress; name: string }) {
  const total = run.done.length;
  // The spinner and its space, the header, the count pill, the bar and
  // the clock, two spaces apart.
  const columns =
    SPINNER +
    run.header.length +
    GAP +
    ` ${total}/${total} `.length +
    GAP +
    BAR_CELLS +
    GAP +
    CLOCK;
  return (
    <Fitted columns={columns} className="hidden" data-progress={name}>
      <span className="inline-flex w-[2ch] align-[-0.12em]">
        <span data-spin className="block size-[1ch] text-lime">
          <Mark className="size-full" />
        </span>
      </span>
      <span className="font-bold">{run.header}</span>
      {"  "}
      <span data-count className="bg-lime font-bold text-ink">
        {` 0/${total} `}
      </span>
      {"  "}
      <span aria-hidden>
        {Array.from({ length: BAR_CELLS }, (_, cell) => (
          <span
            key={cell}
            data-cell
            className="text-white/25"
            style={{ "--fill": barColour(cell) } as CSSProperties}
          >
            ░
          </span>
        ))}
      </span>
      {"  "}
      <span data-clock>0s</span>
    </Fitted>
  );
}

// A filled cell's colour: the bar blends from the brand's violet to its pink
// across its cells, as the progress bar's default blend does. Empty cells
// show the track.
function barColour(cell: number) {
  const t = cell / (BAR_CELLS - 1);
  const mix = (from: number, to: number) => Math.round(from + (to - from) * t);
  return `rgb(${mix(0x8b, 0xff)} ${mix(0x2c, 0x7a)} ${mix(0xff, 0xd9)})`;
}

/** What imagine prints when a run is done: the table, then the folder. */
export function RunResult({ run, name }: { run: Run; name: string }) {
  const columns = run.table[0].length;
  return (
    <div data-result={name}>
      <Table lines={run.table} />
      <Fitted columns={columns}>
        {"  "}
        <span className="text-lime">→</span> {run.folder}
      </Fitted>
    </div>
  );
}

const BOX = /[╭╮╰╯├┤┬┴┼─│]+/g;

/** A box-drawing table: borders in violet, the header row in bold lime. */
function Table({ lines }: { lines: string[] }) {
  return (
    <Fitted columns={lines[0].length}>
      {lines.map((line, row) => (
        <span
          key={row}
          className={cn("block", row === 1 && "font-bold text-lime")}
        >
          {split(line).map((part, index) => (
            <span
              key={index}
              className={part.border ? "font-normal text-violet" : undefined}
            >
              {part.text}
            </span>
          ))}
        </span>
      ))}
    </Fitted>
  );
}

function split(line: string) {
  const parts: { text: string; border: boolean }[] = [];
  let last = 0;
  for (const match of line.matchAll(BOX)) {
    if (match.index > last)
      parts.push({ text: line.slice(last, match.index), border: false });
    parts.push({ text: match[0], border: true });
    last = match.index + match[0].length;
  }
  if (last < line.length) parts.push({ text: line.slice(last), border: false });
  return parts;
}
