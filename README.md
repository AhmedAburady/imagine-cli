<img src=".assets/cover.jpg" alt="imagine: Prompt. Iterate. Automate." width="100%" />

<h1 align="center">Imagine-cli</h1>

<p align="center"><a href="https://imagine-cli.com"><img src="https://img.shields.io/badge/website-imagine--cli.com-DFFF2E?style=flat-square&labelColor=1E1E1E" alt="Website" /></a> <a href="https://imagine-cli.com/docs"><img src="https://img.shields.io/badge/docs-read-DFFF2E?style=flat-square&labelColor=1E1E1E" alt="Docs" /></a> <a href="https://github.com/AhmedAburady/imagine-cli/releases"><img src="https://img.shields.io/github/v/release/AhmedAburady/imagine-cli?label=release&color=DFFF2E&style=flat-square&labelColor=1E1E1E" alt="Release" /></a> <a href="https://go.dev/"><img src="https://img.shields.io/badge/go-1.27-DFFF2E?style=flat-square&labelColor=1E1E1E" alt="Go" /></a> <a href="LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-DFFF2E?style=flat-square&labelColor=1E1E1E" alt="License" /></a></p>

imagine makes and edits images from your terminal. Write a prompt and you get an image file. Add a photo with `-i` and the same command edits it instead. It works with Google's Nano Banana models, through Gemini or Vertex AI, and with OpenAI's GPT Image models, using an API key or your ChatGPT plan.

## Install

On macOS, or Linux with Homebrew:

```bash
brew install AhmedAburady/tap/imagine
```

On Linux or macOS without Homebrew. The script checks the download against its SHA-256 checksum before installing:

```bash
curl -fsSL https://imagine-cli.com/install.sh | sh
```

With Go 1.27.5 or later, on any platform:

```bash
go install github.com/AhmedAburady/imagine-cli/cmd/imagine@latest
```

For Windows downloads, checksums and building from source, see [Installation](https://imagine-cli.com/docs/installation).

## Quick start

Add a provider. This uses a Gemini key from [Google AI Studio](https://aistudio.google.com/app/apikey):

```bash
imagine providers add gemini --api-key AIza-your-key
```

To use your ChatGPT plan instead, sign in with OpenAI:

```bash
imagine providers add openai login
```

Make an image:

```bash
imagine -p "a cyberpunk city at night with neon lights" -f city.png
```

Edit it by passing it back in:

```bash
imagine -p "make it winter with heavy snow" -i city.png -f city_winter.png
```

Upscale the result to 4K (Gemini and Vertex AI):

```bash
imagine upscale -i city_winter.png -s 4K
```

## What you can do

- **Make many at once.** `-n 10` makes ten variations in parallel. A [batch file](https://imagine-cli.com/docs/guides/batch-files) runs dozens of different jobs, across providers, in one command.
- **Build prompts from files.** Repeat `-p` to combine a saved style with a one-off line, as in `-p style.md -p "at night"`.
- **Edit only part of a picture.** With Nano Banana 3, `--mask` opens a small editor in your browser where you paint the area to change. Scripts can pass a mask image with `--mask-file`.
- **Save your flags as recipes.** A recipe is the flags you'd type, with or without a prompt, for `imagine`, `upscale` or `describe`. `--recipe depth` turns a photo into a depth map, and `layers` and `normals` split an image into layers or map its surfaces. `imagine recipe edit` saves your own, and `imagine recipe update` fetches new official ones.
- **Upscale, describe and read back prompts.** `imagine upscale` enlarges up to 8K, `imagine describe` turns a picture into a prompt you can reuse, and `imagine metadata` shows the prompt saved in a PNG.
- **Keep keys out of your config.** Credentials can be API keys, environment variables (`${VAR}`), 1Password references (`op://`), Vertex AI default credentials or your ChatGPT sign-in.

`imagine docs` opens the documentation in your browser.

## Use it from an AI agent

The repo ships a skill that teaches coding agents such as Claude Code, Cursor, Codex and Gemini CLI how to run imagine. Install it with:

```bash
npx skills add AhmedAburady/imagine-cli
```

With Bun:

```bash
bunx skills add AhmedAburady/imagine-cli
```

With pnpm:

```bash
pnpm dlx skills add AhmedAburady/imagine-cli
```

The installer asks which agents you use. Agents that read docs over HTTP can also fetch [llms.txt](https://imagine-cli.com/llms.txt), or any docs page with `.md` added to its URL. More in [AI agent skill](https://imagine-cli.com/docs/agent-skill).

## Documentation

- [Quick start](https://imagine-cli.com/docs/quick-start)
- [Configuration and credentials](https://imagine-cli.com/docs/configuration)
- [Guides](https://imagine-cli.com/docs/guides/generate): generating, editing, batch files, upscaling, describing and scripting
- [Providers](https://imagine-cli.com/docs/providers): Gemini, Vertex AI and OpenAI
- [Commands](https://imagine-cli.com/docs/commands/imagine)
- [Troubleshooting](https://imagine-cli.com/docs/troubleshooting)

## Contributing

The repo uses [just](https://just.systems) with Go 1.27.5 and Bun. Install the Go modules and the `web/` and `site/` packages:

```bash
just setup
```

Before opening a pull request, run everything a release checks (Go tests and lint, the web UI and the site):

```bash
just check
```

`just` lists every recipe. With [Worktrunk](https://worktrunk.dev), `.config/wt.toml` runs `just setup` in each new worktree and `just check` before a merge.

[Contributing](https://imagine-cli.com/docs/contributing) covers building, testing and the web UI. A new provider is one package under `providers/` and one import in `providers/all/all.go`; [Docs/adding-a-provider.md](Docs/adding-a-provider.md) walks through it.

## License

[AGPL-3.0](LICENSE)
