import { redirect } from "@tanstack/react-router";
import {
  createCsrfMiddleware,
  createMiddleware,
  createStart,
} from "@tanstack/react-start";
import { isMarkdownPreferred } from "fumadocs-core/negotiation";

import { docsRoute } from "@/lib/shared";

// With a start.ts, Start no longer guards server functions by itself.
const csrfMiddleware = createCsrfMiddleware({
  filter: (ctx) => ctx.handlerType === "serverFn",
});

// Agents that ask for `Accept: text/markdown` get the page's Markdown.
const llmMiddleware = createMiddleware().server(({ next, request }) => {
  const url = new URL(request.url);

  // Files like `/docs/page.md` are served by their own routes.
  if (
    (url.pathname === docsRoute || url.pathname.startsWith(`${docsRoute}/`)) &&
    !/\.(md|txt)$/.test(url.pathname) &&
    isMarkdownPreferred(request)
  ) {
    url.pathname += ".md";
    // This URL has two representations, chosen by `Accept`.
    throw redirect({ href: url.href, headers: { Vary: "Accept" } });
  }

  return next();
});

export const startInstance = createStart(() => ({
  requestMiddleware: [csrfMiddleware, llmMiddleware],
}));
