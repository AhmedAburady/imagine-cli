import { ArrowLeftRight } from "lucide-react";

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

import { BlobImage } from "./blob-image";
import type { ResultView, SavedFile } from "./types";
import { stageFrame, useFit } from "./use-fit";

// ResultStage puts the edited image where the editing happened, at the same
// size: split under a before/after slider, or either image whole. before is
// the image the round edited.
export function ResultStage({
  view,
  focus,
  result,
  before,
  width,
  height,
}: {
  view: ResultView;
  focus: number;
  result?: SavedFile;
  before: Blob;
  width: number;
  height: number;
}) {
  const { boxRef, style } = useFit(width, height);
  return (
    <div
      ref={boxRef}
      className="flex min-h-0 min-w-0 flex-1 items-center justify-center"
    >
      {view === "compare" ? (
        <Comparison
          className={cn("aspect-auto", stageFrame)}
          style={style}
          defaultValue={focus}
        >
          <ComparisonItem position="start">
            <BlobImage
              blob={before}
              alt="Before the edit"
              className="size-full object-cover"
            />
            <Label className="bg-ink left-4 text-white">Before</Label>
          </ComparisonItem>
          <ComparisonItem position="end">
            <BlobImage
              blob={result?.blob}
              alt={`Edited: ${result?.name}`}
              className="size-full object-cover"
            />
            <Label className="bg-lime text-ink right-4">After</Label>
          </ComparisonItem>
          {/* White in both themes: the divider sits on a photo, not on the page. */}
          <ComparisonHandle aria-label="Compare before and after the edit">
            <span
              aria-hidden
              className="absolute inset-y-0 left-1/2 w-2 -translate-x-1/2 bg-white"
            />
            <span
              aria-hidden
              className="text-ink relative z-10 flex size-12 items-center justify-center rounded-full bg-white group-focus-visible/comparison-handle:ring-4 group-focus-visible/comparison-handle:ring-ring/60"
            >
              <ArrowLeftRight className="size-5" strokeWidth={2.5} />
            </span>
          </ComparisonHandle>
        </Comparison>
      ) : (
        <BlobImage
          blob={view === "before" ? before : result?.blob}
          alt={
            view === "before" ? "Before the edit" : `Edited: ${result?.name}`
          }
          className={cn("object-cover", stageFrame)}
          style={style}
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
        "absolute top-4 rounded-full px-3 py-1 font-heading text-xs font-bold",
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
  const item = cn(toolItem, toolItemActive, "flex-none");
  return (
    <ToolPill>
      <Tabs value={view} onValueChange={(v) => onView(v as ResultView)}>
        <TabsList className="h-auto gap-1 rounded-none bg-transparent p-0">
          <TabsTrigger value="compare" className={item}>
            Compare
          </TabsTrigger>
          <TabsTrigger value="before" className={item}>
            Before
          </TabsTrigger>
          <TabsTrigger value="after" className={item}>
            After
          </TabsTrigger>
        </TabsList>
      </Tabs>
    </ToolPill>
  );
}
