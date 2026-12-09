import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Brush,
  Check,
  ChevronsLeftRight,
  Columns2,
  ImageIcon,
  Pencil,
  RotateCcw,
  Copy,
  Eraser,
  Eye,
  EyeOff,
  Plus,
  Redo2,
  Sparkles,
  Trash2,
  Undo2,
  X,
} from "lucide-react";
import { useEffect, useState } from "react";

import { ModeToggle } from "@/components/mode-toggle";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Comparison,
  ComparisonHandle,
  ComparisonItem,
} from "@/components/ui/comparison";
import { Kbd } from "@/components/ui/kbd";
import { Separator } from "@/components/ui/separator";
import { Slider } from "@/components/ui/slider";
import { Spinner } from "@/components/ui/spinner";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";

import {
  cancelEdit,
  closeSession,
  editAgain,
  fetchImage,
  fetchResult,
  fetchSession,
  fetchStatus,
  type MaskSession,
  submitEdit,
} from "./api";
import { fitToLimits } from "./geometry";
import { MaskStage, useFit } from "./mask-stage";
import {
  loadBase,
  REGION_COLORS,
  RegionLayer,
  renderBase,
  type Tool,
  toPNG,
} from "./painter";

interface Region {
  id: number;
  color: string;
  prompt: string;
  layer: RegionLayer;
}

interface Base {
  canvas: HTMLCanvasElement;
  width: number;
  height: number;
  original: { width: number; height: number };
  scaled: boolean;
}

type Phase =
  | { kind: "editing" }
  | { kind: "running" }
  | { kind: "done"; results: SavedFile[]; focus: number }
  | { kind: "failed"; error: string }
  | { kind: "cancelled" };

// MaskEditor is the page `imagine -i image.png --mask` opens.
export function MaskEditor() {
  const session = useQuery({
    queryKey: ["mask", "session"],
    queryFn: fetchSession,
  });
  const base = useQuery({
    queryKey: ["mask", "base", session.data],
    enabled: !!session.data,
    queryFn: async (): Promise<Base> => {
      const s = session.data!;
      const { bitmap, width, height } = await loadBase(await fetchImage());
      const fit = fitToLimits(width, height, s);
      if (!fit.ok) throw new Error(fit.reason);
      const { canvas, opaque } = renderBase(bitmap, fit.width, fit.height);
      if (!opaque) {
        throw new Error(
          "The image has transparent pixels; a mask edit needs a fully opaque image.",
        );
      }
      return {
        canvas,
        width: fit.width,
        height: fit.height,
        original: { width, height },
        scaled: fit.scaled,
      };
    },
  });

  // Files from earlier rounds; the editor remounts each round, this does not.
  const [history, setHistory] = useState<SavedFile[]>([]);

  // Checking in tells the CLI the tab is still open; it stops waiting for
  // another edit once the page goes quiet.
  useQuery({
    queryKey: ["mask", "heartbeat"],
    queryFn: fetchStatus,
    refetchInterval: 4000,
    enabled: !!session.data,
  });

  if (session.isError || base.isError) {
    return (
      <Shell>
        <Centered>
          <Alert variant="destructive" className="max-w-lg">
            <AlertTitle>The editor could not open</AlertTitle>
            <AlertDescription>
              {(session.error ?? base.error)?.message}
            </AlertDescription>
          </Alert>
        </Centered>
      </Shell>
    );
  }
  if (!session.data || !base.data) {
    return (
      <Shell>
        <Centered>
          <Spinner className="size-6 text-muted-foreground" />
        </Centered>
      </Shell>
    );
  }
  return (
    <Editor
      key={session.data.round}
      session={session.data}
      base={base.data}
      history={history}
      onNextRound={(files) => setHistory((h) => [...files, ...h])}
    />
  );
}

