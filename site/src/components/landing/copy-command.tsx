import { Check, Copy, TextCursor } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

import { Highlighted } from "./terminal";

/**
 * A command to paste into a terminal: shown whole in an ink pill, in the
 * docs' code colours, with the site's Button to copy it. On a phone the
 * command wraps at its spaces and the button goes underneath.
 */
export function CopyCommand({
  command,
  className,
}: {
  command: string;
  className?: string;
}) {
  // "failed": the browser refused the clipboard, so the command is
  // selected instead, for the visitor to copy with their keyboard.
  const [state, setState] = useState<"idle" | "copied" | "failed">("idle");
  const timer = useRef<ReturnType<typeof setTimeout>>(null);
  const code = useRef<HTMLElement>(null);

  // A pending reset goes with the component.
  useEffect(
    () => () => {
      if (timer.current) clearTimeout(timer.current);
    },
    [],
  );

  // Each copy shows "Copied" for the full 1.6s, a second one included.
  const copy = async () => {
    if (timer.current) clearTimeout(timer.current);
    try {
      await navigator.clipboard.writeText(command);
      setState("copied");
      timer.current = setTimeout(() => setState("idle"), 1600);
    } catch {
      if (code.current) window.getSelection()?.selectAllChildren(code.current);
      setState("failed");
    }
  };

  return (
    <div
      className={cn(
        "flex flex-col gap-3 rounded-3xl bg-ink p-2 ring-1 ring-white/15 sm:flex-row sm:items-center sm:gap-4 sm:rounded-4xl sm:pl-6",
        className,
      )}
    >
      {/* On a phone the command wraps between its words, never inside
          one (not at the hyphen in the domain). */}
      <code
        ref={code}
        className="px-3 pt-2 font-mono text-[15px] leading-relaxed font-medium text-white sm:p-0 sm:whitespace-nowrap [&_span]:whitespace-nowrap"
      >
        <Highlighted text={command} />
      </code>
      <Button
        size="lg"
        onClick={copy}
        // One width for every label, so the swap moves nothing.
        className="font-heading font-bold max-sm:h-11 sm:ml-auto sm:w-28"
      >
        {state === "copied" ? (
          <Check aria-hidden />
        ) : state === "failed" ? (
          <TextCursor aria-hidden />
        ) : (
          <Copy aria-hidden />
        )}
        {state === "copied"
          ? "Copied"
          : state === "failed"
            ? "Selected"
            : "Copy"}
      </Button>
      <span aria-live="polite" className="sr-only">
        {state === "copied"
          ? "Copied to the clipboard"
          : state === "failed"
            ? "Could not copy: the command is selected, copy it with your keyboard"
            : ""}
      </span>
    </div>
  );
}
