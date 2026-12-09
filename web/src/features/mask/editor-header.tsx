import { Chip } from "@/components/brand/chip";
import { Wordmark } from "@/components/brand/mark";
import { ModeToggle } from "@/components/mode-toggle";

// EditorHeader is the bar over every mask page: where you are on the left,
// what you are editing on the right.
export function EditorHeader({ children }: { children?: React.ReactNode }) {
  return (
    <header className="flex h-16 shrink-0 items-center justify-between gap-4 border-b border-border bg-background px-6">
      <div className="flex min-w-0 items-center gap-3">
        <Wordmark />
        <span aria-hidden className="font-heading font-semibold text-[#555555]">
          /
        </span>
        <span className="truncate font-heading font-semibold text-muted-foreground">
          Mask editor
        </span>
      </div>
      <div className="flex min-w-0 items-center gap-2">
        {children}
        <ModeToggle />
      </div>
    </header>
  );
}

export function SessionChips({
  modelName,
  provider,
  file,
}: {
  modelName: string;
  provider: string;
  file: string;
}) {
  return (
    <>
      <Chip tone="violet" tag={capitalize(provider)}>
        {modelName}
      </Chip>
      <Chip tone="pink" className="hidden sm:inline-flex">
        {file}
      </Chip>
    </>
  );
}

function capitalize(s: string) {
  return s.charAt(0).toUpperCase() + s.slice(1);
}
