import { Check, CircleCheck, Copy, Pencil, RotateCcw } from "lucide-react";
import { useState } from "react";

import { Button } from "@/components/brand/button";
import {
  Item,
  ItemContent,
  ItemDescription,
  ItemFooter,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import {
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
} from "@/components/ui/sidebar";
import { cn } from "@/lib/utils";

import { ActionError } from "./regions-panel";
import type { Region, SavedFile } from "./types";

interface ResultPanelProps {
  round: number;
  results: SavedFile[];
  seconds?: number;
  regions: Region[];
  history: SavedFile[];
  shown: number;
  onShow: (i: number) => void;
  finished: boolean;
  busy: boolean;
  error?: string; // an Edit or Done that failed
  onEdit: (i: number) => void;
  onEditOriginal: () => void;
  onDone: () => void;
}

// ResultPanel is the sidebar once an edit is saved: the outcome, each saved
// file with its path to copy or to edit further, what changed, and earlier
// rounds; then start over on the original, or finish.
export function ResultPanel(p: ResultPanelProps) {
  const changed =
    p.regions.length === 1 ? "1 region" : `${p.regions.length} regions`;
  const many = p.results.length > 1;
  return (
    <>
      <SidebarContent className="px-2">
        <SidebarGroup>
          <SidebarGroupContent>
            <Item className="rounded-lg" variant="muted" size="sm">
              <ItemMedia variant="icon" className="text-signal">
                <CircleCheck />
              </ItemMedia>
              <ItemContent>
                <ItemTitle className="font-heading font-bold">
                  {p.round > 1 ? `Edit ${p.round} ready` : "Edit ready"}
                </ItemTitle>
                <ItemDescription>
                  {changed} changed
                  {p.seconds !== undefined && ` in ${p.seconds} s`}
                </ItemDescription>
              </ItemContent>
            </Item>
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarGroup>
          <SidebarGroupLabel>
            {many ? "Saved files" : "Saved file"}
          </SidebarGroupLabel>
          <SidebarGroupContent className="flex flex-col gap-2">
            {p.results.map((f, i) => (
              <FileCard
                key={f.path}
                file={f}
                selected={many && i === p.shown}
                onSelect={many ? () => p.onShow(i) : undefined}
                busy={p.busy || p.finished}
                onEdit={() => p.onEdit(i)}
              />
            ))}
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarGroup>
          <SidebarGroupLabel>
            {p.regions.length === 1 ? "Change" : "Changes, in order"}
          </SidebarGroupLabel>
          <SidebarGroupContent className="flex flex-col gap-1">
            {p.regions.map((r) => (
              <Item key={r.id} size="xs" className="rounded-lg items-start">
                <ItemMedia>
                  <span
                    aria-hidden
                    className="size-3 rounded-sm"
                    style={{ background: r.color }}
                  />
                </ItemMedia>
                <ItemContent>
                  <ItemDescription className="line-clamp-none text-foreground">
                    {r.prompt}
                  </ItemDescription>
                </ItemContent>
              </Item>
            ))}
          </SidebarGroupContent>
        </SidebarGroup>

        {p.history.length > 0 && (
          <SidebarGroup>
            <SidebarGroupLabel>Earlier in this session</SidebarGroupLabel>
            <SidebarGroupContent className="flex flex-col gap-1">
              {p.history.map((f) => (
                <Item key={f.path} size="xs">
                  <ItemMedia variant="image">
                    <img src={f.src} alt="" />
                  </ItemMedia>
                  <ItemContent className="min-w-0">
                    <ItemTitle className="block w-full truncate" title={f.path}>
                      {f.name}
                    </ItemTitle>
                  </ItemContent>
                  <CopyPath path={f.path} size="xs" variant="ghost" />
                </Item>
              ))}
            </SidebarGroupContent>
          </SidebarGroup>
        )}
      </SidebarContent>

      <SidebarFooter className="gap-2 p-4">
        {p.error && <ActionError message={p.error} />}
        {p.finished ? (
          <Item className="rounded-lg" variant="muted" size="sm">
            <ItemMedia variant="icon" className="text-signal">
              <CircleCheck />
            </ItemMedia>
            <ItemContent>
              <ItemTitle>Finished</ItemTitle>
              <ItemDescription>You can close this tab.</ItemDescription>
            </ItemContent>
          </Item>
        ) : (
          <div className="flex gap-2">
            <Button
              variant="subtle"
              size="lg"
              className="flex-2"
              disabled={p.busy}
              onClick={p.onEditOriginal}
            >
              <RotateCcw /> Edit the original
            </Button>
            <Button
              variant="neutral"
              size="lg"
              className="flex-1"
              disabled={p.busy}
              onClick={p.onDone}
            >
              Done
            </Button>
          </div>
        )}
      </SidebarFooter>
    </>
  );
}

// FileCard is one saved file: what and where it is, then its two actions.
function FileCard({
  file,
  selected,
  onSelect,
  busy,
  onEdit,
}: {
  file: SavedFile;
  selected: boolean;
  onSelect?: () => void;
  busy: boolean;
  onEdit: () => void;
}) {
  return (
    <Item
      variant="outline"
      size="sm"
      className={cn(
        "rounded-lg",
        selected && "border-signal ring-1 ring-signal",
      )}
    >
      <button
        type="button"
        aria-label={`Show ${file.name}`}
        aria-pressed={onSelect ? selected : undefined}
        disabled={!onSelect}
        onClick={onSelect}
        className="flex min-w-0 flex-1 items-center gap-3 text-left disabled:cursor-default"
      >
        <ItemMedia variant="image">
          <img src={file.src} alt="" />
        </ItemMedia>
        <ItemContent className="min-w-0">
          <ItemTitle className="block w-full truncate" title={file.path}>
            {file.name}
          </ItemTitle>
          {/* Truncated from the left, so the end of the folder stays. */}
          <ItemDescription
            className="truncate font-mono text-xs [direction:rtl]"
            title={file.folder}
          >
            <bdi>{file.folder}</bdi>
          </ItemDescription>
        </ItemContent>
      </button>
      <ItemFooter className="gap-2">
        <CopyPath path={file.path} className="flex-1" />
        <Button size="sm" className="flex-1" disabled={busy} onClick={onEdit}>
          <Pencil /> Edit
        </Button>
      </ItemFooter>
    </Item>
  );
}

function CopyPath({
  path,
  size = "sm",
  variant = "subtle",
  className,
}: {
  path: string;
  size?: "sm" | "xs";
  variant?: "subtle" | "ghost";
  className?: string;
}) {
  const [copied, setCopied] = useState(false);
  return (
    <Button
      variant={variant}
      size={size}
      className={className}
      onClick={() =>
        void navigator.clipboard.writeText(path).then(() => {
          setCopied(true);
          setTimeout(() => setCopied(false), 1500);
        })
      }
    >
      {copied ? <Check /> : <Copy />}
      {copied ? "Copied" : "Copy path"}
    </Button>
  );
}
