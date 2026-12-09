import { useQuery, useQueryClient } from "@tanstack/react-query";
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
  fetchImage,
  fetchSession,
  fetchStatus,
  leaveSession,
  type MaskSession,
  type MaskStatus,
} from "./api";
import { EditTools } from "./edit-tools";
import { EditorBrand, EditorHeader, SessionChips } from "./editor-header";
import { fitToLimits } from "./geometry";
import { MaskStage } from "./mask-stage";
import { ObjectURLs } from "./object-urls";
import { loadBase, renderBase, toPNG } from "./painter";
import { RegionsPanel } from "./regions-panel";
import { ResultPanel } from "./result-panel";
import { ResultStage, ViewTabs } from "./result-stage";
import type { Base, ResultView, SavedFile } from "./types";
import { useMaskSession } from "./use-mask-session";
import { useRegions, useShortcuts } from "./use-regions";

// What the page loads once per round. Nothing here changes behind the
// page's back, so none of it refetches on focus: after Done the server is
// gone, and a refetch would only turn the result into an error.
const once = { staleTime: Infinity, refetchOnWindowFocus: false } as const;

// MaskEditor is the page `imagine -i image.png --mask` opens. It loads each
// round (the session, its image, where it stands) and owns what outlives a
// round: the files of earlier rounds and every object URL.
export function MaskEditor() {
  const queryClient = useQueryClient();
  const [urls] = useState(() => new ObjectURLs());

  const session = useQuery({
    queryKey: ["mask", "session"],
    queryFn: fetchSession,
    ...once,
  });
  const round = session.data?.round;
  const base = useQuery({
    queryKey: ["mask", "base", round],
    enabled: !!session.data,
    ...once,
    queryFn: async (): Promise<Base> => {
      const s = session.data!;
      const { bitmap, width, height } = await loadBase(await fetchImage());
      try {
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
          src: urls.create(await toPNG(canvas)),
          width: fit.width,
          height: fit.height,
          unscaled: { width, height },
          scaled: fit.scaled,
        };
      } finally {
        bitmap.close();
      }
    },
  });
  // Where the round stands: a reloaded page picks up a run in flight, or
  // its result, instead of starting over.
  const initial = useQuery({
    queryKey: ["mask", "status", round],
    queryFn: fetchStatus,
    enabled: !!session.data,
    ...once,
  });

  // Files from earlier rounds; the editor remounts each round, this does not.
  const [history, setHistory] = useState<SavedFile[]>([]);

  // A round's base image goes with the round.
  const baseSrc = base.data?.src;
  useEffect(
    () => () => {
      if (baseSrc) urls.revoke(baseSrc);
    },
    [baseSrc, urls],
  );
  // The rest, and the queries, go with the page, so a remount loads afresh
  // instead of reading revoked URLs from the cache.
  useEffect(
    () => () => {
      queryClient.removeQueries({ queryKey: ["mask"] });
      urls.revokeAll();
    },
    [queryClient, urls],
  );

  // Unloading says so, so the CLI stops waiting for a closed tab at once;
  // a reload checks in again straight away and carries on.
  useEffect(() => {
    window.addEventListener("pagehide", leaveSession);
    return () => window.removeEventListener("pagehide", leaveSession);
  }, []);

  const error = session.error ?? base.error ?? initial.error;
  if (error) {
    return (
      <Page>
        <div className="bg-stage flex flex-1 items-center justify-center p-6">
          <Item variant="outline" className="max-w-md rounded-lg bg-background">
            <ItemMedia variant="icon" className="text-destructive">
              <CircleAlert />
            </ItemMedia>
            <ItemContent>
              <ItemTitle>The editor could not open</ItemTitle>
              <ItemDescription className="line-clamp-none">
                {error.message}
              </ItemDescription>
            </ItemContent>
          </Item>
        </div>
      </Page>
    );
  }
  if (!session.data || !base.data || !initial.data) {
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
      initial={initial.data}
      history={history}
      urls={urls}
      onNextRound={(files) => setHistory((h) => [...files, ...h])}
    />
  );
}

