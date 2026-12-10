# AGENTS.md

imagine's browser UI: a TanStack Start app built in SPA mode. The build prerenders the root shell to `_shell.html` and writes the client to `../internal/webui/dist`, which the Go binary embeds (`internal/webui`) and serves from a local server that one CLI command starts for one page. No JavaScript server runs, so the app has no server functions or server routes; every call goes to the Go server's `/api`.

Same stack as create-at3ch-app: Bun, Vite+ (`vp`), TypeScript 7, Tailwind v4, shadcn on Base UI (`base-luma`), TanStack Router and Query, the React Compiler. Bun only: never npm or npx.

## Layout

| Path | What |
|---|---|
| `src/routes/` | File-based routes. `/mask` is the `--mask` editor; `/sign-in` follows `imagine providers add openai login` to its end; `/` explains that pages open from the CLI. `src/routeTree.gen.ts` is generated: never edit it. |
| `src/features/<name>/` | One folder per page's feature: its API calls, hooks for its logic (`use-*.ts`), and components. Parts two of its components share go in their own file, not in one of the two. |
| `src/components/ui/` | shadcn components (preset `b1VlIugq`, base-luma). Add with `bunx --bun shadcn@latest add <name>`; never hand-edit, so `add --overwrite` and `shadcn apply` stay safe. |
| `src/components/brand/` | The brand over them: `Button` (primary, secondary, neutral, subtle, danger, ghost: colour and type only, the preset's shape and sizes), `CopyButton`, `Chip`, `StatusPill`, `ToolPill`, `Mark`/`Wordmark` (md, lg). Use these in pages, not the ui ones directly, where a brand version exists. |
| `src/app.css` | The stylesheet entry: imports the preset's `styles.css`, then `brand.css`, so Tailwind compiles both as one. |
| `src/styles.css` | The preset's tokens. Owned by `shadcn apply`; don't edit. |
| `src/brand.css` | The brand: fonts, palette (`violet`, `lime`, `pink`, `green`, `ink`), theme roles (`stage`, `raised`, `contrast`, `signal`, `soft`) for light and dark, and the few `data-slot` part styles no className reaches. |
| `src/lib/api.ts` | The `/api` client. The session token arrives in the URL fragment and goes back as a bearer header. |
| `scripts/reproducible-shell.ts` | Pins the shell's one timestamp so builds are byte-for-byte reproducible. |

## Commands

`bun run dev` · `bun run check` · `bun run fix` · `bun run test` · `bun run build` (also `just web-dev`, `just web-check`, `just web-build` from the repo root).

## Conventions

- The brand starts from the Paper file "imagine-cli" (Brand page): dark is the Paper system, light is derived from it. Lime is a fill (ink text on it), never text on light; accent text uses `text-signal`, lime on dark and violet on light. Use theme roles (`bg-stage`, `bg-raised`, `bg-contrast`) instead of hard-coded greys.
- The preset owns shape and spacing: keep its radius scale and component sizes, and use Tailwind's spacing and type scales rather than pixel values. Tall cards take `rounded-lg`, not the pill radii. The brand is flat: `brand.css` unsets the shadow scales, so add no shadows.
- The preset's `styles.css` imports Figtree, which the brand replaces; `vite.config.ts` aliases that import to an empty sheet so the font doesn't ship.
- Effects only sync with something outside React; data the page shows comes through TanStack Query, events go in handlers or mutations. Show image Blobs with `BlobImage` (its ref callback creates the object URL and its cleanup revokes it) rather than storing URLs.
- Restyle a vendored component through its `className` (cn resolves conflicts in the caller's favour; repeat any `dark:` variant the component sets), or a brand wrapper; fall back to a scoped `data-slot` rule in `brand.css` only for parts with no className.

- Finish with `bun run check` and `bun run test` passing, then `bun run build` and commit `internal/webui/dist`: the release workflow fails when the committed build is stale.
- A new page is a route plus a Go handler mounted under `/api` by the command that opens it (see `internal/maskeditor`). A page whose address is fixed, such as an OAuth redirect, takes `webui.New` on the caller's listeners and `Handle` for the route outside `/api` (see `providers/openai/subscription_login.go`). Keep everything the page shows reachable from the API; the page holds no secrets.
- Working on a page against a real session: run `IMAGINE_WEB_PORT=5174 IMAGINE_WEB_DEV_URL=http://localhost:3000 IMAGINE_NO_BROWSER=1 imagine -i image.png --mask`, then open the printed URL; `bun run dev` proxies `/api` to port 5174.
