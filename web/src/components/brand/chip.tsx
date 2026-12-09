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
  title,
  className,
  children,
}: {
  tone?: ChipTone;
  tag?: React.ReactNode;
  title?: string;
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <span
      title={title}
      className={cn(
        "inline-flex h-8 min-w-0 items-center gap-2 rounded-full pl-3 font-heading text-sm font-bold whitespace-nowrap",
        tag ? "pr-1" : "pr-3",
        tones[tone].chip,
        className,
      )}
    >
      <span className="truncate">{children}</span>
      {tag && (
        <span
          className={cn(
            "flex h-6 items-center rounded-full px-2 text-xs",
            tones[tone].tag,
          )}
        >
          {tag}
        </span>
      )}
    </span>
  );
}