// Editor is one round: paint the regions, run the edit, see the result.
function Editor({
  session,
  base,
  initial,
  history,
  urls,
  onNextRound,
}: {
  session: MaskSession;
  base: Base;
  initial: MaskStatus;
  history: SavedFile[];
  urls: ObjectURLs;
  onNextRound: (files: SavedFile[]) => void;
}) {
  // A reloaded page knows the prompts it sent, not the strokes.
  const r = useRegions(
    base,
    initial.prompts?.length ? initial.prompts : [session.prompt],
  );
  const s = useMaskSession({
    round: session.round,
    base,
    regions: r.regions,
    initial,
    urls,
    onNextRound,
  });
  const editing = s.phase.kind === "editing";
  useShortcuts(r, editing);
  const [shown, setShown] = useState(0);
  const [view, setView] = useState<ResultView>("compare");

  const ready = s.phase.kind === "ready" ? s.phase : null;

  return (
    <Page
      sidebar={
        ready ? (
          <ResultPanel
            round={session.round}
            results={ready.results}
            seconds={ready.seconds}
            regions={r.regions}
            history={history}
            shown={shown}
            onShow={setShown}
            closed={s.closed}
            busy={s.busy}
            error={s.actionError}
            onEdit={(index) => s.startRound({ from: "result", index })}
            onEditOriginal={() => s.startRound({ from: "original" })}
            onClose={s.close}
          />
        ) : (
          <RegionsPanel
            base={base}
            regions={r.regions}
            activeId={r.active.id}
            painted={r.painted}
            missing={r.missing}
            maxRegions={session.maxRegions}
            phase={s.phase}
            busy={s.busy}
            error={s.actionError}
            onSelect={r.select}
            onPrompt={r.setPrompt}
            onClear={r.clear}
            onRemove={r.remove}
            onAdd={r.add}
            onCancel={s.cancel}
            onGenerate={s.generate}
            onTryAgain={s.tryAgain}
          />
        )
      }
      chips={
        <SessionChips
          modelName={session.modelName}
          provider={session.provider}
          file={`${session.name} · ${base.unscaled.width} × ${base.unscaled.height}`}
        />
      }
    >
      <section className="bg-stage relative flex min-h-0 min-w-0 flex-1 flex-col p-6 pb-24">
        {ready ? (
          <ResultStage
            view={view}
            focus={ready.focus}
            result={ready.results[shown]}
            before={base.src}
            width={base.width}
            height={base.height}
          />
        ) : (
          <MaskStage
            base={base.canvas}
            regions={r.regions}
            activeId={r.active.id}
            tool={r.tool}
            size={r.size}
            showMasks={r.showMasks}
            disabled={!editing}
            revision={r.revision}
            onStrokeEnd={r.strokeEnded}
          />
        )}
        <div className="no-scrollbar absolute bottom-6 left-1/2 max-w-[calc(100%-2rem)] -translate-x-1/2 overflow-x-auto p-0.5">
          {ready ? (
            <ViewTabs view={view} onView={setView} />
          ) : (
            <EditTools
              tool={r.tool}
              onTool={r.setTool}
              size={r.size}
              maxSize={r.maxSize}
              onSize={r.resize}
              canUndo={r.history.undo}
              canRedo={r.history.redo}
              onUndo={r.undo}
              onRedo={r.redo}
              showMasks={r.showMasks}
              onShowMasks={r.setShowMasks}
              disabled={!editing}
            />
          )}
        </div>
        {s.phase.kind === "running" && (
          <div className="bg-stage/60 absolute inset-0 flex items-center justify-center backdrop-blur-sm">
            <StatusPill tone="working">
              {r.regions.length > 1
                ? `Editing ${r.regions.length} regions, in order…`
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
