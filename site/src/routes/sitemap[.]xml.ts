import { createFileRoute } from "@tanstack/react-router";

import { sitemapXml } from "@/lib/seo";
import { source } from "@/lib/source";

/** The sitemap: the landing page and every docs page (src/lib/seo.ts). */
export const Route = createFileRoute("/sitemap.xml")({
  server: {
    handlers: {
      GET: () =>
        new Response(sitemapXml(source.getPages().map((page) => page.url)), {
          headers: {
            "Content-Type": "application/xml; charset=utf-8",
            "Cache-Control": "public, max-age=3600",
          },
        }),
    },
  },
});
