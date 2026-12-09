# AGENTS.md

imagine's browser UI: a TanStack Start app built in SPA mode. The build prerenders the root shell to `_shell.html` and writes the client to `../internal/webui/dist`, which the Go binary embeds (`internal/webui`) and serves from a local server that one CLI command starts for one page. No JavaScript server runs, so the app has no server functions or server routes; every call goes to the Go server's `/api`.

Same stack as create-at3ch-app: Bun, Vite+ (`vp`), TypeScript 7, Tailwind v4, shadcn on Base UI (`base-luma`), TanStack Router and Query, the React Compiler. Bun only: never npm or npx.

## Layout

| Path | What |
|---|---|
| `src/routes/` | File-based routes. `/mask` is the `--mask` editor; `/` explains that pages open from the CLI. `src/routeTree.gen.ts` is generated: never edit it. |
| `src/features/<name>/` | One folder per page's feature: its API calls, logic and components. |
| `src/components/ui/` | shadcn components. Add with `bunx --bun shadcn@latest add <name>`; don't hand-edit. |
| `src/lib/api.ts` | The `/api` client. The session token arrives in the URL fragment and goes back as a bearer header. |
| `scripts/reproducible-shell.ts` | Pins the shell's one timestamp so builds are byte-for-byte reproducible. |

## Commands

`bun run dev` · `bun run check` · `bun run fix` · `bun run test` · `bun run build` (also `just web-dev`, `just web-check`, `just web-build` from the repo root).

## Conventions

- Finish with `bun run check` and `bun run test` passing, then `bun run build` and commit `internal/webui/dist`: the release workflow fails when the committed build is stale.
- A new page is a route plus a Go handler mounted under `/api` by the command that opens it (see `internal/maskeditor`). Keep everything the page shows reachable from the API; the page holds no secrets.
- Working on a page against a real session: run `IMAGINE_WEB_PORT=5174 IMAGINE_WEB_DEV_URL=http://localhost:3000 IMAGINE_NO_BROWSER=1 imagine -i image.png --mask`, then open the printed URL; `bun run dev` proxies `/api` to port 5174.
