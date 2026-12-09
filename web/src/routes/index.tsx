import { createFileRoute } from "@tanstack/react-router";

import { ModeToggle } from "@/components/mode-toggle";

export const Route = createFileRoute("/")({ component: Home });

// Every page opens from a CLI command, which starts the local server and
// hands the page its session; this page explains that when opened directly.
function Home() {
  return (
    <div className="flex min-h-svh flex-col">
      <header className="flex items-center justify-between border-b px-6 py-4">
        <span className="font-heading text-lg font-semibold">imagine</span>
        <ModeToggle />
      </header>
      <main className="flex flex-1 flex-col items-center justify-center gap-2 p-6 text-center">
        <h1 className="font-heading text-2xl font-semibold">imagine</h1>
        <p className="max-w-md text-muted-foreground">
          This page opens from the command line. To paint a mask, run{" "}
          <code className="rounded bg-muted px-1.5 py-0.5 text-foreground">
            imagine -i image.png --mask
          </code>
          .
        </p>
      </main>
    </div>
  );
}
