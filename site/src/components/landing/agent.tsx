import { Laptop, Plus } from "lucide-react";
import { type ReactNode, useRef } from "react";

import { gsap, useGSAP } from "@/lib/gsap";

import { AGENT, SKILL_INSTALL } from "./content";
import { DocsLink, Heading, Lede, Pill, SectionHead, rise } from "./heading";
import { Reveal } from "./reveal";
import { playOnEnter } from "./scene";
import type { ShaderHandle } from "./shader";
import { Highlighted } from "./terminal";

/**
 * Agent: a coding agent's desktop app, one session open. Arriving at it,
 * the ask is typed into the box and sent; the agent loads the skill, runs
 * imagine (its clock counting the real 14 seconds, sped up), the picture
 * develops out of dots in the thread, and the reply comes in word by word.
 */
export function Agent() {
  const root = useRef<HTMLElement>(null);
  const picture = useRef<ShaderHandle>(null);

  useGSAP(
    () => {
      const section = root.current;
      const app = section?.querySelector("[data-app]");
      const draft = section?.querySelector("[data-draft]");
      const clock = section?.querySelector("[data-clock]");
      if (!section || !app || !draft || !clock) return;

      rise(section);
      const tl = gsap.timeline({ paused: true });

      // The ask, typed into the box, then sent.
      const typed = { chars: 0 };
      const write = (text: string) => () => {
        draft.textContent = text;
      };
      tl.set("[data-placeholder]", { autoAlpha: 0 }, 0.9)
        .to(
          typed,
          {
            chars: AGENT.ask.length,
            duration: AGENT.ask.length * 0.035,
            ease: "none",
            onUpdate: () => {
              draft.textContent = AGENT.ask.slice(0, Math.round(typed.chars));
            },
          },
          0.9,
        )
        .call(write(""), [], "+=0.35")
        .set("[data-placeholder]", { autoAlpha: 1 }, "<")
        .to(
          "[data-ask]",
          { autoAlpha: 1, y: 0, duration: 0.45, ease: "power3.out" },
          "<",
        );

      // A step: its row comes in with the dot pulsing, then the dot goes
      // green when the step is done.
      const step = (name: string, takes: number) => {
        const row = `[data-step="${name}"]`;
        const dot = `${row} [data-dot]`;
        tl.to(
          row,
          { autoAlpha: 1, y: 0, duration: 0.4, ease: "power3.out" },
          "+=0.35",
        )
          .fromTo(
            dot,
            { backgroundColor: "#ffffff", opacity: 1 },
            {
              opacity: 0.25,
              duration: 0.35,
              repeat: Math.max(1, Math.round(takes / 0.35) - 1),
              yoyo: true,
              ease: "sine.inOut",
            },
            "<",
          )
          .to(dot, { opacity: 1, backgroundColor: "#3ee86b", duration: 0.15 });
      };

      step("skill", 0.7);
      // The clock runs while imagine does.
      const run = { seconds: 0 };
      const at = tl.duration() + 0.35;
      step("bash", 2.2);
      tl.fromTo(
        run,
        { seconds: 0 },
        {
          seconds: AGENT.seconds,
          duration: 2.2,
          ease: "none",
          onUpdate: () => {
            clock.textContent = `${Math.round(run.seconds)}s`;
          },
        },
        at,
      );

      // The picture comes up out of dots.
      tl.to(
        "[data-image]",
        { autoAlpha: 1, y: 0, duration: 0.4, ease: "power3.out" },
        "+=0.2",
      );
      if (picture.current)
        tl.fromTo(
          picture.current.uniforms,
          { u_reveal: 0 },
          { u_reveal: 1, duration: 1.6, ease: "power1.inOut" },
          "<",
        ).set("[data-image] [data-developed]", { autoAlpha: 1 });

      // The reply, word by word.
      tl.set("[data-reply]", { autoAlpha: 1, y: 0 }, "+=0.1").from(
        "[data-reply] [data-word]",
        { autoAlpha: 0, duration: 0.05, stagger: 0.06 },
      );

      gsap.set("[data-ask], [data-step], [data-image], [data-reply]", {
        autoAlpha: 0,
        y: 16,
      });
      playOnEnter(app, tl, "top 65%");
    },
    { scope: root },
  );

  return (
    <section ref={root} className="bg-violet py-24 text-white sm:py-32">
      <div className="mx-auto flex max-w-[1360px] flex-col gap-12 px-5 sm:gap-16 sm:px-8 lg:px-10">
        <SectionHead
          link={
            <DocsLink onDark page="agent-skill">
              Agent skill guide
            </DocsLink>
          }
        >
          <Heading text="Your agent can use it too" />
          <Lede>
            Give it the skill with
            <Pill>
              <Highlighted text={SKILL_INSTALL} />
            </Pill>
          </Lede>
        </SectionHead>

        <div
          data-app
          className="flex overflow-hidden rounded-[18px] bg-ink font-sans sm:rounded-[26px] lg:h-[840px]"
        >
          <Sidebar />

          <div className="flex min-w-0 flex-1 flex-col">
            <div className="flex h-[52px] shrink-0 items-center px-5 text-[15px] font-medium text-[#bdbdbd] sm:px-6">
              {AGENT.session}
            </div>

            <div className="mx-auto flex w-full max-w-[720px] flex-1 flex-col gap-[18px] px-4 pt-5 pb-8 sm:px-0">
              <div data-ask data-enter className="flex justify-end">
                <p className="rounded-2xl bg-[#1e1e1e] px-[18px] py-3 text-[15px] leading-[22px] sm:text-[16px]">
                  {AGENT.ask}
                </p>
              </div>
              <Step name="skill" tool="Skill">
                {AGENT.skill}
              </Step>
              <Step
                name="bash"
                tool="Bash"
                after={
                  <span data-clock className="text-[#8a8a8a]">
                    {AGENT.seconds}s
                  </span>
                }
              >
                {AGENT.command}
              </Step>
              <div data-image data-enter>
                <Reveal
                  src={AGENT.image.src}
                  alt={AGENT.image.alt}
                  ref={picture}
                  className="aspect-video w-full rounded-[14px]"
                />
              </div>
              <p
                data-reply
                data-enter
                className="text-[15px] leading-6 sm:text-[16px]"
              >
                {AGENT.reply.split(" ").map((word, index) => (
                  <span key={index}>
                    {index > 0 && " "}
                    <span data-word>{word}</span>
                  </span>
                ))}
              </p>
            </div>

            <div className="mx-auto flex w-full max-w-[720px] shrink-0 flex-col gap-2.5 px-4 pb-5 sm:px-0 sm:pb-[22px]">
              <div className="flex items-center gap-3.5 rounded-2xl border border-[#2a2a2a] bg-[#161616] px-[18px] py-3.5 text-[15px] leading-[22px] sm:text-[16px]">
                <Plus aria-hidden className="size-4 shrink-0 text-[#bdbdbd]" />
                <span className="grid min-w-0 flex-1 [&>*]:[grid-area:1/1]">
                  <span data-draft className="truncate text-white" />
                  <span data-placeholder className="text-[#8a8a8a]">
                    Reply
                  </span>
                </span>
              </div>
              <div className="flex justify-between px-1.5 text-[13px] font-medium text-[#bdbdbd] sm:text-[14px]">
                <span className="flex items-center gap-2">
                  <Laptop aria-hidden className="size-4" />
                  This computer
                </span>
                <span>{AGENT.model}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}

/** The app's sidebar: its window buttons, New, and the session's project. */
function Sidebar() {
  return (
    <div className="hidden w-[280px] shrink-0 flex-col gap-1.5 border-r border-[#1e1e1e] bg-[#121212] px-3 py-[18px] lg:flex">
      <div className="flex gap-2 px-2 pb-[18px]">
        <span className="size-3 rounded-full bg-[#ff5f57]" />
        <span className="size-3 rounded-full bg-[#febc2e]" />
        <span className="size-3 rounded-full bg-[#28c840]" />
      </div>
      <span className="flex items-center gap-3 rounded-[10px] px-2.5 py-[9px] text-[15px] font-medium text-[#e6e6e6]">
        <Plus aria-hidden className="size-4" />
        New
      </span>
      <span className="px-2.5 pt-5 pb-1.5 text-[13px] font-medium text-[#8a8a8a]">
        {AGENT.project}
      </span>
      <span className="rounded-[10px] bg-[#242424] px-2.5 py-[9px] text-[15px] font-medium">
        {AGENT.session}
      </span>
    </div>
  );
}

/** A tool the agent ran: a dot, its name, what it was given. */
function Step({
  name,
  tool,
  after,
  children,
}: {
  name: string;
  tool: string;
  after?: ReactNode;
  children: ReactNode;
}) {
  return (
    <div
      data-step={name}
      data-enter
      className="flex min-w-0 items-center gap-2.5 text-[14px] leading-5 sm:text-[15px]"
    >
      <span data-dot className="size-[7px] shrink-0 rounded-full bg-green" />
      <span className="font-semibold text-[#e6e6e6]">{tool}</span>
      <span className="min-w-0 truncate font-mono text-[12px] font-medium text-[#bdbdbd] sm:text-[14px]">
        {children}
      </span>
      {after && (
        <span className="shrink-0 font-mono text-[12px] sm:text-[14px]">
          {after}
        </span>
      )}
    </div>
  );
}
