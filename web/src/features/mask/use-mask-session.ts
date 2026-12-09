import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import {
  cancelEdit,
  closeSession,
  fetchResult,
  fetchStatus,
  type MaskStatus,
  type RoundSource,
  startRound,
  SubmitError,
  submitEdit,
} from "./api";
import { toPNG } from "./painter";
import { once } from "./queries";
import type { Base, Phase, Region, SavedFile } from "./types";
import { changedAt } from "./use-regions";

// useMaskSession is the server side of one round. Generate is an event, so
// it is a mutation; following the run is data the page shows, so it is a
// query that polls while the CLI works. A reloaded page whose round was
// already sent starts with that query on, and no Effect is needed for it.
// The rest: start the next round, cancel or close the session, and keep
// checking in so the CLI knows the tab is open.
export function useMaskSession({
  round,
  base,
  regions,
  initial,
  onNextRound,
}: {
  round: number;
  base: Base;
  regions: Region[];
  initial: MaskStatus; // where the round stood when the page loaded it
  onNextRound: (files: SavedFile[]) => void;
}) {
  const queryClient = useQueryClient();

  const submit = useMutation({
    mutationFn: async () => {
      const masks = await Promise.all(
        regions.map(async (r) => ({
          mask: await r.layer.exportMask(),
          prompt: r.prompt.trim(),
        })),
      );
      await submitEdit(await toPNG(base.canvas), masks);
      // Where the before/after divider opens: measured while the strokes
      // are what was sent.
      return { focus: changedAt(regions, base.width) };
    },
  });

  // A submit that failed without the server refusing it (a lost reply, or a
  // 409 for an edit already sent) may still have been accepted: the run's
  // status says which.
  const refused = submit.error instanceof SubmitError;
  const uncertain = submit.isError && !refused;
  // The run, once sent: from this page, or before a reload.
  const sent =
    submit.isSuccess ||
    uncertain ||
    ["running", "ready", "failed"].includes(initial.state);
  const status = useQuery({
    queryKey: ["mask", "run", round],
    queryFn: fetchStatus,
    enabled: sent,
    refetchInterval: (q) =>
      !q.state.data || q.state.data.state === "running" ? 1000 : false,
    refetchOnWindowFocus: false,
  });
  // Read only while a run is followed: a reset submit leaves the query's
  // last answer behind, and it says nothing about the next one.
  const st = sent ? status.data : undefined;
  const results = useQuery({
    queryKey: ["mask", "results", round],
    enabled: st?.state === "ready",
    ...once,
    queryFn: () =>
      Promise.all(
        (st?.results ?? []).map(async (r): Promise<SavedFile> => ({
          name: r.name,
          path: r.path,
          folder: r.folder,
          blob: await fetchResult(r.url),
        })),
      ),
  });

  // The next round: the CLI swaps in its image, and the page reloads the
  // session, which remounts the editor on it.
  const next = useMutation({
    mutationFn: async (source: RoundSource) => {
      await startRound(source);
      if (results.data) onNextRound(results.data);
      await queryClient.invalidateQueries({ queryKey: ["mask", "session"] });
    },
  });
  const cancel = useMutation({ mutationFn: cancelEdit });
  const close = useMutation({ mutationFn: closeSession });

  const cancelled = cancel.isSuccess || initial.state === "cancelled";
  const closed = close.isSuccess;

  // Checking in tells the CLI the tab is still open. It keeps going in a
  // hidden tab (the CLI would think it closed), and stops once the session
  // has ended.
  useQuery({
    queryKey: ["mask", "heartbeat"],
    queryFn: fetchStatus,
    refetchInterval: 4000,
    refetchIntervalInBackground: true,
    enabled: !cancelled && !closed,
    retry: false,
  });

  const accepted = st?.state === "running" || st?.state === "ready";
  // The server is still editing: the uncertain submit never arrived.
  const notTaken = uncertain && st?.state === "editing";
  const runError =
    (refused ? submit.error : null) ??
    status.error ??
    (st?.state === "failed"
      ? new Error(st.error ?? "The edit failed.")
      : st && !accepted
        ? // An uncertain submit the server never took is the submit's error.
          uncertain
          ? submit.error
          : new Error(`The edit stopped: the session is ${st.state}.`)
        : null) ??
    // The files are on disk; only showing them failed.
    (results.error
      ? new Error(
          `The edit is saved, but the page could not load it: ${results.error.message}`,
        )
      : null);
  const phase: Phase = cancelled
    ? { kind: "cancelled" }
    : runError
      ? { kind: "failed", error: runError.message }
      : results.data
        ? {
            kind: "ready",
            results: results.data,
            focus: submit.data?.focus ?? 50,
            // Unknown when a reloaded page picked the run up.
            seconds: submit.isSuccess
              ? Math.round((results.dataUpdatedAt - submit.submittedAt) / 1000)
              : undefined,
          }
        : submit.isPending || sent
          ? { kind: "running" }
          : { kind: "editing" };

  return {
    phase,
    closed,
    busy: next.isPending || cancel.isPending || close.isPending,
    // A sidebar request that failed shows until the session ends.
    actionError:
      cancelled || closed
        ? undefined
        : (cancel.error ?? close.error ?? next.error)?.message,
    generate: () => submit.mutate(),
    // A refused edit never left the editor: back to the strokes. Saved
    // files that failed to load load again. A run that failed in the CLI
    // starts a new round on the same image.
    tryAgain: () => {
      if (refused || notTaken) {
        queryClient.removeQueries({ queryKey: ["mask", "run", round] });
        submit.reset();
      } else if (results.error) void results.refetch();
      else next.mutate({ from: "same" });
    },
    startRound: (source: RoundSource) => next.mutate(source),
    cancel: () => cancel.mutate(),
    close: () => close.mutate(),
  };
}
