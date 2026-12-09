import { cn } from "@/lib/utils";

// The brand's model and file chips: a solid pill, sometimes with a tag pill
// inside (the provider on a model chip).
const tones = {
  violet: { chip: "bg-violet text-white", tag: "bg-lime text-ink" },
  green: { chip: "bg-green text-ink", tag: "bg-ink text-green" },
  pink: { chip: "bg-pink text-ink", tag: "bg-ink text-pink" },
  lime: { chip: "bg-lime text-ink", tag: "bg-ink text-lime" },
  neutral: {
    chip: "bg-muted text-foreground",
    tag: "bg-background text-foreground",
  },
} as const;

export type ChipTone = keyof typeof tones;

export function Chip({
  tone = "neutral",
  tag,
  className,
  children,
}: {
  tone?: ChipTone;
  tag?: React.ReactNode;
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <span
      className={cn(
        "inline-flex h-9 min-w-0 items-center gap-2 rounded-full pl-3.5 font-heading text-sm leading-[18px] font-bold tracking-[-0.01em] whitespace-nowrap",
        tag ? "pr-[5px]" : "pr-3.5",
        tones[tone].chip,
        className,
      )}
    >
      <span className="truncate">{children}</span>
      {tag && (
        <span
          className={cn(
            "flex h-[26px] items-center rounded-full px-2.5 text-xs leading-4",
            tones[tone].tag,
          )}
        >
          {tag}
        </span>
      )}
    </span>
  );
}