function Editor({
  session,
  base,
  history,
  onNextRound,
}: {
  session: MaskSession;
  base: Base;
  history: SavedFile[];
  onNextRound: (files: SavedFile[]) => void;
}) {
  const [regions, setRegions] = useState<Region[]>(() => [
    makeRegion(1, base, session.prompt),
  ]);
  const [activeId, setActiveId] = useState(1);
  const [tool, setTool] = useState<Tool>("brush");
  const [size, setSize] = useState(() =>
    Math.round(Math.min(base.width, base.height) * 0.05),
  );
  const [showMasks, setShowMasks] = useState(true);
  const [revision, setRevision] = useState(0);
  const [painted, setPainted] = useState<Record<number, boolean>>({});
  const [cancelled, setCancelled] = useState(false);
  const [shown, setShown] = useState(0);
  const [view, setView] = useState<ResultView>("compare");
  const [finished, setFinished] = useState(false);
  const queryClient = useQueryClient();
  // Another round: the CLI swaps in the new image, and the page reloads the
  // session, which remounts the editor on it.
  const again = useMutation({
    mutationFn: async (from: number) => {
      await editAgain(from);
      if (run.data) onNextRound(run.data.results);
      await queryClient.invalidateQueries({ queryKey: ["mask"] });
    },
  });
  const finish = () => void closeSession().then(() => setFinished(true));

  const active = regions.find((r) => r.id === activeId) ?? regions[0];
  const touch = () => {
    setRevision((n) => n + 1);
    setPainted(
      Object.fromEntries(regions.map((r) => [r.id, !r.layer.isEmpty()])),
    );
  };

  // One flow from Generate to the results: send the masks, follow the CLI
  // while it runs the edit, and fetch the saved files.
  const run = useMutation({
    mutationFn: async () => {
      const masks = await Promise.all(
        regions.map(async (r) => ({
          mask: await r.layer.exportMask(),
          prompt: r.prompt.trim(),
        })),
      );
      // Measured now, while the strokes are what was sent.
      const focus = changedAt(regions, base.width);
      await submitEdit(await toPNG(base.canvas), masks);
      for (;;) {
        await new Promise((resolve) => setTimeout(resolve, 1000));
        const st = await fetchStatus();
        if (st.state === "failed")
          throw new Error(st.error ?? "The edit failed.");
        if (st.state !== "done") continue;
        const results = await Promise.all(
          (st.results ?? []).map(async (r) => ({
            name: r.name,
            path: r.path,
            folder: r.folder,
            src: URL.createObjectURL(await fetchResult(r.url)),
          })),
        );
        return { results, focus };
      }
    },
  });

  const phase: Phase = cancelled
    ? { kind: "cancelled" }
    : run.isSuccess
      ? { kind: "done", results: run.data.results, focus: run.data.focus }
      : run.isError
        ? { kind: "failed", error: run.error.message }
        : run.isPending
          ? { kind: "running" }
          : { kind: "editing" };
  const missing = regions.find((r) => !painted[r.id] || !r.prompt.trim());
  const editing = phase.kind === "editing";

  // Brush and eraser keys, brush size and history, as in image editors.
  useEffect(() => {
    if (!editing) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.target instanceof HTMLTextAreaElement) return;
      const mod = e.metaKey || e.ctrlKey;
      if (mod && e.key.toLowerCase() === "z") {
        e.preventDefault();
        if (e.shiftKey) active.layer.redo();
        else active.layer.undo();
        touch();
      } else if (!mod && e.key === "b") setTool("brush");
      else if (!mod && e.key === "e") setTool("eraser");
      else if (!mod && e.key === "[") setSize((s) => Math.max(2, s - 4));
      else if (!mod && e.key === "]") setSize((s) => Math.min(maxBrush, s + 4));
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  const maxBrush = Math.round(Math.max(base.width, base.height) * 0.25);
  const updatePrompt = (id: number, prompt: string) =>
    setRegions((rs) => rs.map((r) => (r.id === id ? { ...r, prompt } : r)));
  const addRegion = () => {
    const r = makeRegion(Math.max(...regions.map((x) => x.id)) + 1, base);
    setRegions((rs) => [...rs, r]);
    setActiveId(r.id);
  };
  const removeRegion = (id: number) => {
    const rest = regions.filter((r) => r.id !== id);
    setRegions(rest);
    if (id === activeId) setActiveId(rest[0].id);
    setRevision((n) => n + 1);
  };

  return (
    <Shell
      meta={
        <>
          <span className="truncate text-sm text-muted-foreground">
            {session.name}
          </span>
          <Badge variant="secondary">{session.model}</Badge>
        </>
      }
    >
      <div className="flex min-h-0 flex-1 flex-col lg:flex-row">
        <section className="relative flex min-h-0 min-w-0 flex-1 bg-muted/40 p-4 lg:p-6">
          {phase.kind === "done" ? (
            <div className="flex size-full min-h-0 min-w-0 flex-col gap-3">
              <ResultToolbar
                view={view}
                onView={setView}
                finished={finished}
                busy={again.isPending}
                onAgain={() => again.mutate(shown)}
                onDone={finish}
              />
              <ResultStage
                view={view}
                focus={phase.focus}
                result={phase.results[shown]}
                original={originalSrc(base.canvas)}
                width={base.width}
                height={base.height}
              />
            </div>
          ) : (
            <MaskStage
              base={base.canvas}
              regions={regions}
              activeId={active.id}
              tool={tool}
              size={size}
              showMasks={showMasks}
              disabled={!editing}
              revision={revision}
              onStrokeEnd={touch}
            />
          )}
          {phase.kind === "running" && (
            <div className="absolute inset-0 flex items-center justify-center bg-background/60 backdrop-blur-sm">
              <div className="flex items-center gap-3 rounded-lg border bg-card px-5 py-3 shadow-sm">
                <Spinner className="size-5" />
                <span className="text-sm">
                  Editing{" "}
                  {regions.length > 1
                    ? `${regions.length} regions, in order`
                    : "the masked area"}
                  …
                </span>
              </div>
            </div>
          )}
        </section>

        <aside className="flex w-full shrink-0 flex-col border-t bg-background lg:w-96 lg:border-t-0 lg:border-l">
          {phase.kind === "done" ? (
            <Results
              results={phase.results}
              regions={regions}
              shown={shown}
              onShow={setShown}
              round={session.round}
              finished={finished}
              history={history}
            />
          ) : (
            <>
              <div className="space-y-4 p-4">
                <div className="flex items-center justify-between gap-2">
                  <ToggleGroup
                    value={[tool]}
                    onValueChange={(v) => v[0] && setTool(v[0] as Tool)}
                    disabled={!editing}
                    aria-label="Tool"
                  >
                    <IconToggle value="brush" label="Brush" shortcut="B">
                      <Brush />
                    </IconToggle>
                    <IconToggle value="eraser" label="Eraser" shortcut="E">
                      <Eraser />
                    </IconToggle>
                  </ToggleGroup>
                  <div className="flex items-center gap-1">
                    <IconButton
                      label="Undo"
                      shortcut="⌘Z"
                      disabled={!editing || !active.layer.canUndo}
                      onClick={() => {
                        active.layer.undo();
                        touch();
                      }}
                    >
                      <Undo2 />
                    </IconButton>
                    <IconButton
                      label="Redo"
                      shortcut="⇧⌘Z"
                      disabled={!editing || !active.layer.canRedo}
                      onClick={() => {
                        active.layer.redo();
                        touch();
                      }}
                    >
                      <Redo2 />
                    </IconButton>
                    <IconButton
                      label={showMasks ? "Hide masks" : "Show masks"}
                      onClick={() => setShowMasks((v) => !v)}
                    >
                      {showMasks ? <Eye /> : <EyeOff />}
                    </IconButton>
                  </div>
                </div>
                <div className="space-y-2">
                  <div className="flex items-center justify-between text-sm">
                    <span id="brush-size">Brush size</span>
                    <span className="text-muted-foreground tabular-nums">
                      {size}px
                    </span>
                  </div>
                  <Slider
                    aria-labelledby="brush-size"
                    min={2}
                    max={maxBrush}
                    value={size}
                    disabled={!editing}
                    onValueChange={(v) => setSize(Array.isArray(v) ? v[0] : v)}
                  />
                </div>
                {base.scaled && (
                  <p className="text-xs text-muted-foreground">
                    The image is {base.original.width}x{base.original.height};
                    the edit runs at {base.width}x{base.height}, the largest a
                    mask edit takes. Upscale the result afterwards with{" "}
                    <code>imagine upscale</code>.
                  </p>
                )}
              </div>

              <Separator />

              <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-4">
                <div className="flex items-center justify-between">
                  <h2 className="text-sm font-medium">Regions</h2>
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={!editing || regions.length >= session.maxRegions}
                    onClick={addRegion}
                  >
                    <Plus /> Add region
                  </Button>
                </div>
                {regions.map((r, i) => (
                  <RegionCard
                    key={r.id}
                    index={i}
                    region={r}
                    active={r.id === active.id}
                    painted={!!painted[r.id]}
                    removable={regions.length > 1}
                    disabled={!editing}
                    onSelect={() => setActiveId(r.id)}
                    onPrompt={(p) => updatePrompt(r.id, p)}
                    onClear={() => {
                      r.layer.clear();
                      touch();
                    }}
                    onRemove={() => removeRegion(r.id)}
                  />
                ))}
                {regions.length > 1 && (
                  <p className="text-xs text-muted-foreground">
                    Google takes one mask per edit, so the regions run one after
                    another, each on the previous result: {regions.length}{" "}
                    calls.
                  </p>
                )}
              </div>

              <Separator />

              <footer className="space-y-3 p-4">
                {phase.kind === "failed" && (
                  <Alert variant="destructive">
                    <AlertTitle>The edit failed</AlertTitle>
                    <AlertDescription className="space-y-3">
                      <p>{phase.error}</p>
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={again.isPending}
                        onClick={() => again.mutate(-1)}
                      >
                        <RotateCcw /> Try again
                      </Button>
                    </AlertDescription>
                  </Alert>
                )}
                {phase.kind === "cancelled" ? (
                  <p className="text-sm text-muted-foreground">
                    Cancelled. Nothing was sent; you can close this tab.
                  </p>
                ) : (
                  <div className="flex items-center justify-end gap-2">
                    <Button
                      variant="ghost"
                      disabled={!editing}
                      onClick={() =>
                        void cancelEdit().then(() => setCancelled(true))
                      }
                    >
                      <X /> Cancel
                    </Button>
                    <Button
                      disabled={!editing || !!missing}
                      onClick={() => run.mutate()}
                    >
                      <Sparkles />
                      Generate
                    </Button>
                  </div>
                )}
                {editing && missing && (
                  <p className="text-right text-xs text-muted-foreground">
                    {painted[missing.id]
                      ? `Describe what to paint in region ${regions.indexOf(missing) + 1}.`
                      : `Paint region ${regions.indexOf(missing) + 1} on the image.`}
                  </p>
                )}
              </footer>
            </>
          )}
        </aside>
      </div>
    </Shell>
  );
}

function makeRegion(id: number, base: Base, prompt = ""): Region {
  return {
    id,
    prompt,
    color: REGION_COLORS[(id - 1) % REGION_COLORS.length],
    layer: new RegionLayer(base.width, base.height),
  };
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
      className={`rounded-lg border p-3 transition-colors ${active ? "border-foreground/30 bg-muted/50" : "hover:bg-muted/30"}`}
    >
      <div className="mb-2 flex items-center gap-2">
        <button
          type="button"
          className="flex flex-1 items-center gap-2 text-left text-sm font-medium"
          aria-pressed={active}
          disabled={disabled}
          onClick={onSelect}
        >
          <span
            aria-hidden
            className="size-3 rounded-full ring-2 ring-background"
            style={{ background: region.color }}
          />
          Region {index + 1}
          {!painted && (
            <span className="font-normal text-muted-foreground">
              · not painted
            </span>
          )}
        </button>
        <IconButton
          label="Clear the mask"
          disabled={disabled || !painted}
          onClick={onClear}
        >
          <Eraser />
        </IconButton>
        {removable && (
          <IconButton label="Remove" disabled={disabled} onClick={onRemove}>
            <Trash2 />
          </IconButton>
        )}
      </div>
      <Textarea
        value={region.prompt}
        placeholder="What to paint here, e.g. a terracotta mug"
        aria-label={`Prompt for region ${index + 1}`}
        disabled={disabled}
        rows={2}
        onFocus={onSelect}
        onChange={(e) => onPrompt(e.target.value)}
      />
    </div>
  );
}

