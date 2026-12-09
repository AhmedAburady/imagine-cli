import { Eraser, Plus, RotateCcw, Sparkles, Trash2 } from "lucide-react";

import { Button } from "@/components/brand/button";
import { StatusPill } from "@/components/brand/status";
import { Textarea } from "@/components/ui/textarea";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";

import type { Base, Phase, Region } from "./types";

interface RegionsPanelProps {
  base: Base;
  regions: Region[];
  activeId: number;
  painted: Record<number, boolean>;
  maxRegions: number;
  phase: Phase;
  busy: boolean;
  onSelect: (id: number) => void;
  onPrompt: (id: number, prompt: string) => void;
  onClear: (region: Region) => void;
  onRemove: (id: number) => void;
  onAdd: () => void;
  onCancel: () => void;
  onGenerate: () => void;
  onTryAgain: () => void;
}

// RegionsPanel is the side panel while painting: one card per region, in
// its colour, with what to paint there, then the actions.
export function RegionsPanel(p: RegionsPanelProps) {
  const editing = p.phase.kind === "editing";
  const missing = p.regions.find((r) => !p.painted[r.id] || !r.prompt.trim());
  return (
    <>
      <div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-6">
        <div className="flex items-center justify-between">
          <h2 className="font-heading text-lg leading-6 font-extrabold tracking-[-0.02em]">
            Regions
          </h2>
          <Button
            variant="neutral"
            size="sm"
            disabled={!editing || p.regions.length >= p.maxRegions}
            onClick={p.onAdd}
          >
            <Plus /> Add region
          </Button>
        </div>

        {p.regions.map((r, i) => (
          <RegionCard
            key={r.id}
            index={i}
            region={r}
            active={r.id === p.activeId}
            painted={!!p.painted[r.id]}
            removable={p.regions.length > 1}
            disabled={!editing}
            onSelect={() => p.onSelect(r.id)}
            onPrompt={(prompt) => p.onPrompt(r.id, prompt)}
            onClear={() => p.onClear(r)}
            onRemove={() => p.onRemove(r.id)}
          />
        ))}

        {p.regions.length > 1 && (
          <p className="text-sm text-muted-foreground">
            Google takes one mask per edit, so the regions run one after
            another, each on the previous result: {p.regions.length} calls.
          </p>
        )}
        {p.base.scaled && (
          <p className="text-sm text-muted-foreground">
            The image is {p.base.original.width}×{p.base.original.height}; the
            edit runs at {p.base.width}×{p.base.height}, the largest a mask edit
            takes. Upscale the result afterwards with{" "}
            <code className="font-mono text-foreground">imagine upscale</code>.
          </p>
        )}
      </div>

      <footer className="flex flex-col gap-3 p-6 pt-0">
        {p.phase.kind === "failed" && (
          <div className="flex flex-col gap-3">
            <StatusPill tone="failed">The edit failed.</StatusPill>
            <p className="text-soft text-sm">{p.phase.error}</p>
            <Button
              variant="neutral"
              size="sm"
              className="self-start"
              disabled={p.busy}
              onClick={p.onTryAgain}
            >
              <RotateCcw /> Try again
            </Button>
          </div>
        )}
        {p.phase.kind === "cancelled" ? (
          <p className="text-signal font-heading font-bold">
            Cancelled. Nothing was sent; you can close this tab.
          </p>
        ) : (
          <>
            {editing && missing && (
              <p className="text-sm text-muted-foreground">
                {p.painted[missing.id]
                  ? `Describe what to paint in region ${p.regions.indexOf(missing) + 1}.`
                  : `Paint region ${p.regions.indexOf(missing) + 1} on the image.`}
              </p>
            )}
            <div className="flex gap-2.5">
              <Button
                variant="neutral"
                size="md"
                className="flex-1"
                disabled={!editing}
                onClick={p.onCancel}
              >
                Cancel
              </Button>
              <Button
                size="md"
                className="flex-[2]"
                disabled={!editing || !!missing}
                onClick={p.onGenerate}
              >
                <Sparkles /> Generate
              </Button>
            </div>
          </>
        )}
      </footer>
    </>
  );
}

function RegionCard({
  index,
  region,
  active,
  painted,
  removable,
  disabled,
  onSelect,
  onPrompt,
  onClear,
  onRemove,
}: {
  index: number;
  region: Region;
  active: boolean;
  painted: boolean;
  removable: boolean;
  disabled: boolean;
  onSelect: () => void;
  onPrompt: (prompt: string) => void;
  onClear: () => void;
  onRemove: () => void;
}) {
  return (
    <div
      className={cn(
        "flex flex-col gap-2.5 rounded-[16px] p-3.5 transition-shadow",
        active && "ring-2 ring-foreground ring-offset-2 ring-offset-background",
      )}
      style={{ background: region.color, color: region.ink }}
    >
      <div className="flex items-center gap-2">
        <button
          type="button"
          className="flex min-w-0 flex-1 items-center gap-2 text-left font-heading text-sm leading-[18px] font-bold"
          aria-pressed={active}
          disabled={disabled}
          onClick={onSelect}
        >
          <span
            aria-hidden
            className="size-3 shrink-0 rounded-[4px] bg-current"
          />
          Region {index + 1}
          {!painted && (
            <span className="font-semibold opacity-60">· not painted</span>
          )}
        </button>
        <CardAction
          label="Clear the mask"
          disabled={disabled || !painted}
          onClick={onClear}
        >
          <Eraser />
        </CardAction>
        {removable && (
          <CardAction
            label="Remove the region"
            disabled={disabled}
            onClick={onRemove}
          >
            <Trash2 />
          </CardAction>
        )}
      </div>
      <Textarea
        value={region.prompt}
        placeholder="What to paint here, e.g. a knitted lime beanie"
        aria-label={`Prompt for region ${index + 1}`}
        disabled={disabled}
        rows={2}
        onFocus={onSelect}
        onChange={(e) => onPrompt(e.target.value)}
        className="min-h-0 resize-none rounded-none border-0 bg-transparent p-0 font-sans text-[15px] leading-[22px] text-inherit shadow-none placeholder:text-current placeholder:opacity-55 focus-visible:ring-0 disabled:opacity-70 dark:bg-transparent"
      />
    </div>
  );
}

function CardAction({
  label,
  children,
  ...props
}: React.ComponentProps<"button"> & { label: string }) {
  return (
    <Tooltip>
      <TooltipTrigger
        render={
          <button
            type="button"
            aria-label={label}
            className="flex size-7 items-center justify-center rounded-[8px] hover:bg-black/10 disabled:opacity-35 [&_svg]:size-4"
            {...props}
          />
        }
      >
        {children}
      </TooltipTrigger>
      <TooltipContent>{label}</TooltipContent>
    </Tooltip>
  );
}
