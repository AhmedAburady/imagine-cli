import { createFileRoute } from "@tanstack/react-router";
import { Check } from "lucide-react";
import { useState } from "react";

import { Mark } from "@/components/brand/mark";
import { ModeToggle } from "@/components/mode-toggle";

export const Route = createFileRoute("/")({ component: Home });

const command = "imagine -i image.png --mask";

// Every page opens from a CLI command, which starts the local server and
// hands the page its session; this page says so when opened directly. It is
// violet in both themes: the brand's hero ground.
function Home() {
  const [copied, setCopied] = useState(false);
  return (
    <div className="bg-violet relative flex min-h-svh flex-col overflow-hidden text-white">
      <header className="flex h-20 shrink-0 items-center justify-between px-10">
        <span className="flex items-center gap-3">
          <Mark className="size-[30px]" />
          <span className="font-heading text-[26px] leading-8 font-extrabold tracking-[-0.045em]">
            imagine
          </span>
        </span>
        <span className="flex items-center gap-2">
          <a
            href="https://github.com/AhmedAburady/imagine-cli"
            target="_blank"
            rel="noreferrer"
            className="text-ink rounded-full bg-white px-4 py-2.5 font-heading text-sm leading-[18px] font-bold hover:bg-white/90"
          >
            GitHub
          </a>
          <ModeToggle className="text-white hover:bg-white/15 hover:text-white" />
        </span>
      </header>

      <main className="relative z-10 flex flex-1 flex-col justify-center gap-9 px-10 pb-20">
        <h1 className="max-w-[880px] font-heading text-[clamp(48px,8vw,96px)] leading-[0.96] font-extrabold tracking-[-0.055em]">
          This page opens from your terminal.
        </h1>
        <p className="max-w-[560px] text-lg leading-[30px]">
          Every imagine page starts from a command. To paint a mask on an image,
          run:
        </p>
        <div className="flex flex-wrap items-center gap-3">
          <code className="text-ink rounded-[18px] bg-white px-[22px] py-[18px] font-mono text-[19px] leading-6">
            {command}
          </code>
          <button
            type="button"
            className="bg-lime text-ink flex items-center gap-2 rounded-[18px] px-[22px] py-[18px] font-heading text-[17px] leading-[22px] font-extrabold hover:bg-[#e7ff5c]"
            onClick={() =>
              void navigator.clipboard.writeText(command).then(() => {
                setCopied(true);
                setTimeout(() => setCopied(false), 1500);
              })
            }
          >
            {copied && <Check className="size-5" strokeWidth={3} />}
            {copied ? "Copied" : "Copy"}
          </button>
        </div>
      </main>

      <Mark
        large
        className="text-lime pointer-events-none absolute -right-[140px] -bottom-[160px] size-[680px]"
      />
    </div>
  );
}