// changedAt is the middle of the painted area across the image, in percent,
// so the before/after divider opens on the change.
function changedAt(regions: Region[], width: number): number {
  let left = width;
  let right = -1;
  for (const r of regions) {
    const span = r.layer.paintedSpan();
    if (!span) continue;
    left = Math.min(left, span.left);
    right = Math.max(right, span.right);
  }
  return right < 0 ? 50 : Math.round(((left + right) / 2 / width) * 100);
}

// originalSrc encodes the base once per canvas, for comparing.
const originals = new WeakMap<HTMLCanvasElement, string>();
function originalSrc(canvas: HTMLCanvasElement): string {
  let src = originals.get(canvas);
  if (!src) {
    src = canvas.toDataURL("image/png");
    originals.set(canvas, src);
  }
  return src;
}

interface SavedFile {
  name: string;
  path: string;
  folder: string;
  src: string;
}

type ResultView = "compare" | "before" | "after";

// ResultToolbar sits on top of the result: how to look at it on the left,
// what to do next on the right.
function ResultToolbar({
  view,
  onView,
  finished,
  busy,
  onAgain,
  onDone,
}: {
  view: ResultView;
  onView: (view: ResultView) => void;
  finished: boolean;
  busy: boolean;
  onAgain: () => void;
  onDone: () => void;
}) {
  return (
    <div className="flex items-center justify-between gap-3 rounded-xl border bg-background/80 p-1.5 shadow-xs backdrop-blur">
      <Tabs value={view} onValueChange={(v) => onView(v as ResultView)}>
        <TabsList>
          <TabsTrigger value="compare">
            <Columns2 /> Compare
          </TabsTrigger>
          <TabsTrigger value="before">
            <ImageIcon /> Before
          </TabsTrigger>
          <TabsTrigger value="after">
            <Sparkles /> After
          </TabsTrigger>
        </TabsList>
      </Tabs>
      {finished ? (
        <span className="pr-2 text-sm text-muted-foreground">
          Finished. You can close this tab.
        </span>
      ) : (
        <div className="flex items-center gap-2">
          <Button variant="ghost" disabled={busy} onClick={onDone}>
            <Check /> Done
          </Button>
          <Button disabled={busy} onClick={onAgain}>
            {busy ? <Spinner /> : <Pencil />} Edit again
          </Button>
        </div>
      )}
    </div>
  );
}

