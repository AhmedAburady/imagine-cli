import { createFileRoute, Link } from "@tanstack/react-router";

import { site } from "@/lib/shared";

export const Route = createFileRoute("/")({ component: Home });

/** Placeholder until the landing page design is approved in Paper. */
function Home() {
  return (
    <main className="flex min-h-svh flex-col items-center justify-center gap-6 p-6 text-center">
      <h1 className="font-heading text-5xl font-semibold">{site.name}</h1>
      <p className="max-w-xl text-soft">{site.description}</p>
      <Link to="/docs/$" params={{ _splat: "" }} className="underline">
        Read the docs
      </Link>
    </main>
  );
}
