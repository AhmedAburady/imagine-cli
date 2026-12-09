import { useEffect, useEffectEvent, useState } from "react";

import { MIN_BRUSH, REGION_TONES, RegionLayer, type Tool } from "./painter";
import type { Base, Region } from "./types";

// useRegions is the painting side of the editor: the regions and their
// layers, which one the brush paints, the brush itself, and what the
// toolbar shows of them. Layers are mutable canvases React can't see into,
// so what the page shows of them (painted or not, undo and redo) is copied
// into state in one place, sync, whenever one changes.
export function useRegions(base: Base, prompts: string[]) {
  const [regions, setRegions] = useState<Region[]>(() =>
    (prompts.length ? prompts : [""]).map((p, i) => makeRegion(i + 1, base, p)),
  );
  const [activeId, setActiveId] = useState(1);
  const [tool, setTool] = useState<Tool>("brush");
  const [size, setSize] = useState(() =>
    Math.round(Math.min(base.width, base.height) * 0.05),
  );
  const [showMasks, setShowMasks] = useState(true);
  const [revision, setRevision] = useState(0);
  const [painted, setPainted] = useState<Record<number, boolean>>({});
  const [history, setHistory] = useState({ undo: false, redo: false });

  const active = regions.find((r) => r.id === activeId) ?? regions[0];
  const maxSize = Math.round(Math.max(base.width, base.height) * 0.25);

  // sync copies a changed region's state, and the toolbar's view of the
  // active region (which may be another one), into React.
  const sync = (changed: Region | null, current: Region) => {
    if (changed) {
      setRevision((n) => n + 1);
      setPainted((p) => ({ ...p, [changed.id]: !changed.layer.isEmpty() }));
    }
    setHistory({ undo: current.layer.canUndo, redo: current.layer.canRedo });
  };

  const select = (id: number) => {
    const r = regions.find((x) => x.id === id);
    if (!r) return;
    setActiveId(id);
    sync(null, r);
  };
  const add = () => {
    const r = makeRegion(Math.max(...regions.map((x) => x.id)) + 1, base);
    setRegions((rs) => [...rs, r]);
    setActiveId(r.id);
    sync(null, r);
  };
  const remove = (id: number) => {
    const rest = regions.filter((r) => r.id !== id);
    setRegions(rest);
    setPainted((p) => {
      const next = { ...p };
      delete next[id];
      return next;
    });
    setRevision((n) => n + 1);
    if (id === activeId) select(rest[0].id);
  };
  const setPrompt = (id: number, prompt: string) =>
    setRegions((rs) => rs.map((r) => (r.id === id ? { ...r, prompt } : r)));
  const clear = (r: Region) => {
    r.layer.clear();
    sync(r, active);
  };
  const undo = () => {
    active.layer.undo();
    sync(active, active);
  };
  const redo = () => {
    active.layer.redo();
    sync(active, active);
  };
  const strokeEnded = () => sync(active, active);
  const resize = (next: number) =>
    setSize(Math.min(maxSize, Math.max(MIN_BRUSH, next)));

  // The first region still to paint or describe, which Generate waits on.
  const missing = regions.find((r) => !painted[r.id] || !r.prompt.trim());

  return {
    regions,
    active,
    select,
    add,
    remove,
    setPrompt,
    clear,
    undo,
    redo,
    strokeEnded,
    tool,
    setTool,
    size,
    maxSize,
    resize,
    showMasks,
    setShowMasks,
    revision,
    painted,
    history,
    missing,
  };
}

export type Regions = ReturnType<typeof useRegions>;

// useShortcuts binds the image-editor keys while painting: B and E for the
// brush and eraser, [ and ] for the brush size, and ⌘Z / ⇧⌘Z for history.
export function useShortcuts(r: Regions, enabled: boolean) {
  const onKey = useEffectEvent((e: KeyboardEvent) => {
    if (e.target instanceof HTMLTextAreaElement) return;
    const mod = e.metaKey || e.ctrlKey;
    if (mod && e.key.toLowerCase() === "z") {
      e.preventDefault();
      if (e.shiftKey) r.redo();
      else r.undo();
    } else if (!mod && e.key === "b") r.setTool("brush");
    else if (!mod && e.key === "e") r.setTool("eraser");
    else if (!mod && e.key === "[") r.resize(r.size - 4);
    else if (!mod && e.key === "]") r.resize(r.size + 4);
  });
  useEffect(() => {
    if (!enabled) return;
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [enabled]);
}

function makeRegion(id: number, base: Base, prompt = ""): Region {
  return {
    id,
    prompt,
    color: REGION_TONES[(id - 1) % REGION_TONES.length],
    layer: new RegionLayer(base.width, base.height),
  };
}

// changedAt is the middle of the painted area across the image, in percent,
// so the before/after divider opens on the change.
export function changedAt(regions: Region[], width: number): number {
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
