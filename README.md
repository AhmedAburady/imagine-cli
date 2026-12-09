<div align="center">

<img src=".assets/imagine.png" alt="imagine" width="180" />

# Imagine-cli

[![Go Version](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/AhmedAburady/imagine-cli?include_prereleases)](https://github.com/AhmedAburady/imagine-cli/releases)

</div>

---

imagine puts the best image models in your terminal. Type a prompt, get an image file. Add a photo and the same command edits it. It works with Google's Nano Banana models (via Gemini or Vertex AI) and OpenAI's GPT-Image models.

Full documentation: **[imagine-cli.com](https://imagine-cli.com)**.

## Install

```bash
# macOS (and Linux with Homebrew)
brew install AhmedAburady/tap/imagine

# Linux and macOS (install script with SHA-256 verification)
curl -fsSL https://imagine-cli.com/install.sh | sh

# Go 1.27.5+
go install github.com/AhmedAburady/imagine-cli/cmd/imagine@latest
```

Windows downloads, checksums, and building from source: **[Installation docs](https://imagine-cli.com/docs/installation)**.

## Quick start

```bash
# 1. Add a provider (or `openai login` to use your ChatGPT plan)
imagine providers add gemini --api-key AIza-your-key

# 2. Generate an image
imagine -p "a cyberpunk city at night with neon lights" -f city.png

# 3. Edit with a reference photo
imagine -p "make it winter with heavy snow" -i city.png -f city_winter.png

# 4. Upscale to 4K (Gemini / Vertex)
imagine upscale -i city_winter.png -s 4K

# 5. Run many jobs in parallel from a YAML or JSON batch file
imagine -p scenes.yaml -o ./out
```

## What it does

- **Generate and edit in one command.** `-p` generates; adding `-i` edits with single images, multiple references, or folders.
- **Make many at once.** `-n 10` creates ten variations concurrently. Write a [batch file](https://imagine-cli.com/docs/guides/batch-files) to run dozens of different jobs across providers in parallel.
- **Compose prompts from files.** Repeat `-p` to mix reusable style snippets with one-off text (`-p style.md -p "at night"`).
- **Paint targeted masks.** Open a local browser editor with `--mask` on Nano Banana 3, or pass `--mask-file` in scripts.
- **Upscale, describe, and inspect metadata.** `imagine upscale` enlarges images up to 8K. `imagine describe` turns an image into a reusable style prompt. `imagine metadata` reads the prompt stored in a PNG.
- **Flexible auth and secrets.** Use API keys, your ChatGPT plan (`imagine providers add openai login`), Vertex ADC, or `${VAR}` and 1Password (`op://`) references.

## Docs

- [Quick start](https://imagine-cli.com/docs/quick-start)
- [Configuration and credentials](https://imagine-cli.com/docs/configuration)
- [Guides (generate, edit, batch files, upscale, describe, scripting)](https://imagine-cli.com/docs/guides/generate)
- [Batch files](https://imagine-cli.com/docs/guides/batch-files)
- [Providers (Gemini, Vertex AI, OpenAI)](https://imagine-cli.com/docs/providers)
- [Command reference](https://imagine-cli.com/docs/commands/imagine)
- [Troubleshooting](https://imagine-cli.com/docs/troubleshooting)

## AI agent skill

Install the bundled skill for Claude Code, Cursor, Codex, Gemini CLI, Copilot, and other coding agents:

```bash
npx skills add AhmedAburady/imagine-cli
# or: bunx skills add AhmedAburady/imagine-cli
# or: pnpm dlx skills add AhmedAburady/imagine-cli
```

Details and machine-readable docs (`/llms.txt` and `.md` URLs): **[AI agent skill](https://imagine-cli.com/docs/agent-skill)**.

## Contributing

Build, test, and web UI instructions live in **[Contributing](https://imagine-cli.com/docs/contributing)**. Adding a new provider is one package under `providers/` plus one import in `providers/all/all.go`; see **[Docs/adding-a-provider.md](Docs/adding-a-provider.md)**.

## License

AGPL-3.0. See [LICENSE](LICENSE).
