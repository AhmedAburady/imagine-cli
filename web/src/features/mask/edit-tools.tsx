import { Eye, EyeOff } from "lucide-react";

import {
  ToolDivider,
  ToolPill,
  toolItem,
  toolItemActive,
} from "@/components/brand/tool-pill";
import { Kbd } from "@/components/ui/kbd";
import { Slider } from "@/components/ui/slider";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";

import type { Tool } from "./painter";

interface EditToolsProps {
  tool: Tool;
  onTool: (tool: Tool) => void;
  size: number;
  maxSize: number;
  onSize: (size: number) => void;
  canUndo: boolean;
  canRedo: boolean;
  onUndo: () => void;
  onRedo: () => void;
  showMasks: boolean;
  onShowMasks: (show: boolean) => void;
  disabled: boolean;
}

// EditTools is the floating pill under the image while painting: brush or
// eraser, history, brush size and mask visibility.
export function EditTools(p: EditToolsProps) {
  const key =
    "h-5 min-w-5 rounded-sm bg-raised-key px-1 font-mono text-xs text-current max-sm:hidden group-aria-pressed:bg-white/20";
  return (
    <ToolPill data-brand="tool-pill">
      <ToggleGroup
        value={[p.tool]}
        onValueChange={(v) => v[0] && p.onTool(v[0] as Tool)}
        disabled={p.disabled}
        aria-label="Tool"
        className="gap-1"
      >
        <ToggleGroupItem
          value="brush"
          className={cn("group", toolItem, toolItemActive)}
        >
          Brush <Kbd className={key}>B</Kbd>
        </ToggleGroupItem>
        <ToggleGroupItem
          value="eraser"
          className={cn("group", toolItem, toolItemActive)}
        >
          Eraser <Kbd className={key}>E</Kbd>
        </ToggleGroupItem>
      </ToggleGroup>
      <ToolDivider />
      <ToolButton
        label="Undo"
        shortcut="⌘Z"
        disabled={p.disabled || !p.canUndo}
        onClick={p.onUndo}
      >
        Undo
      </ToolButton>
      <ToolButton
        label="Redo"
        shortcut="⇧⌘Z"
        disabled={p.disabled || !p.canRedo}
        onClick={p.onRedo}
      >
        Redo
      </ToolButton>
      <ToolDivider />
      <div className="flex items-center gap-2 px-3">
        <span id="brush-size" className="font-mono text-xs">
          size
        </span>
        {/* The Slider fills its parent (data-horizontal:w-full). */}
        <div className="w-28">
          <Slider
            aria-labelledby="brush-size"
            min={2}
            max={p.maxSize}
            value={[p.size]}
            disabled={p.disabled}
            onValueChange={(v) => p.onSize(Array.isArray(v) ? v[0] : v)}
          />
        </div>
      </div>
      <ToolDivider />
      <ToolButton
        label={p.showMasks ? "Hide masks" : "Show masks"}
        onClick={() => p.onShowMasks(!p.showMasks)}
        className="px-2.5"
      >
        {p.showMasks ? (
          <Eye className="size-4" />
        ) : (
          <EyeOff className="size-4" />
        )}
      </ToolButton>
    </ToolPill>
  );
}

function ToolButton({
  label,
  shortcut,
  className,
  children,
  ...props
}: React.ComponentProps<"button"> & { label: string; shortcut?: string }) {
  return (
    <Tooltip>
      <TooltipTrigger
        render={
          <button
            type="button"
            aria-label={label}
            className={cn(toolItem, "inline-flex items-center", className)}
            {...props}
          />
        }
      >
        {children}
      </TooltipTrigger>
      <TooltipContent>
        {label}
        {shortcut && <Kbd>{shortcut}</Kbd>}
      </TooltipContent>
    </Tooltip>
  );
}
