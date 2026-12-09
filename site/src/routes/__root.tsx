import {
  createRootRoute,
  rootRouteId,
  ErrorComponent,
  HeadContent,
  Scripts,
  useLocation,
} from "@tanstack/react-router";
import { RootProvider } from "fumadocs-ui/provider/tanstack";

import { NotFound } from "@/components/not-found";
import { notFoundMeta, seo } from "@/lib/seo";
import { site } from "@/lib/shared";

import appCss from "@/app.css?url";

export const Route = createRootRoute({
  head: ({ matches }) => {
    // The page being shown: its own routes set their title and card over
    // these defaults (src/lib/seo.ts). A path no route matched ends on the
    // root match, at "/", and is a not found page: never indexed, and never
    // given the home page's canonical address.
    const leaf = matches.at(-1);
    const found =
      leaf !== undefined &&
      leaf.routeId !== rootRouteId &&
      !matches.some((match) => match.status === "notFound" || match._notFound);
    const page = found
      ? seo({
          title: site.title,
          description: site.description,
          path: leaf.pathname,
        })
      : { meta: [{ title: site.title }, ...notFoundMeta], links: [] };
    return {
      meta: [
        { charSet: "utf-8" },
        { name: "viewport", content: "width=device-width, initial-scale=1" },
        { name: "theme-color", content: "#0a0a0a" },
        ...page.meta,
      ],
      links: [
        { rel: "stylesheet", href: appCss },
        ...page.links,
        // Icons from the "imagine-cli" Paper file (Web assets page). The ICO
        // (16 and 32, each drawn for its size) serves older browsers; the SVG,
        // the 32 px drawing, serves the rest.
        { rel: "icon", href: "/favicon.ico", sizes: "32x32" },
        { rel: "icon", href: "/icon.svg", type: "image/svg+xml" },
        { rel: "apple-touch-icon", href: "/apple-touch-icon.png" },
        { rel: "manifest", href: "/manifest.webmanifest" },
      ],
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
    };
  },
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
