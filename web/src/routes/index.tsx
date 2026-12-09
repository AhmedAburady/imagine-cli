import { createFileRoute } from "@tanstack/react-router";

import { Button } from "@/components/brand/button";
import { CopyButton } from "@/components/brand/copy-button";
import { Mark, Wordmark } from "@/components/brand/mark";
import { ModeToggle } from "@/components/mode-toggle";

export const Route = createFileRoute("/")({ component: Home });

const command = "imagine -i image.png --mask";

// Every page opens from a CLI command, which starts the local server and
// hands the page its session; this page says so when opened directly. It is
// violet in both themes: the brand's hero ground.
function Home() {
  return (
    <div className="bg-violet relative flex min-h-svh flex-col overflow-hidden text-white">
      <header className="flex h-20 shrink-0 items-center justify-between px-10">
        <Wordmark size="lg" markClassName="text-white dark:text-white" />
        <span className="flex items-center gap-2">
          <Button
            nativeButton={false}
            render={
              <a
                aria-label="imagine on GitHub"
                href="https://github.com/AhmedAburady/imagine-cli"
                target="_blank"
                rel="noreferrer"
              />
            }
            className="text-ink bg-white hover:bg-white/90"
          >
            GitHub
          </Button>
          <ModeToggle className="text-white hover:bg-white/15 hover:text-white" />
        </span>
      </header>

      <main className="relative z-10 flex flex-1 flex-col justify-center gap-8 px-10 pb-20">
        <h1 className="max-w-220 font-heading text-5xl leading-none font-extrabold tracking-tighter md:text-7xl lg:text-8xl">
          This page opens from your terminal.
        </h1>
        <p className="max-w-140 text-lg leading-relaxed">
          Every imagine page starts from a command. To paint a mask on an image,
          run:
        </p>
        <div className="flex flex-wrap items-center gap-3">
          <code className="text-ink flex h-10 items-center rounded-4xl bg-white px-4 font-mono text-base">
            {command}
          </code>
          <CopyButton text={command} size="lg" icon={false} />
        </div>
      </main>

      <Mark
        large
        className="text-lime pointer-events-none absolute -right-35 -bottom-40 size-170"
      />
    </div>
  );
}
