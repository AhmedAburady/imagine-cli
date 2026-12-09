<div align="center">

<img src=".assets/imagine.png" alt="imagine" width="180" />

# Imagine-cli

[![Go Version](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/AhmedAburady/imagine-cli?include_prereleases)](https://github.com/AhmedAburady/imagine-cli/releases)

</div>

---

`imagine` is a Go CLI for generating, editing, upscaling, and describing images from your terminal using Google Gemini (Nano Banana 3, Nano Banana 2.1, Nano Banana Pro, Nano Banana 2 Lite), Vertex AI, and OpenAI (GPT-Image-2.5 Flare, Sunburst, and gpt-image-2). Read the full documentation at **[imagine-cli.com](https://imagine-cli.com)**.

## Install

```bash
# macOS (and Linux with Homebrew)
brew install AhmedAburady/tap/imagine

# Linux and macOS (install script with SHA-256 verification)
curl -fsSL https://imagine-cli.com/install.sh | sh

# Go 1.27.5+
go install github.com/AhmedAburady/imagine-cli/cmd/imagine@latest
```

Windows downloads, checksum verification, and source builds: **[Installation docs](https://imagine-cli.com/docs/installation)**.

## Quick start

```bash
# 1. Register a provider (or `openai login` to use your ChatGPT plan)
imagine providers add gemini --api-key AIza-your-key

# 2. Generate an image
imagine -p "a cyberpunk city at night with neon lights" -f city.png

# 3. Edit with a reference image
imagine -p "make it winter with heavy snow" -i city.png -f city_winter.png

# 4. Upscale to 4K (Gemini / Vertex)
imagine upscale -i city_winter.png -s 4K

# 5. Run many jobs in parallel from a YAML or JSON batch file
imagine -p scenes.yaml -o ./out
```

## What it does

- **Direct access to current models:** Nano Banana 3 (`nb3`), Nano Banana 2.1 (`flash`), Nano Banana Pro (`pro`), Nano Banana 2 Lite (`flash-lite`), GPT-Image-2.5 (`flare`, `sunburst`), and `gpt-image-2`.
- **Generate and edit in one command:** `-p` generates; adding `-i` (files, folders, or globs) switches to edit mode. Paint targeted regions in a local browser editor with `--mask` or pass a PNG mask with `--mask-file`.
- **Concurrent runs and batch files:** `-n 10` runs variations concurrently; `-p batch.yaml` runs mixed-provider jobs in parallel with up-front validation and a summary table.
- **Composable prompts:** repeat `-p` to join reusable prompt files and inline instructions (`-p style.md -p "at night" -p subject.md`).
- **Upscale, describe, and PNG metadata:** enlarge images up to 8K (`imagine upscale`), extract style prompts or JSON (`imagine describe`), and embed/read PNG metadata (`--embed-metadata` / `imagine metadata`).
- **Flexible auth and secrets:** platform API keys, ChatGPT OAuth sign-in (`imagine providers add openai login`), Vertex AI ADC, and lazy `${VAR}` or 1Password (`op://`) references in `~/.config/imagine/config.yaml`.

## Docs

- [Quick start](https://imagine-cli.com/docs/quick-start)
- [Configuration and credentials](https://imagine-cli.com/docs/configuration)
- [Guides: generate, edit, batch files, upscale, describe, scripting](https://imagine-cli.com/docs/guides/generate)
- [Batch file reference](https://imagine-cli.com/docs/guides/batch-files)
- [Providers: Gemini, Vertex AI, OpenAI](https://imagine-cli.com/docs/providers)
- [Command reference](https://imagine-cli.com/docs/commands/imagine)
- [Troubleshooting](https://imagine-cli.com/docs/troubleshooting)

## AI agent skill

Install the bundled skill for Claude Code, Cursor, Cline, Codex, Gemini CLI, Copilot, and other coding agents:

```bash
npx skills add AhmedAburady/imagine-cli
# or: bunx skills add AhmedAburady/imagine-cli
# or: pnpm dlx skills add AhmedAburady/imagine-cli
```

Details and machine-readable docs (`/llms.txt` and `.md` endpoints): **[AI agent skill](https://imagine-cli.com/docs/agent-skill)**.

## Contributing

Build, test, and web UI instructions live in the **[Contributing guide](https://imagine-cli.com/docs/contributing)**. Adding a new provider is one package under `providers/` plus one blank import in `providers/all/all.go`; see **[Docs/adding-a-provider.md](Docs/adding-a-provider.md)**.

## License

AGPL-3.0. See [LICENSE](LICENSE).
