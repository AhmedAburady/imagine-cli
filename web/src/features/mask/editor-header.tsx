import { Chip } from "@/components/brand/chip";
import { Wordmark } from "@/components/brand/mark";
import { ModeToggle } from "@/components/mode-toggle";
import { Separator } from "@/components/ui/separator";
import { SidebarHeader, SidebarTrigger } from "@/components/ui/sidebar";

// The two halves of the bar across the top: the sidebar's own header holds
// the wordmark, and the stage's says what is being edited. Both are h-16
// with a bottom border, so they read as one bar.
export function EditorBrand() {
  return (
    <SidebarHeader className="h-16 flex-row items-center border-b px-4">
      <Wordmark />
    </SidebarHeader>
  );
}

export function EditorHeader({ children }: { children?: React.ReactNode }) {
  return (
    <header className="flex h-16 shrink-0 items-center gap-2 border-b bg-background px-4">
      <SidebarTrigger />
      <Separator
        orientation="vertical"
        className="mx-2 data-vertical:h-4 data-vertical:self-center"
      />
      <h1 className="truncate font-heading text-sm font-semibold">
        Mask editor
      </h1>
      <div className="ml-auto flex min-w-0 items-center gap-2">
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
      <Chip tone="violet" tag={capitalize(provider)} className="shrink-0">
        {modelName}
      </Chip>
      <Chip tone="pink" title={file} className="hidden sm:inline-flex">
        {file}
      </Chip>
    </>
  );
}

function capitalize(s: string) {
  return s.charAt(0).toUpperCase() + s.slice(1);
}
