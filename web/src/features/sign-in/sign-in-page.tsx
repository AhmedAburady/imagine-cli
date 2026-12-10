import { useQuery } from "@tanstack/react-query";

import { CopyButton } from "@/components/brand/copy-button";
import { Mark, Wordmark } from "@/components/brand/mark";
import { StatusPill } from "@/components/brand/status";
import { ModeToggle } from "@/components/mode-toggle";

import { fetchSigninStatus, type SigninReason } from "./api";

const retry = "imagine providers add openai login";

const reasons: Record<SigninReason, string> = {
  state:
    "The reply from OpenAI didn't match this sign-in, so imagine stopped it to keep your account safe.",
  denied: "The sign-in was cancelled or refused on OpenAI's page.",
  "no-code": "OpenAI's reply came back without a sign-in code.",
  exchange:
    "OpenAI didn't accept the sign-in code. The terminal shows the details.",
  save: "imagine couldn't save your sign-in. The terminal shows the details.",
};

// The browser lands here from OpenAI once the CLI has the callback. The
// page follows the CLI as it exchanges the code and saves the tokens, then
// says how it ended. The CLI exits once the page has read that end, so a
// page that can no longer reach it says the sign-in is over.
export function SignInPage() {
  const status = useQuery({
    queryKey: ["signin", "status"],
    queryFn: fetchSigninStatus,
    refetchInterval: (q) => (q.state.data?.state === "finishing" ? 500 : false),
    refetchOnWindowFocus: false,
    retry: false,
    staleTime: Infinity,
  });
  const st = status.data;

  return (
    <div className="flex min-h-svh flex-col bg-background">
      <header className="flex h-16 shrink-0 items-center justify-between border-b px-4">
        <Wordmark />
        <ModeToggle />
      </header>
      <main className="flex flex-1 flex-col items-center justify-center gap-6 p-6 text-center">
        {status.isPending ? (
          <Mark spinning className="text-signal size-12" />
        ) : status.isError ? (
          <Outcome
            title="This sign-in has ended."
            body="Start a new one from your terminal:"
            command
          />
        ) : st?.state === "finishing" ? (
          <Outcome
            pill={<StatusPill tone="working">Finishing sign-in</StatusPill>}
            title="Connecting your ChatGPT plan."
            body="imagine is saving your sign-in. This takes a moment."
          />
        ) : st?.state === "signed-in" ? (
          <Outcome
            pill={<StatusPill tone="saved">Signed in</StatusPill>}
            title="Your ChatGPT plan is connected."
            body="You can close this tab and go back to the terminal."
          />
        ) : (
          <Outcome
            pill={<StatusPill tone="failed">Sign-in failed</StatusPill>}
            title="Sign-in didn't finish."
            body={`${(st?.reason && reasons[st.reason]) ?? "The terminal shows what went wrong."} To try again, run:`}
            command
          />
        )}
      </main>
    </div>
  );
}

function Outcome({
  pill,
  title,
  body,
  command,
}: {
  pill?: React.ReactNode;
  title: string;
  body: string;
  command?: boolean;
}) {
  return (
    <>
      {pill ?? <Mark className="text-signal size-12" />}
      <h1 className="max-w-160 font-heading text-4xl leading-tight font-extrabold tracking-tighter text-balance md:text-5xl">
        {title}
      </h1>
      <p className="text-soft max-w-120 text-lg leading-relaxed text-pretty">
        {body}
      </p>
      {command && (
        <div className="flex flex-wrap items-center justify-center gap-3">
          <code className="flex h-10 items-center rounded-4xl bg-muted px-4 font-mono text-base">
            {retry}
          </code>
          <CopyButton text={retry} size="lg" icon={false} />
        </div>
      )}
    </>
  );
}
