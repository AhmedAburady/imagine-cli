import {
  Ban,
  Brush,
  CircleAlert,
  Eraser,
  Info,
  PenLine,
  Plus,
  RotateCcw,
  Trash2,
} from "lucide-react";

import { Button } from "@/components/brand/button";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import {
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupAction,
  SidebarGroupContent,
  SidebarGroupLabel,
} from "@/components/ui/sidebar";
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
  error?: string; // a Cancel or Try again that failed
  onSelect: (id: number) => void;
  onPrompt: (id: number, prompt: string) => void;
  onClear: (region: Region) => void;
  onRemove: (id: number) => void;
  onAdd: () => void;
  onCancel: () => void;
  onGenerate: () => void;
  onTryAgain: () => void;
}

// RegionsPanel is the sidebar while painting: one card per region, with
// what to paint there, notes on how the edit runs, then the actions.
export function RegionsPanel(p: RegionsPanelProps) {
  const editing = p.phase.kind === "editing";
  const missing = p.regions.find((r) => !p.painted[r.id] || !r.prompt.trim());
  const missingAt = missing ? p.regions.indexOf(missing) + 1 : 0;
  return (
    <>
      <SidebarContent className="px-2">
        <SidebarGroup>
          <SidebarGroupLabel>Regions</SidebarGroupLabel>
          <Tooltip>
            <TooltipTrigger
              render={
                <SidebarGroupAction
                  aria-label="Add region"
                  disabled={!editing || p.regions.length >= p.maxRegions}
                  onClick={p.onAdd}
                />
              }
            >
              <Plus />
            </TooltipTrigger>
            <TooltipContent>Add region</TooltipContent>
          </Tooltip>
          <SidebarGroupContent className="flex flex-col gap-2">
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
          </SidebarGroupContent>
        </SidebarGroup>

        {(p.regions.length > 1 || p.base.scaled) && (
          <SidebarGroup>
            <SidebarGroupLabel>How it runs</SidebarGroupLabel>
            <SidebarGroupContent className="flex flex-col gap-2">
              {p.regions.length > 1 && (
                <Note>
                  The model takes one mask per edit, so the regions run in
                  order, each on the last result: {p.regions.length} calls.
                </Note>
              )}
              {p.base.scaled && (
                <Note>
                  The edit runs at {p.base.width} × {p.base.height}, the largest
                  a mask edit takes, not the image's {p.base.original.width} ×{" "}
                  {p.base.original.height}. Upscale the result with{" "}
                  <code className="font-mono text-foreground">
                    imagine upscale
                  </code>
                  .
                </Note>
              )}
            </SidebarGroupContent>
          </SidebarGroup>
        )}
      </SidebarContent>

      <SidebarFooter className="gap-2 p-4">
        {p.error && <ActionError message={p.error} />}
        {p.phase.kind === "failed" && (
          <Item
            variant="outline"
            size="sm"
            className="rounded-lg border-destructive/40"
          >
            <ItemMedia variant="icon" className="text-destructive">
              <CircleAlert />
            </ItemMedia>
            <ItemContent>
              <ItemTitle>The edit failed</ItemTitle>
              <ItemDescription className="line-clamp-4">
                {p.phase.error}
              </ItemDescription>
            </ItemContent>
            <ItemActions>
              <Button
                variant="subtle"
                size="sm"
                disabled={p.busy}
                onClick={p.onTryAgain}
              >
                <RotateCcw /> Try again
              </Button>
            </ItemActions>
          </Item>
        )}
        {p.phase.kind === "cancelled" ? (
          <Item className="rounded-lg" variant="muted" size="sm">
            <ItemMedia variant="icon">
              <Ban />
            </ItemMedia>
            <ItemContent>
              <ItemTitle>Cancelled</ItemTitle>
              <ItemDescription>
                Nothing was sent. You can close this tab.
              </ItemDescription>
            </ItemContent>
          </Item>
        ) : (
          <>
            {editing && missing && (
              <Item className="rounded-lg" variant="muted" size="xs">
                <ItemMedia variant="icon">
                  {p.painted[missing.id] ? <PenLine /> : <Brush />}
                </ItemMedia>
                <ItemContent>
                  <ItemDescription>
                    {p.painted[missing.id]
                      ? `Describe what to paint in region ${missingAt}.`
                      : `Paint region ${missingAt} on the image.`}
                  </ItemDescription>
                </ItemContent>
              </Item>
            )}
            <div className="flex gap-2">
              <Button
                variant="subtle"
                size="lg"
                className="flex-1"
                disabled={!editing || p.busy}
                onClick={p.onCancel}
              >
                Cancel
              </Button>
              <Button
                size="lg"
                className="flex-2"
                disabled={!editing || !!missing || p.busy}
                onClick={p.onGenerate}
              >
                Generate
              </Button>
            </div>
          </>
        )}
      </SidebarFooter>
    </>
  );
}

export function ActionError({ message }: { message: string }) {
  return (
    <Item
      variant="outline"
      size="xs"
      className="rounded-lg border-destructive/40"
    >
      <ItemMedia variant="icon" className="text-destructive">
        <CircleAlert />
      </ItemMedia>
      <ItemContent>
        <ItemDescription className="line-clamp-3">{message}</ItemDescription>
      </ItemContent>
    </Item>
  );
}

function Note({ children }: { children: React.ReactNode }) {
  return (
    <Item variant="muted" size="xs" className="rounded-lg items-start">
      <ItemMedia variant="icon">
        <Info />
      </ItemMedia>
      <ItemContent>
        <ItemDescription className="line-clamp-none">
          {children}
        </ItemDescription>
      </ItemContent>
    </Item>
  );
}

// RegionCard is one region: its colour, whether it is painted, and its
// prompt. The active one, which the brush paints, is outlined in its colour.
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
    <Item
      variant="outline"
      size="sm"
      className={cn(
        "rounded-lg flex-col items-stretch gap-2 bg-background",
        active && "border-(--region) ring-1 ring-(--region)",
      )}
      style={{ "--region": region.color } as React.CSSProperties}
    >
      <div className="flex items-center gap-2">
        <button
          type="button"
          className="flex min-w-0 flex-1 items-center gap-2 text-left disabled:cursor-default"
          aria-pressed={active}
          disabled={disabled}
          onClick={onSelect}
        >
          <span
            aria-hidden
            className="size-3 shrink-0 rounded-sm bg-(--region)"
          />
          <span className="font-heading text-sm font-bold">
            Region {index + 1}
          </span>
          <span className="text-xs text-muted-foreground">
            {painted ? "painted" : "not painted"}
          </span>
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
        rows={3}
        onFocus={onSelect}
        onChange={(e) => onPrompt(e.target.value)}
        className="min-h-0 resize-none rounded-none border-0 bg-transparent p-0 shadow-none focus-visible:ring-0 disabled:bg-transparent dark:bg-transparent dark:disabled:bg-transparent"
      />
    </Item>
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
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={label}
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
