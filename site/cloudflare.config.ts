import { defineConfig } from "cf/config";

/**
 * imagine-cli.com on Cloudflare Workers. TanStack Start renders pages in the
 * Worker; Vite's client build, `public/` included, is served as static
 * assets in front of it. `cf deploy` builds through the Cloudflare Vite
 * plugin in vite.config.ts.
 */
export default defineConfig({
  worker: {
    name: "imagine-cli-web",
    entrypoint: "@tanstack/react-start/server-entry",
    compatibilityDate: "2026-11-01",
    compatibilityFlags: ["nodejs_compat"],
    domains: ["imagine-cli.com"],
    observability: { enabled: true },
  },
});
