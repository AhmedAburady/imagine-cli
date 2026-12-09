// The docs index page's Markdown is /docs.md, a sibling of /docs, so it
// needs a route at the top level too.

import { createFileRoute } from "@tanstack/react-router";

import { docsLlms } from "@/lib/source";

export const Route = createFileRoute("/{$}.md")({
  server: {
    handlers: {
      GET: async ({ request }) =>
        (await docsLlms.serve(new URL(request.url).pathname)) ??
        new Response(null, { status: 404 }),
    },
  },
});