// ResultStage puts the edited image where the editing happened, at the same
// size: side by side under a slider, or either image whole.
function ResultStage({
  view,
  focus,
  result,
  original,
  width,
  height,
}: {
  view: ResultView;
  focus: number; // where the divider starts, in percent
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
  const frame = "rounded-lg shadow-sm ring-1 ring-foreground/10";
  return (
    <div
      ref={boxRef}
      className="flex min-h-0 min-w-0 flex-1 items-center justify-center"
    >
      {view === "compare" ? (
        <Comparison
          className={`aspect-auto ${frame}`}
          style={size}
          defaultValue={focus}
        >
          <ComparisonItem position="start">
            <img
              src={original}
              alt="Original"
              className="size-full object-cover"
            />
            <StageLabel className="left-3">Before</StageLabel>
          </ComparisonItem>
          <ComparisonItem position="end">
            <img
              src={result?.src}
              alt={`Edited: ${result?.name}`}
              className="size-full object-cover"
            />
            <StageLabel className="right-3">After</StageLabel>
          </ComparisonItem>
          {/* White in both themes: the divider sits on a photo, not on the page. */}
          <ComparisonHandle aria-label="Compare the original and the edit">
            <span
              aria-hidden
              className="absolute inset-y-0 left-1/2 w-0.5 -translate-x-1/2 bg-white shadow-[0_0_0_1px_rgb(0_0_0/0.2)]"
            />
            <span
              aria-hidden
              className="relative z-10 flex size-9 items-center justify-center rounded-full bg-white text-neutral-900 shadow-md ring-1 ring-black/10 group-focus-visible/comparison-handle:ring-4 group-focus-visible/comparison-handle:ring-ring/50"
            >
              <ChevronsLeftRight className="size-4" />
            </span>
          </ComparisonHandle>
        </Comparison>
      ) : (
        <img
          src={view === "before" ? original : result?.src}
          alt={view === "before" ? "Original" : `Edited: ${result?.name}`}
          className={`object-cover ${frame}`}
          style={size}
        />
      )}
    </div>
  );
}

function StageLabel({
  className,
  children,
}: {
  className: string;
  children: React.ReactNode;
}) {
  return (
    <span
      className={`absolute top-3 rounded-md bg-background/85 px-2 py-1 text-xs font-medium shadow-sm ring-1 ring-foreground/10 backdrop-blur ${className}`}
    >
      {children}
    </span>
  );
}

function Results({
  results,
  regions,
  shown,
  onShow,
  round,
  finished,
  history,
}: {
  results: SavedFile[];
  regions: Region[];
  shown: number;
  onShow: (i: number) => void;
  round: number;
  finished: boolean;
  history: SavedFile[];
}) {
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto p-4">
      <div className="flex items-start gap-3">
        <span className="mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground">
          <Check className="size-3.5" strokeWidth={2.5} />
        </span>
        <div>
          <h2 className="font-medium">
            {round > 1 ? `Edit ${round} saved` : "Edit saved"}
          </h2>
          {!finished && (
            <p className="text-sm text-muted-foreground">
              Edit again to keep going on this result, or press Done.
            </p>
          )}
        </div>
      </div>

      <section className="space-y-2">
        <h3 className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
          {results.length === 1 ? "File" : "Files"}
        </h3>
        <ul className="space-y-1.5">
          {results.map((r, i) => (
            <li key={r.path}>
              <SavedFileRow
                file={r}
                selected={i === shown}
                selectable={results.length > 1}
                onSelect={() => onShow(i)}
              />
            </li>
          ))}
        </ul>
      </section>

      <section className="space-y-2">
        <h3 className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
          {regions.length === 1 ? "Change" : `Changes, in order`}
        </h3>
        <ol className="space-y-2">
          {regions.map((r) => (
            <li key={r.id} className="flex gap-2.5 text-sm">
              <span
                aria-hidden
                className="mt-1.5 size-2.5 shrink-0 rounded-full"
                style={{ background: r.color }}
              />
              <span className="text-pretty">{r.prompt}</span>
            </li>
          ))}
        </ol>
      </section>

      {history.length > 0 && (
        <section className="space-y-2">
          <h3 className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
            Earlier in this session
          </h3>
          <ul className="space-y-1.5">
            {history.map((f) => (
              <li key={f.path}>
                <SavedFileRow
                  file={f}
                  selected={false}
                  selectable={false}
                  onSelect={() => {}}
                />
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}

function SavedFileRow({
  file,
  selected,
  selectable,
  onSelect,
}: {
  file: SavedFile;
  selected: boolean;
  selectable: boolean;
  onSelect: () => void;
}) {
  const [copied, setCopied] = useState(false);
  return (
    <div
      className={`flex items-center gap-3 rounded-lg border p-2 ${selected && selectable ? "border-foreground/30 bg-muted/50" : ""}`}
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
          className="size-11 shrink-0 rounded-md object-cover ring-1 ring-foreground/10"
        />
        <span className="min-w-0">
          <span className="block truncate text-sm font-medium">
            {file.name}
          </span>
          <span
            className="block truncate text-xs text-muted-foreground [direction:rtl]"
            title={file.path}
          >
            <bdi>{file.folder}</bdi>
          </span>
        </span>
      </button>
      <IconButton
        label={copied ? "Copied" : "Copy the full path"}
        onClick={() =>
          void navigator.clipboard.writeText(file.path).then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 1500);
          })
        }
      >
        {copied ? <Check /> : <Copy />}
      </IconButton>
    </div>
  );
}

function IconButton({
  label,
  shortcut,
  children,
  ...props
}: React.ComponentProps<typeof Button> & { label: string; shortcut?: string }) {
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
      <TooltipContent>
        {label}
        {shortcut && <Kbd>{shortcut}</Kbd>}
      </TooltipContent>
    </Tooltip>
  );
}

function IconToggle({
  value,
  label,
  shortcut,
  children,
}: {
  value: string;
  label: string;
  shortcut: string;
  children: React.ReactNode;
}) {
  return (
    <Tooltip>
      <TooltipTrigger
        render={<ToggleGroupItem value={value} aria-label={label} />}
      >
        {children}
      </TooltipTrigger>
      <TooltipContent>
        {label} <Kbd>{shortcut}</Kbd>
      </TooltipContent>
    </Tooltip>
  );
}

function Shell({
  meta,
  children,
}: {
  meta?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    <div className="flex h-svh flex-col">
      <header className="flex items-center gap-3 border-b px-4 py-3">
        <span className="font-heading font-semibold">imagine</span>
        <span className="text-muted-foreground">·</span>
        <span className="text-sm">Mask editor</span>
        <div className="ml-2 flex min-w-0 flex-1 items-center gap-2">
          {meta}
        </div>
        <ModeToggle />
      </header>
      {children}
    </div>
  );
}

function Centered({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex flex-1 items-center justify-center p-6">
      {children}
    </div>
  );
}
