import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CircleAlert } from "lucide-react";
import { useEffect, useState } from "react";

import { Mark } from "@/components/brand/mark";
import { StatusPill } from "@/components/brand/status";
import {
  Item,
  ItemContent,
  ItemDescription,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import {
  Sidebar,
  SidebarInset,
  SidebarProvider,
} from "@/components/ui/sidebar";
import { TooltipProvider } from "@/components/ui/tooltip";

import {
  cancelEdit,
  closeSession,
  fetchImage,
  fetchResult,
  fetchSession,
  fetchStatus,
  type MaskSession,
  type RoundSource,
  startRound,
  submitEdit,
} from "./api";
import { EditTools } from "./edit-tools";
import { EditorBrand, EditorHeader, SessionChips } from "./editor-header";
import { fitToLimits } from "./geometry";
import { MaskStage } from "./mask-stage";
import {
  loadBase,
  REGION_TONES,
  RegionLayer,
  renderBase,
  type Tool,
  toPNG,
} from "./painter";
import { RegionsPanel } from "./regions-panel";
import { ResultPanel } from "./result-panel";
import { ResultStage, ViewTabs } from "./result-stage";
import type {
  Base,
  Phase,
  Region,
  ResultView,
  RunResult,
  SavedFile,
} from "./types";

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
      <Page>
        <div className="bg-stage flex flex-1 items-center justify-center p-6">
          <Item variant="outline" className="rounded-lg max-w-md bg-background">
            <ItemMedia variant="icon" className="text-destructive">
              <CircleAlert />
            </ItemMedia>
            <ItemContent>
              <ItemTitle>The editor could not open</ItemTitle>
              <ItemDescription className="line-clamp-none">
                {(session.error ?? base.error)?.message}
              </ItemDescription>
            </ItemContent>
          </Item>
        </div>
      </Page>
    );
  }
  if (!session.data || !base.data) {
    return (
      <Page>
        <div className="bg-stage flex flex-1 items-center justify-center">
          <Mark spinning className="text-signal size-10" />
        </div>
      </Page>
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
  // Layers are mutable canvases React can't see into, so what the history
  // buttons need is copied into state whenever a layer changes.
  const [can, setCan] = useState({ undo: false, redo: false });
  const [cancelled, setCancelled] = useState(false);
  const [shown, setShown] = useState(0);
  const [view, setView] = useState<ResultView>("compare");
  const [finished, setFinished] = useState(false);
  const queryClient = useQueryClient();

  const active = regions.find((r) => r.id === activeId) ?? regions[0];
  const maxBrush = Math.round(Math.max(base.width, base.height) * 0.25);
  const touch = (layer = active.layer) => {
    setRevision((n) => n + 1);
    setPainted(
      Object.fromEntries(regions.map((r) => [r.id, !r.layer.isEmpty()])),
    );
    setCan({ undo: layer.canUndo, redo: layer.canRedo });
  };
  const select = (id: number) => {
    setActiveId(id);
    const layer = regions.find((r) => r.id === id)?.layer;
    if (layer) setCan({ undo: layer.canUndo, redo: layer.canRedo });
  };

  // One flow from Generate to the results: send the masks, follow the CLI
  // while it runs the edit, and fetch the saved files.
  const run = useMutation({
    mutationFn: async (): Promise<RunResult> => {
      const started = performance.now();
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
        if (st.state === "failed") {
          throw new Error(st.error ?? "The edit failed.");
        }
        if (st.state !== "done") continue;
        const results = await Promise.all(
          (st.results ?? []).map(async (r) => ({
            name: r.name,
            path: r.path,
            folder: r.folder,
            src: URL.createObjectURL(await fetchResult(r.url)),
          })),
        );
        const seconds = Math.round((performance.now() - started) / 1000);
        return { results, focus, seconds };
      }
    },
  });

  // Another round: the CLI swaps in the new image, and the page reloads the
  // session, which remounts the editor on it.
  const again = useMutation({
    mutationFn: async (source: RoundSource) => {
      await startRound(source);
      if (run.data) onNextRound(run.data.results);
      await queryClient.invalidateQueries({ queryKey: ["mask"] });
    },
  });

  const phase: Phase = cancelled
    ? { kind: "cancelled" }
    : run.isSuccess
      ? { kind: "done", ...run.data }
      : run.isError
        ? { kind: "failed", error: run.error.message }
        : run.isPending
          ? { kind: "running" }
          : { kind: "editing" };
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

  const addRegion = () => {
    const r = makeRegion(Math.max(...regions.map((x) => x.id)) + 1, base);
    setRegions((rs) => [...rs, r]);
    setActiveId(r.id);
    setCan({ undo: false, redo: false });
  };
  const removeRegion = (id: number) => {
    const rest = regions.filter((r) => r.id !== id);
    setRegions(rest);
    if (id === activeId) select(rest[0].id);
    setRevision((n) => n + 1);
  };

  const stage =
    phase.kind === "done" ? (
      <ResultStage
        view={view}
        focus={phase.focus}
        result={phase.results[shown]}
        original={originalSrc(base.canvas)}
        width={base.width}
        height={base.height}
      />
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
        onStrokeEnd={() => touch()}
      />
    );

  const toolbar =
    phase.kind === "done" ? (
      <ViewTabs view={view} onView={setView} />
    ) : (
      <EditTools
        tool={tool}
        onTool={setTool}
        size={size}
        maxSize={maxBrush}
        onSize={setSize}
        canUndo={can.undo}
        canRedo={can.redo}
        onUndo={() => {
          active.layer.undo();
          touch();
        }}
        onRedo={() => {
          active.layer.redo();
          touch();
        }}
        showMasks={showMasks}
        onShowMasks={setShowMasks}
        disabled={!editing}
      />
    );

  const sidebar =
    phase.kind === "done" ? (
      <ResultPanel
        round={session.round}
        results={phase.results}
        seconds={phase.seconds}
        regions={regions}
        history={history}
        shown={shown}
        onShow={setShown}
        finished={finished}
        busy={again.isPending}
        onEdit={(index) => again.mutate({ from: "result", index })}
        onEditOriginal={() => again.mutate({ from: "original" })}
        onDone={() => void closeSession().then(() => setFinished(true))}
      />
    ) : (
      <RegionsPanel
        base={base}
        regions={regions}
        activeId={active.id}
        painted={painted}
        maxRegions={session.maxRegions}
        phase={phase}
        busy={again.isPending}
        onSelect={select}
        onPrompt={(id, prompt) =>
          setRegions((rs) =>
            rs.map((r) => (r.id === id ? { ...r, prompt } : r)),
          )
        }
        onClear={(r) => {
          r.layer.clear();
          touch(r.layer);
        }}
        onRemove={removeRegion}
        onAdd={addRegion}
        onCancel={() => void cancelEdit().then(() => setCancelled(true))}
        onGenerate={() => run.mutate()}
        onTryAgain={() => again.mutate({ from: "same" })}
      />
    );

  return (
    <Page
      sidebar={sidebar}
      chips={
        <SessionChips
          modelName={session.modelName}
          provider={session.provider}
          file={`${session.name} · ${base.original.width} × ${base.original.height}`}
        />
      }
    >
      <section className="bg-stage relative flex min-h-0 min-w-0 flex-1 flex-col p-6 pb-24">
        {stage}
        <div className="absolute bottom-6 left-1/2 -translate-x-1/2">
          {toolbar}
        </div>
        {phase.kind === "running" && (
          <div className="bg-stage/60 absolute inset-0 flex items-center justify-center backdrop-blur-sm">
            <StatusPill tone="working">
              {regions.length > 1
                ? `Editing ${regions.length} regions, in order…`
                : "Editing the masked area…"}
            </StatusPill>
          </div>
        )}
      </section>
    </Page>
  );
}

// Page is the editor's frame: the sidebar on the left, the stage beside it.
// The tooltip provider sits here, not in the root: the editor is the only
// page with tooltips, and this keeps their code out of the entry chunk.
function Page({
  sidebar,
  chips,
  children,
}: {
  sidebar?: React.ReactNode;
  chips?: React.ReactNode;
  children: React.ReactNode;
}) {
  return (
    <TooltipProvider>
      <SidebarProvider
        className="h-svh"
        style={{ "--sidebar-width": "22rem" } as React.CSSProperties}
      >
        <Sidebar>
          <EditorBrand />
          {sidebar}
        </Sidebar>
        <SidebarInset className="min-h-0 min-w-0">
          <EditorHeader>{chips}</EditorHeader>
          {children}
        </SidebarInset>
      </SidebarProvider>
    </TooltipProvider>
  );
}

function makeRegion(id: number, base: Base, prompt = ""): Region {
  const tone = REGION_TONES[(id - 1) % REGION_TONES.length];
  return {
    id,
    prompt,
    color: tone.color,
    ink: tone.ink,
    layer: new RegionLayer(base.width, base.height),
  };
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
