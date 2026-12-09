import { Check, Copy } from "lucide-react";
import { useEffect, useState } from "react";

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
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 1600);
    return () => clearTimeout(timer);
  }, [copied]);

  const copy = async () => {
    await navigator.clipboard.writeText(command);
    setCopied(true);
  };

  return (
    <div
      className={cn(
        "flex flex-col gap-3 rounded-3xl bg-ink p-2 ring-1 ring-white/15 sm:flex-row sm:items-center sm:gap-4 sm:rounded-4xl sm:pl-6",
        className,
      )}
    >
      <code className="px-3 pt-2 font-mono text-[15px] leading-relaxed font-medium text-white sm:p-0 sm:whitespace-nowrap">
        <Highlighted text={command} />
      </code>
      <Button
        size="lg"
        onClick={copy}
        // One width for "Copy" and "Copied", so the swap moves nothing.
        className="font-heading font-bold sm:ml-auto sm:w-28"
      >
        {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
        {copied ? "Copied" : "Copy"}
      </Button>
      <span aria-live="polite" className="sr-only">
        {copied ? "Copied to the clipboard" : ""}
      </span>
    </div>
  );
}
