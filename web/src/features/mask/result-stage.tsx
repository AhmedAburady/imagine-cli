import { ArrowLeftRight, Columns2, ImageIcon, Sparkles } from "lucide-react";

import {
  ToolPill,
  toolItem,
  toolItemActive,
} from "@/components/brand/tool-pill";
import {
  Comparison,
  ComparisonHandle,
  ComparisonItem,
} from "@/components/ui/comparison";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { cn } from "@/lib/utils";

import { useFit } from "./mask-stage";
import type { ResultView, SavedFile } from "./types";

// ResultStage puts the edited image where the editing happened, at the same
// size: split under a before/after slider, or either image whole.
export function ResultStage({
  view,
  focus,
  result,
  original,
  width,
  height,
}: {
  view: ResultView;
  focus: number;
  result?: SavedFile;
  original: string;
  width: number;
  height: number;
}) {
  const [boxRef, fit] = useFit(width, height);
  const size = {
    width: fit?.width,
    height: fit?.height,
    visibility: fit ? ("visible" as const) : ("hidden" as const),
  };
  const frame = "rounded-[20px] shadow-sm";
  return (
    <div
      ref={boxRef}
      className="flex min-h-0 min-w-0 flex-1 items-center justify-center"
    >
      {view === "compare" ? (
        <Comparison
          className={cn("aspect-auto", frame)}
          style={size}
          defaultValue={focus}
        >
          <ComparisonItem position="start">
            <img
              src={original}
              alt="Original"
              className="size-full object-cover"
            />
            <Label className="bg-ink left-4 text-white">Before</Label>
          </ComparisonItem>
          <ComparisonItem position="end">
            <img
              src={result?.src}
              alt={`Edited: ${result?.name}`}
              className="size-full object-cover"
            />
            <Label className="bg-lime text-ink right-4">After</Label>
          </ComparisonItem>
          {/* White in both themes: the divider sits on a photo, not on the page. */}
          <ComparisonHandle aria-label="Compare the original and the edit">
            <span
              aria-hidden
              className="absolute inset-y-0 left-1/2 w-2 -translate-x-1/2 bg-white"
            />
            <span
              aria-hidden
              className="text-ink relative z-10 flex size-12 items-center justify-center rounded-full bg-white shadow-md group-focus-visible/comparison-handle:ring-4 group-focus-visible/comparison-handle:ring-ring/60"
            >
              <ArrowLeftRight className="size-5" strokeWidth={2.5} />
            </span>
          </ComparisonHandle>
        </Comparison>
      ) : (
        <img
          src={view === "before" ? original : result?.src}
          alt={view === "before" ? "Original" : `Edited: ${result?.name}`}
          className={cn("object-cover", frame)}
          style={size}
        />
      )}
    </div>
  );
}

function Label({
  className,
  children,
}: {
  className: string;
  children: React.ReactNode;
}) {
  return (
    <span
      className={cn(
        "absolute top-4 rounded-full px-3 py-1.5 font-heading text-[13px] leading-4 font-bold",
        className,
      )}
    >
      {children}
    </span>
  );
}

// ViewTabs is the floating pill under the result: how to look at it.
export function ViewTabs({
  view,
  onView,
}: {
  view: ResultView;
  onView: (view: ResultView) => void;
}) {
  const item = cn(toolItem, toolItemActive, "flex-none gap-1.5 [&_svg]:size-4");
  return (
    <ToolPill>
      <Tabs value={view} onValueChange={(v) => onView(v as ResultView)}>
        <TabsList className="h-auto gap-1 rounded-none bg-transparent p-0">
          <TabsTrigger value="compare" className={item}>
            <Columns2 /> Compare
          </TabsTrigger>
          <TabsTrigger value="before" className={item}>
            <ImageIcon /> Before
          </TabsTrigger>
          <TabsTrigger value="after" className={item}>
            <Sparkles /> After
          </TabsTrigger>
        </TabsList>
      </Tabs>
    </ToolPill>
  );
}
