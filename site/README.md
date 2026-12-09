# imagine-cli.com

The landing page and docs of imagine: TanStack Start, Fumadocs and Cloudflare Workers. See [AGENTS.md](AGENTS.md) for the layout and conventions.

```sh
bun install
bun run dev        # http://localhost:3000, docs at /docs
just check         # format, lint, typecheck
just test          # the built Worker in workerd, over HTTP
```

Pages live in `content/docs/`. Releases deploy the site; see `.github/workflows/release.yml`.
