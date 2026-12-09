import { cn } from "@/lib/utils";

import { Mark } from "./mark";

// The brand's status pill: working (lime, the mark spinning), saved (green)
// or failed (pink).
const tones = {
  working: "bg-lime",
  saved: "bg-green",
  failed: "bg-pink",
} as const;

export function StatusPill({
  tone,
  className,
  children,
}: {
  tone: keyof typeof tones;
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <output
      className={cn(
        "text-ink flex h-14 items-center gap-3 rounded-[16px] px-[18px] font-heading text-[15px] leading-[18px] font-bold shadow-sm",
        tones[tone],
        className,
      )}
    >
      {tone === "working" && <Mark spinning className="size-6" />}
      {children}
    </output>
  );
}
