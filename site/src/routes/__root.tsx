import {
  createRootRoute,
  ErrorComponent,
  HeadContent,
  Scripts,
  useLocation,
} from "@tanstack/react-router";
import { RootProvider } from "fumadocs-ui/provider/tanstack";

import { NotFound } from "@/components/not-found";
import { site } from "@/lib/shared";

import appCss from "@/app.css?url";

export const Route = createRootRoute({
  head: () => ({
    meta: [
      { charSet: "utf-8" },
      { name: "viewport", content: "width=device-width, initial-scale=1" },
      { title: site.title },
      { name: "description", content: site.description },
    ],
    links: [{ rel: "stylesheet", href: appCss }],
    scripts: [
      {
        // Runs before the first paint: the landing page's scenes hide what
        // they will animate in (see [data-enter] in app.css), so the page
        // never shows its finished state and then snaps back. Without
        // JavaScript, or with reduced motion, nothing is hidden.
        children:
          'if(!matchMedia("(prefers-reduced-motion: reduce)").matches)document.documentElement.classList.add("motion")',
      },
    ],
  }),
  shellComponent: RootDocument,
  notFoundComponent: NotFound,
  errorComponent: ErrorComponent,
});

function RootDocument({ children }: { children: React.ReactNode }) {
  // The landing page is drawn on the brand's dark palette, so it keeps the
  // dark theme whatever the docs are set to (next-themes' forcedTheme).
  const landing = useLocation({
    select: (location) => location.pathname === "/",
  });
  return (
    // Fumadocs' theme script sets the class on <html> before hydration, so
    // the server markup and the client's first render differ on purpose.
    <html lang="en" suppressHydrationWarning>
      <head>
        <HeadContent />
      </head>
      <body className="flex min-h-svh flex-col">
        <RootProvider
          theme={{
            defaultTheme: "dark",
            forcedTheme: landing ? "dark" : undefined,
          }}
        >
          {children}
        </RootProvider>
        <Scripts />
      </body>
    </html>
  );
}
