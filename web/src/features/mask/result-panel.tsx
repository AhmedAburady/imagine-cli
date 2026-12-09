import { Check, Copy } from "lucide-react";
import { useState } from "react";

import { Button } from "@/components/brand/button";
import { cn } from "@/lib/utils";

import type { Region, SavedFile } from "./types";

interface ResultPanelProps {
  round: number;
  results: SavedFile[];
  seconds: number;
  regions: Region[];
  history: SavedFile[];
  shown: number;
  onShow: (i: number) => void;
  finished: boolean;
  busy: boolean;
  onDone: () => void;
  onAgain: () => void;
}

// ResultPanel is the side panel once an edit is saved: what happened, the
// files, what changed, earlier rounds, then Done or Edit again.
export function ResultPanel(p: ResultPanelProps) {
  const changed =
    p.regions.length === 1 ? "1 region" : `${p.regions.length} regions`;
  return (
    <>
      <div className="flex min-h-0 flex-1 flex-col gap-[14px] overflow-y-auto p-6">
        <h2 className="text-signal font-heading text-[40px] leading-[42px] font-extrabold tracking-[-0.04em]">
          {p.round > 1 ? `Edit ${p.round} ready.` : "Edit ready."}
        </h2>
        <div className="text-soft flex flex-col gap-1 pb-2.5 text-[15px] leading-[22px]">
          <p>
            {changed} changed in {p.seconds}s. Saved to:
          </p>
          {/* Truncated from the left, so the end of the path stays in view. */}
          <p
            className="truncate font-mono text-[13px] [direction:rtl]"
            title={p.results[0]?.folder}
          >
            <bdi>{p.results[0]?.folder}</bdi>
          </p>
        </div>

        <ul className="flex flex-col gap-2.5">
          {p.results.map((f, i) => (
            <li key={f.path}>
              <FileRow
                file={f}
                selected={i === p.shown}
                selectable={p.results.length > 1}
                onSelect={() => p.onShow(i)}
              />
            </li>
          ))}
        </ul>

        <Section
          title={p.regions.length === 1 ? "Change" : "Changes, in order"}
        >
          <ol className="flex flex-col gap-2">
            {p.regions.map((r) => (
              <li
                key={r.id}
                className="text-soft flex gap-2.5 text-[15px] leading-[22px]"
              >
                <span
                  aria-hidden
                  className="mt-[5px] size-3 shrink-0 rounded-[4px]"
                  style={{ background: r.color }}
                />
                <span className="text-pretty">{r.prompt}</span>
              </li>
            ))}
          </ol>
        </Section>

        {p.history.length > 0 && (
          <Section title="Earlier in this session">
            <ul className="flex flex-col gap-2">
              {p.history.map((f) => (
                <li key={f.path}>
                  <FileRow file={f} muted />
                </li>
              ))}
            </ul>
          </Section>
        )}
      </div>

      <footer className="p-6 pt-0">
        {p.finished ? (
          <p className="text-signal font-heading font-bold">
            Finished. You can close this tab.
          </p>
        ) : (
          <div className="flex gap-2.5">
            <Button
              variant="neutral"
              size="md"
              className="flex-1"
              disabled={p.busy}
              onClick={p.onDone}
            >
              Done
            </Button>
            <Button
              size="md"
              className="flex-[2]"
              disabled={p.busy}
              onClick={p.onAgain}
            >
              Edit again
            </Button>
          </div>
        )}
      </footer>
    </>
  );
}

function Section({
  title,
  children,
}: {
  title: string;
  children: React.ReactNode;
}) {
  return (
    <section className="flex flex-col gap-2.5 pt-3">
      <h3 className="font-heading text-xs font-bold tracking-[0.06em] text-muted-foreground uppercase">
        {title}
      </h3>
      {children}
    </section>
  );
}

function FileRow({
  file,
  selected,
  selectable,
  muted,
  onSelect,
}: {
  file: SavedFile;
  selected?: boolean;
  selectable?: boolean;
  muted?: boolean;
  onSelect?: () => void;
}) {
  const [copied, setCopied] = useState(false);
  return (
    <div
      className={cn(
        "flex items-center gap-3 rounded-md p-3.5",
        muted
          ? "bg-muted text-foreground"
          : "bg-raised text-raised-foreground ring-raised-line ring-1",
        selectable && selected && "ring-signal ring-2",
      )}
    >
      <button
        type="button"
        aria-label={`Show ${file.name}`}
        aria-pressed={selectable ? selected : undefined}
        disabled={!selectable}
        onClick={onSelect}
        className="flex min-w-0 flex-1 items-center gap-3 text-left disabled:cursor-default"
      >
        <img
          src={file.src}
          alt=""
          className="size-9 shrink-0 rounded-[8px] object-cover"
        />
        <span
          className="min-w-0 truncate font-heading text-sm leading-[18px] font-bold"
          title={file.path}
        >
          {file.name}
        </span>
      </button>
      <Button
        variant="secondary"
        size="xs"
        onClick={() =>
          void navigator.clipboard.writeText(file.path).then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 1500);
          })
        }
      >
        {copied ? <Check /> : <Copy />}
        {copied ? "Copied" : "Copy path"}
      </Button>
    </div>
  );
}
