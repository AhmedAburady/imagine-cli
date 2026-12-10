# AGENTS.md

imagine-cli.com: the landing page and the docs of imagine. A TanStack Start app scaffolded by create-at3ch-app, with Fumadocs for the docs, deployed to Cloudflare Workers.

Load the `at3ch-app` skill (`.agents/skills/at3ch-app/SKILL.md`) before changing how the app is built. Two differences from that skill: production runs as a Worker, not the Bun server (there is no `server.ts` or Dockerfile), and the HTTP tests run the built Worker in workerd.

## Layout

| Path | What |
|---|---|
| `content/docs/` | The docs, as MDX. A file's path is its URL under `/docs`; each folder's `meta.json` orders its pages. Every page needs `title` and `description` frontmatter. |
| `src/routes/index.tsx` | The landing page. |
| `src/routes/docs/` | Fumadocs pages (`$.tsx`) and layout (`route.tsx`), and each page's Markdown at its URL plus `.md`. |
| `src/routes/llms[.]txt.ts`, `llms-full[.]txt.ts` | The docs for AI agents. `src/start.ts` also redirects `Accept: text/markdown` requests to a page's Markdown. |
| `src/routes/api/search.ts` | The docs search server. |
| `src/components/mdx.tsx` | The components MDX pages may use without importing them. |
| `src/lib/source.ts`, `src/lib/shared.ts` | The Fumadocs source; site name, URLs and repo. |
| `src/app.css` | Stylesheet entry: the shadcn preset (`styles.css`), Fumadocs' shadcn preset, `brand.css`, then `fumadocs.css`. |
| `src/fumadocs.css` | The Fumadocs colours the brand sets differently from its shadcn tokens (`--color-fd-*`, as the Themes page documents). |
| `src/components/callout.tsx` | The Callout, installed with `@fumadocs/cli add callout` and restyled in place. |
| `source.config.ts` | Fumadocs MDX global options: the code block themes. |
| `src/brand.css` | The imagine brand tokens, the same values as `web/src/brand.css` (the Paper file "imagine-cli", Brand page). |
| `public/install.sh` | The `curl -fsSL https://imagine-cli.com/install.sh \| sh` installer. It downloads GoReleaser's archives (`.goreleaser.yaml` at the repo root), so keep the two in step. |
| `cloudflare.config.ts` | The whole deployment config: Worker `imagine-cli-web` on imagine-cli.com. |

## Commands

`bun run dev` · `bun run check` · `bun run fix` · `bun run test` · `bun run build` · `bun run preview` (also `just site <recipe>` from the repo root; `just site` lists every recipe, in `site.just`). Bun is the package manager; `cf` and the Vite build run on Node, and the config loader refuses Bun. Load the `cf-cli` skill before running Cloudflare commands, and add no Wrangler file.

From the repo root, `just setup` installs the Go modules and the `web/` and `site/` packages (a fresh worktree has no `node_modules`), and `just check` runs everything a release checks: Go tests and lint, `web/`, and this site's check and tests. Worktrunk's `.config/wt.toml` runs `just setup` when it creates a worktree and `just check` before a merge.

## Deploys

`.github/workflows/release.yml` deploys after every `v*` release, and on a manual run for a docs fix between releases. `.github/workflows/site.yml` checks pull requests. Don't deploy from a laptop unless asked.

Finish with `bun run check` and `bun run test` passing.
