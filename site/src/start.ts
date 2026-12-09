import { redirect } from "@tanstack/react-router";
import {
  createCsrfMiddleware,
  createMiddleware,
  createStart,
} from "@tanstack/react-start";
import {
  appendResponseHeader,
  setResponseHeaders,
} from "@tanstack/react-start/server";
import { isMarkdownPreferred } from "fumadocs-core/negotiation";

import { docsRoute } from "@/lib/shared";

// With a start.ts, Start no longer guards server functions by itself.
const csrfMiddleware = createCsrfMiddleware({
  filter: (ctx) => ctx.handlerType === "serverFn",
});

// Every response the Worker builds. Files in public/ skip the Worker and get
// the basic three from public/_headers instead.
const securityMiddleware = createMiddleware().server(({ next }) => {
  setResponseHeaders(
    new Headers({
      "X-Content-Type-Options": "nosniff",
      "X-Frame-Options": "DENY",
      "Referrer-Policy": "strict-origin-when-cross-origin",
      "Strict-Transport-Security": "max-age=31536000; includeSubDomains",
      "Content-Security-Policy":
        "frame-ancestors 'none'; base-uri 'self'; object-src 'none'",
    }),
  );
  return next();
});

// Agents that ask for `Accept: text/markdown` get the page's Markdown.
const llmMiddleware = createMiddleware().server(({ next, request }) => {
  const url = new URL(request.url);

  // Files like `/docs/page.md` are served by their own routes.
  if (
    (url.pathname === docsRoute || url.pathname.startsWith(`${docsRoute}/`)) &&
    !/\.(md|txt)$/.test(url.pathname)
  ) {
    if (isMarkdownPreferred(request)) {
      // `/docs/` is `/docs`, whose Markdown is `/docs.md`.
      url.pathname = `${url.pathname.replace(/\/+$/, "")}.md`;
      // This URL has two representations, chosen by `Accept`.
      throw redirect({ href: url.href, headers: { Vary: "Accept" } });
    }
    appendResponseHeader("Vary", "Accept");
  }

  return next();
});

export const startInstance = createStart(() => ({
  requestMiddleware: [securityMiddleware, csrfMiddleware, llmMiddleware],
}));
