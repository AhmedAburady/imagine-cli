<div align="center">

<img src=".assets/imagine.png" alt="imagine" width="180" />

# Imagine-cli

[![Go Version](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/AhmedAburady/imagine-cli?include_prereleases)](https://github.com/AhmedAburady/imagine-cli/releases)

</div>

---

## Table of contents

- [Why imagine](#why-imagine)
- [Installation](#installation)
  - [go install](#go-install)
  - [From source](#from-source)
  - [Pre-built binaries](#pre-built-binaries)
- [Configuration](#configuration)
  - [Schema](#schema)
  - [Provider resolution](#provider-resolution)
  - [Credentials](#credentials)
- [Quick start](#quick-start)
- [Batch runs and automation](#batch-runs-and-automation)
- [Usage](#usage)
  - [Common flags](#common-flags)
  - [Composable prompts](#composable-prompts)
  - [Metadata](#metadata)
  - [Gemini and Vertex](#gemini-and-vertex)
  - [OpenAI](#openai)
  - [Upscale](#upscale)
  - [Describe](#describe)
  - [Provider management](#provider-management)
- [Output formats](#output-formats)
- [AI agent skill](#ai-agent-skill)
- [Development](#development)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)
- [License](#license)

---

## Why imagine

The best image models out there — Nano Banana 3, Nano Banana 2.1, and GPT-Image-2.5 — are stuck behind web UIs. There's no official way to reach them from a terminal.

I built [banana-cli](https://github.com/AhmedAburady/banana-cli) first — a focused CLI for Google's image models. imagine is the next step: same idea, built to be extensible. One tool that can grow to support whatever good image models come next, across any provider.

- **The models that matter** — Nano Banana 3 (`gemini-nano-banana-3`), Nano Banana 2.1 (`gemini-nano-banana-2.1`), Nano Banana Pro (`gemini-3-pro-image`), Nano Banana 2 Lite (`gemini-3.1-flash-lite-image`), GPT-Image-2.5 Flare and Sunburst (`gpt-image-2.5-flare`, `gpt-image-2.5-sunburst`), and gpt-image-2. Direct API access, no middlemen.
- **Built for workflows** — pipe into scripts, run inside loops, chain with other CLI tools. Anywhere a command runs, imagine runs.
- **Concurrent generation** — `-n 10` fires off 10 images in one invocation. No clicking, no waiting for one to finish before starting the next.
- **Batch runs from a file** — `imagine -p batch.yaml` describes many jobs in one file: different prompts, different providers, different sizes. Every entry runs in parallel; validation is exhaustive before any HTTP fires; results land in a styled summary table. Built for scripts and CI.
- **Iterate fast** — tweak the prompt, rerun, compare. Generate multiple variations in one shot with `-n` and keep what works. The terminal loop is the creative loop.
- **Composable prompts** - `-p` is repeatable, so `-p style.md -p "at night" -p subject.md` concatenates reusable prompt files and one-off instructions into a single prompt. Keep a library of style/quality snippets and mix them per run.
- **Generate and edit in one command** — `-p "..."` generates; add `-i reference.png` and the same command switches to edit mode.
- **Use your ChatGPT subscription — no API key** — sign in with ChatGPT once (`imagine providers add openai login`) and generate on your ChatGPT plan (the backend runs its own `gpt-image-2-codex`). Prefer pay-as-you-go? Use a platform API key instead. Same `openai` provider, your choice.
- **One config file, no env vars** — set your keys once in `~/.config/imagine/config.yaml` and forget about it.
- **Extensible by design** — adding a new provider is one directory under `providers/` and one import line. As new models ship, imagine can keep up.

[↑ Back to top](#table-of-contents)

---

## Installation

### go install

Requires Go 1.27.5 or later.

```bash
go install github.com/AhmedAburady/imagine-cli/cmd/imagine@latest
```

This drops an `imagine` binary in `$GOBIN` (or `$GOPATH/bin`). Make sure that directory is on your `$PATH`.

### From source

```bash
git clone https://github.com/AhmedAburady/imagine-cli.git
cd imagine-cli
go build -o imagine ./cmd/imagine
./imagine --help
```

### Pre-built binaries

Download from [Releases](https://github.com/AhmedAburady/imagine-cli/releases):

| Platform | Architecture | Binary |
|---|---|---|
| macOS | Apple Silicon | `imagine-darwin-arm64` |
| macOS | Intel | `imagine-darwin-amd64` |
| Linux | x64 | `imagine-linux-amd64` |
| Linux | ARM64 | `imagine-linux-arm64` |
| Windows | x64 | `imagine-windows-amd64.exe` |
| Windows | ARM64 | `imagine-windows-arm64.exe` |

On macOS/Linux:
```bash
chmod +x imagine-darwin-arm64
mv imagine-darwin-arm64 /usr/local/bin/imagine
```

[↑ Back to top](#table-of-contents)

---

## Configuration

imagine reads one file. Location depends on your OS:

| OS | Path |
|---|---|
| Linux / macOS / *BSD | `~/.config/imagine/config.yaml` |
| Windows | `%AppData%\imagine\config.yaml` (typically `C:\Users\<you>\AppData\Roaming\imagine\config.yaml`) |

Both `config.yaml` and `config.yml` extensions are accepted. You can edit the file by hand OR use `imagine providers add <name>` / `providers use` / `providers select` — both paths preserve your comments and formatting.

> macOS note: imagine intentionally uses `~/.config/imagine/` rather than `~/Library/Application Support/imagine/`. The XDG-style path has no spaces, is easy to browse, and plays nicely with dotfiles repos.

### Schema

```yaml
default_provider: gemini              # image-generation default
vision_default_provider: openai       # optional — describe default, falls back to default_provider

providers:
  gemini:
    api_key: AIza-your-key-here
    vision_model: gemini-4-neon   # optional — defaults to gemini-4-neon

  openai:                             # two auth methods — pick one (see Credentials)
    auth_method: api_key              # "api_key" or "subscription" (ChatGPT sign-in)
    api_key: sk-your-openai-key-here  # only for auth_method: api_key
    vision_model: gpt-6.1-sol             # optional — defaults to gpt-6.1-sol

  vertex:
    gcp_project: your-gcp-project-id
    location: global                  # optional, defaults to "global"; nb3, flash and upscale run only here
    vision_model: gemini-4-neon
```

| Field | Required | Notes |
|---|---|---|
| `default_provider` | No | Provider used for image generation when `--provider` is omitted. Defaults to the first provider under `providers:` (alphabetical). |
| `vision_default_provider` | No | Provider used for `imagine describe` when `--provider` is omitted. Falls back to `default_provider` when empty. |
| `providers.gemini.api_key` | Yes | Google AI Studio API key. |
| `providers.openai.auth_method` | No | `api_key` (default) or `subscription`. Picks how the `openai` provider authenticates — see [Credentials](#openai-api-key-or-chatgpt-subscription). Inferred from the presence of `api_key` when omitted. |
| `providers.openai.api_key` | For `api_key` | OpenAI platform API key. Not needed (or read) when `auth_method: subscription`. |
| `providers.gemini.store` | No | `false` keeps generate and describe requests out of the Gemini API's Logs and Datasets. Unset follows the project setting (new paid projects log requests by default since 2026-10-26). |
| `providers.vertex.gcp_project` | Yes | GCP project id with the Vertex AI API enabled. |
| `providers.vertex.location` | No | Vertex region. Defaults to `global`. `nb3` (Nano Banana 3) and `flash` (Nano Banana 2.1) run only in `global`; the describe default `gemini-4-neon` runs in `global`, `us` and `eu`. |
| `providers.<name>.vision_model` | No | Model `imagine describe` uses for that provider. Defaults are `gemini-4-neon` (gemini and vertex), and `gpt-6.1-sol` (openai — same on both auth methods). |

Older configs that nested Vertex credentials under `provider_options:` still load — they're auto-migrated to flat on the next `imagine providers` write.

### Provider resolution

The active provider is resolved per-invocation with this precedence:

```
--provider <name>          # CLI flag — highest priority
  ↓
default_provider           # config.yaml
  ↓
first under providers:     # alphabetical
  ↓
error (no provider configured)
```

### Credentials

Easiest path — use `providers add` (interactive form in a terminal, non-interactive via flags):

```bash
imagine providers add gemini --api-key AIza-your-key
imagine providers add openai --api-key sk-your-key
imagine providers add vertex --gcp-project your-gcp-project-id
```

Or edit `config.yaml` by hand (shape above). Either way:

- **Gemini** — get a free API key from [Google AI Studio](https://aistudio.google.com/app/apikey).
- **OpenAI** — an API key, **or** your ChatGPT subscription — see [below](#openai-api-key-or-chatgpt-subscription).
- **Vertex AI** — no key. Two steps on the machine first:
  1. A GCP project with the Vertex AI API enabled.
  2. `gcloud auth application-default login` — imagine uses Application Default Credentials.

#### OpenAI: API key or ChatGPT subscription

The `openai` provider supports two **mutually-exclusive** auth methods, chosen when you add it. Same models, same flags — only the billing and credential differ.

| | API key | ChatGPT subscription |
|---|---|---|
| Billed to | OpenAI Platform (pay-as-you-go) | your ChatGPT **Plus / Pro / Team** plan |
| Credential | `sk-…` key in `config.yaml` | OAuth token from "Sign in with ChatGPT" |
| Setup | `imagine providers add openai --api-key sk-…` | `imagine providers add openai login` (opens your browser) |

Run `imagine providers add openai` with no arguments for an interactive picker:

```
How do you want to authenticate?
  › API key
    ChatGPT plan (Codex sign-in)
```

- **`login`** runs a one-time browser sign-in (OAuth/PKCE on a `localhost` callback). The tokens are cached in a separate `0600` file — `~/.config/imagine/openai-subscription-auth.json` — never in `config.yaml`, and refreshed silently. Your config stanza is just `auth_method: subscription`.
- Switch methods anytime by re-running `imagine providers add openai` (or editing `auth_method:`). You can keep both credentials in the stanza; only the active method's is ever read.
- The subscription route uses the Codex image endpoints on OpenAI's ChatGPT backend, not the public `/v1/images` API. That backend picks the image model and the output size itself (the prompt steers the aspect), whatever `-m` and `-s` say, and accepts only `-q low|medium|high|auto`. It rides an endpoint OpenAI hasn't published for third parties, so treat it as **best-effort**. If it ever stops working, the API-key method is the stable fallback.

#### Secret references — keep plaintext out of `config.yaml`

Any string value under `providers:` may be a reference instead of a literal. References resolve lazily, per provider, only when that provider is about to be used — so `imagine providers`, `--help`, and other read-only commands never trigger an `op` lookup or 1Password prompt.

```yaml
providers:
  gemini:
    api_key: "${GEMINI_API_KEY}"               # environment variable
  openai:
    api_key: "op://Personal/OpenAI/api_key"    # 1Password CLI
```

- `${VAR}` is the only env syntax recognised — `$$`, lone `$`, and `$VAR` (no braces) pass through verbatim, so an API token containing literal `$` characters survives unchanged. Missing variables are a hard error; imagine will not silently fall back to an empty key.
- `op://...` shells out to the [1Password CLI](https://developer.1password.com/docs/cli/) (`op read --no-newline`). Install `op` once, sign in, and references resolve transparently. Compose with env vars: `op://Personal/${ITEM}/api_key`. The lookup waits up to 120s in a terminal (so a Touch ID / approval prompt has time to complete) and 15s in non-interactive / CI contexts (where no one can approve a prompt). Ctrl+C cancels it immediately. Only the active provider's secrets are resolved — and only the active OpenAI auth method's — so an unused reference is never fetched.
- Literal values keep working unchanged — no flag, no migration.

[↑ Back to top](#table-of-contents)

---

## Quick start

```bash
imagine -p "a cyberpunk city at night with neon lights"
```

Uses `default_provider` from your config, writes a timestamped PNG to the current directory.

```bash
imagine -p "make it winter" -i city.png --provider openai
```

Switches to OpenAI for this invocation and uses `/v1/images/edits` because `-i` was passed.

[↑ Back to top](#table-of-contents)

---

## Batch runs and automation

Hand `-p` a YAML, YML, or JSON file and imagine runs every entry in parallel — different prompts, different providers, different sizes — in one command. Built for scripts, CI, and reproducible image sets.

```yaml
# scenes.yaml
hero:
  prompt: "A samurai at dusk, cinematic"
  provider: openai
  size: 1024x1024
  quality: high

panorama:
  prompt: "Mountain panorama at sunset"
  provider: gemini
  model: pro
  size: 4K
  aspect-ratio: 21:9

product_iterations:
  prompt: "Minimalist coffee shop logo"
  provider: openai
  count: 3
```

```bash
imagine -p scenes.yaml -o ./out
```

Output:

```
╭───────────────────┬──────────┬────────────────────────────┬────────┬───────┬────────╮
│ ENTRY             │ PROVIDER │ MODEL                      │ IMAGES │ TIME  │ STATUS │
├───────────────────┼──────────┼────────────────────────────┼────────┼───────┼────────┤
│ hero              │ openai   │ gpt-image-2.5-flare        │ 1/1    │ 14.2s │ ok     │
│ panorama          │ gemini   │ gemini-3-pro-image         │ 1/1    │ 18.7s │ ok     │
│ product_iterations│ openai   │ gpt-image-2.5-flare        │ 3/3    │ 12.1s │ ok     │
╰───────────────────┴──────────┴────────────────────────────┴────────┴───────┴────────╯

Done: 5 success, 0 failed across 3 entries (18.7s)
Output: /abs/path/out
```

- **One file, many jobs** — every entry runs in its own goroutine, in parallel; each has its own prompt, provider, model, count.
- **Mix providers in one run** — different entries can target different providers in the same file. CLI flags act as defaults; entry values override.
- **Schema is just CLI flag names** — every key inside an entry is the long name of an `imagine` flag (`prompt`, `provider`, `model`, `size`, `quality`, `count`, `filename`, `input`, `replace`, …). Nothing new to learn.
- **Up-front, exhaustive validation** — schema errors, model-level rule violations (`thinking` against gemini's `pro` model), missing references, and filename collisions all surface in one report before any HTTP call. No half-run batches.
- **JSON works too** — same shape, swap `.yaml` for `.json`. List form (`- prompt: "..."`) supported alongside map form.
- **Composable prompts per entry** - `prompt:` also takes a list (`prompt: [style.md, "at night"]`), concatenated exactly like repeated `-p`. Paths resolve against the batch file's directory; `separator:` overrides `--separator` for that entry.

Full schema, every parameter, error/fix table, and worked examples (mixed providers, edit mode, JSON form, multi-line prompts): **[Docs/batch-files.md](Docs/batch-files.md)**.

[↑ Back to top](#table-of-contents)

---

## Usage

### Common flags

These flags work with any provider:

| Flag | Long | Description | Default |
|---|---|---|---|
| `-p` | `--prompt` | Prompt text, plain prompt-file path, or YAML/JSON [batch-file](#batch-runs-and-automation) path. Repeatable: parts are [concatenated](#composable-prompts) in order | *required* |
|  | `--separator` | Text joining repeated `-p` parts (`\n`, `\t` escapes interpreted) | `\n\n` |
| `-o` | `--output` | Output directory | `.` |
| `-f` | `--filename` | Output filename. Extension (`.png`/`.jpg`/`.webp`) drives the image format. With `-n >1`, filenames get `_N` suffixes. | auto |
| `-n` | `--count` | Number of images (1–20) | `1` |
| `-i` | `--input` | Reference image or folder, repeatable; presence flips the command into edit mode | — |
| `-r` | `--replace` | Use the input filename for output (single `-i` file only) | `false` |
|  | `--embed-metadata` | Embed generation details (prompt, model, provider, references) into PNG output | `false` |
|  | `--max-parallel` | Cap concurrent provider requests (`-n` runs and batch files) | `0` (unlimited) |
|  | `--provider` | Override the active provider for this invocation | config |
| `-v` | `--version` | Print version | — |
| `-h` | `--help` | Show provider-aware help | — |

Provider-specific flags live with each provider below. When you set a flag that the active provider doesn't support, imagine errors out clearly and tells you which provider *does* support it.

### Composable prompts

`-p` is repeatable. Every value is resolved on its own - a file path becomes its trimmed contents, anything else stays literal text - and the results are concatenated in the order given, separated by a blank line.

```bash
# a reusable style file, a one-off instruction, and the subject
imagine -p prompts/style.md -p "Make it night time." -p prompts/lighthouse.md
```

That turns prompt files into building blocks: keep `style.md`, `quality.md`, and `negative.md` in a folder and mix them per run, or have a script assemble the parts. Files and literal text can be mixed freely, and an empty `-p ""` is skipped so `-p "$EXTRA"` is safe in a script.

**`--separator`** controls the joining text. `\n`, `\t`, `\r` escapes are interpreted, so any shell can pass control characters:

```bash
imagine -p style.md -p subject.md --separator "---"      # style.md \n---\n subject.md
imagine -p "a cat" -p "in space" --separator " | "       # a cat | in space
imagine -p a.md -p b.md --separator '\n=== NEXT ===\n'   # exact placement
```

A separator with no newline of its own and no surrounding whitespace is placed on its own line, since a bare token like `---` reads as a block divider. Pad it (`" | "`) or write the newlines yourself to control placement exactly. An empty `--separator ""` is rejected: a single space is the minimum, so parts never weld together silently.

Batch files can't be concatenated: a `.yaml` / `.yml` / `.json` path describes whole runs, so it has to be the only `-p`. Entries inside a batch file compose the same way - see [Docs/batch-files.md](Docs/batch-files.md).

### Metadata

Embed generation details into your output, or read them back.

**Embed** — pass `--embed-metadata` during generation. If the output format is `.png`, imagine writes the prompt, model, provider, and reference images into the file as standard `iTXt` text chunks. (No-op for `.jpg` / `.webp`; a warning is printed if metadata was requested but skipped.)

```bash
imagine -p "cyberpunk city" --embed-metadata -f city.png
```

**Read** — use the `metadata` subcommand to extract those tags from one or more PNGs.

```bash
imagine metadata city.png
```

Flags let you print only specific raw values, one per line, for easy piping into scripts:
```bash
imagine metadata city.png --prompt
imagine metadata city.png --model --provider
imagine metadata city.png --reference-image
```

In [batch mode](#batch-runs-and-automation), set `embed-metadata: true` per entry:
```yaml
hero:
  prompt: "A samurai at dusk"
  provider: openai
  embed-metadata: true
```

### Gemini and Vertex

Models and flags are shared between Gemini (direct REST) and Vertex (Gemini via GCP).

| Flag | Long | Description | Default |
|---|---|---|---|
| `-m` | `--model` | `nb3` (Nano Banana 3), `flash` (Nano Banana 2.1), `pro` (Nano Banana Pro), or `flash-lite` (aliases; or full ID) | `nb3` |
| `-s` | `--size` | `1K`, `2K`, `4K`, or `8K` (`8K`: `nb3` only; `flash-lite`: `1K` only) | `1K` |
| `-a` | `--aspect-ratio` | 14 values: `1:1`, `1:4`, `1:8`, `2:3`, `3:2`, `3:4`, `4:1`, `4:3`, `4:5`, `5:4`, `8:1`, `9:16`, `16:9`, `21:9` | Auto |
| `-g` | `--grounding` | Google Search grounding (not on `flash-lite`) | `false` |
| `-t` | `--thinking` | `minimal`, `medium` or `high` (not on `pro`; `medium`: `nb3` and `flash` only) | Auto |
| `-I` | `--image-search` | Image Search grounding (`nb3` and `flash`) | `false` |
|  | `--background` | `auto`, `opaque`, `transparent` (`nb3` only; `transparent`: png output only) | `auto` |
|  | `--svg` | Also save an editable layered SVG next to its PNG preview (`nb3` only; not with `-g`/`-I`) | `false` |
|  | `--mask` | Paint what to change on the `-i` image in your browser, with a prompt per region (`nb3` only) | — |
|  | `--mask-file` | Edit only the white area of this PNG mask, the `-i` image's size (`nb3` only) | — |

Nano Banana 3 can also split an image into layers, cut objects out onto transparent backgrounds, and draw depth or surface-normal maps: ask for it in the prompt and pass the image with `-i`. When one call returns several images imagine saves them all: `layers.png`, `layers_part2.png`, `layers_part3.png`, and the results table lists each file.

**Examples**

```bash
# Multi-image generation
imagine -p "a sunset" -n 3 -s 2K -a 16:9

# 8K poster with deep thinking
imagine -p "an isometric city poster with tiny readable shop signs" -s 8K -t high -a 16:9

# Transparent asset
imagine -p "a brass compass game icon" --background transparent -s 2K

# Split a photo into layers
imagine -p "Decompose this image into 3 full-canvas layers: (1) the inpainted background, (2) the teapot on transparent, (3) the cup on transparent" -i photo.png -a 4:3 -t high -f layers.png

# Editable layered SVG (writes poster.svg and poster.png)
imagine -p "a mid-century jazz poster titled PARIS JAZZ 2026" --svg -a 3:4 -f poster.png

# Flash model with high thinking
imagine -p "futuristic city" -m flash -t high

# Flash-lite: fastest and cheapest, 1K only
imagine -p "die-cut sticker of an avocado" -m flash-lite -a 1:1

# Ultra-wide banner
imagine -p "a mountain range panorama" -m flash -a 8:1

# Edit a photo, keep its filename
imagine -p "add rain" -i photo.png -r

# Image Search grounding
imagine -p "cat wearing a hoodie" -I
```

**Mask editing**

`--mask` opens a small editor in your browser on the `-i` image: paint the area to change, describe it, add more regions with their own prompts, and press Generate. The result shows in the page with a before/after slider (or the Before and After tabs) and is saved like any other output. Everything outside the painted area is kept.

Each saved file has **Copy path** and **Edit**: Edit keeps going on that result, so you paint new regions on it and generate again. **Edit the original** starts over on the image you opened. Each round saves its own file (`edited.png`, then `edited_v2.png`, `edited_v3.png`, ...), and the page lists the earlier ones. Press **Done** to finish; closing the tab ends the session too, and reloading it picks up where it was.

```bash
imagine -i photo.png --mask                       # paint and describe in the browser
imagine -i photo.png --mask -p "a terracotta mug" # prefills the first region's prompt
imagine -i photo.png --mask-file mask.png -p "a terracotta mug"   # scripts and batch files
```

- The mask edit keeps the image's own size and shape, so `-s 4K`/`8K` and `-a` are refused; upscale the result with `imagine upscale`.
- The base image must be opaque and about 512x512 to 2048x2048. The editor scales a larger image down for you; with `--mask-file`, scale it first.
- Google takes one mask per edit, so several regions run one after another, each on the previous result: one call per region.
- A mask file is a PNG of the image's size: white is edited, black is kept.
- The editor's page is served from your machine only, for that one command, behind a one-time token. Set `IMAGINE_NO_BROWSER=1` to print its URL instead of opening a browser (SSH sessions, agents).

**Vertex** — same flags, add `--provider vertex`:

```bash
imagine -p "a sunset" --provider vertex -n 3
```

Vertex serves `nb3` and `flash` from the `global` location only. Nano Banana 3 has no Gemini API free tier.

### OpenAI

Defaults to `gpt-image-2.5-flare`. The flags below are identical whether you authenticate with an API key or a [ChatGPT subscription](#openai-api-key-or-chatgpt-subscription); only the billing and endpoint differ.

| Flag | Long | Description | Default |
|---|---|---|---|
| `-m` | `--model` | `flare` (`gpt-image-2.5-flare`), `sunburst` (`gpt-image-2.5-sunburst`), `image2` (`gpt-image-2`) | `flare` |
| `-s` | `--size` | `1K` / `2K` / `4K` shorthand, `auto`, or raw `WxH` (e.g. `1536x1024`) | `auto` |
| `-q` | `--quality` | `low`, `medium`, `high`, `auto`; plus `xhigh`, `max` on the 2.5 models | `auto` |
|  | `--compression` | 0–100 (jpeg/webp only) | `100` |
|  | `--moderation` | `auto`, `low` | `auto` |
|  | `--background` | `auto`, `opaque`, `transparent` (`transparent`: png/webp output only) | `auto` |

**Size shorthand**

| Short | Dimensions |
|---|---|
| `1K` | `1024x1024` |
| `2K` | `2048x2048` |
| `4K` | `3840x2160` |
| `auto` | model picks (default) |

**Popular raw dimensions**

| Dimensions | Shape |
|---|---|
| `1024x1024` | square |
| `1536x1024` | landscape |
| `1024x1536` | portrait |
| `2048x2048` | 2K square |
| `2048x1152` | 2K landscape |
| `3840x2160` | 4K landscape |
| `2160x3840` | 4K portrait |

Any `WxH` is accepted if: edge ≤ 3840px, both multiples of 16, long:short ≤ 3:1, total pixels 655,360–8,294,400. The same rule applies in edit mode (`-i`); a size outside it is rejected before the API call.

**Output format** — inferred from `-f` extension:
- `-f cat.png` → API returns PNG
- `-f cat.jpg` → API returns JPEG directly (no local re-encode)
- `-f cat.webp` → API returns WebP (API key only; a ChatGPT sign-in returns PNG, so `.webp` is refused)

**Examples**

```bash
# Fast draft
imagine -p "a red apple" --provider openai -q low

# Batched — one API call returns 3 images (MaxBatchN=10)
imagine -p "logo variants" --provider openai -n 3

# 4K landscape, high quality, JPEG output
imagine -p "hero banner" --provider openai -s 3840x2160 -q high -f hero.jpg

# Edit with a reference
imagine -p "make it winter" --provider openai -i photo.png

# JPEG with reduced file size
imagine -p "thumbnail" --provider openai -f thumb.jpg --compression 70

# Less restrictive moderation for legitimate prompts
imagine -p "medical illustration of a heart" --provider openai --moderation low
```

### Upscale

`imagine upscale` enlarges existing images to `2K`, `4K` or `8K` with Nano Banana 3, keeping their composition and aspect ratio. There is no prompt: the model adds detail on its own. Gemini and Vertex only.

```bash
imagine upscale -i <image-or-folder> [flags]
```

| Flag | Description | Default |
|---|---|---|
| `-i` | Image file or folder, repeatable (required) | — |
| `-s` | `2K`, `4K` or `8K` | `2K` |
| `-o` | Output folder | `.` |
| `-f` | Output filename, one input only (`.jpg` gives JPEG) | `<name>_<size>.png` |
| `--provider` | `gemini` or `vertex` | config default |
| `--embed-metadata` | Store the model and provider in the PNG | `false` |
| `--max-parallel` | Cap concurrent provider calls | unlimited |

```bash
imagine upscale -i photo.png -s 4K                # writes photo_4K.png
imagine upscale -i ./shots/ -o ./big              # every image in the folder, at 2K
imagine upscale -i photo.png -s 8K -f poster.png  # pick the name
```

Up to 14 images go in one call; more are split across parallel calls. Every input is checked before any call: each side 16 to 16,384 px, at most 8192x8192, and a ratio between 1:8 and 8:1. `8K` needs at least a 2K input (more than 2,048 tiles of 32x32 px, or a long side of 4,096 px); for a smaller image, upscale it to `2K` first and then run `-s 8K` on the result. Output is billed at the size actually produced, from $0.05 at 2K to $0.34 at 8K.

### Describe

Analyze an image and produce a style description usable as a generation prompt. Works across all three providers — each picks its own vision model.

```bash
imagine describe -i <image-or-folder> [flags]
```

| Flag | Description | Default |
|---|---|---|
| `-i` | Input image or folder (required) | — |
| `-o` | Output file path | stdout |
| `-p` | Custom instruction (replaces default) | — |
| `-a` | Additional context prepended to the default instruction | — |
| `-m` | Override the provider's vision model for this invocation | config / provider default |
| `-e` | Reasoning effort (gemini/vertex: `low`, `medium`, `high`, `xhigh`; openai: `low`, `medium`, `high`, `xhigh`) | `medium` |
| `--provider` | Override the describer provider for this invocation | — |
| `--json` | Emit structured JSON (`StyleAnalysis` schema) | `false` |
| `--show-instructions` | Print the built-in prompts for the active describer and exit | `false` |

**Provider resolution** for describe:

```
--provider <name>          # CLI flag — wins
  ↓
vision_default_provider    # config.yaml
  ↓
default_provider           # config.yaml
  ↓
first describer-capable provider configured
  ↓
error
```

Default vision models per provider:

| Provider | Default | Override |
|---|---|---|
| gemini | `gemini-4-neon` | `providers.gemini.vision_model` OR `-m <id>` |
| vertex | `gemini-4-neon` | `providers.vertex.vision_model` OR `-m <id>` |
| openai | `gpt-6.1-sol` (`gpt-6-luna` on a Free/Go ChatGPT sign-in) | `providers.openai.vision_model` OR `-m <id>` |

**Examples**

```bash
# Plain text, active describer (vision default → default)
imagine describe -i photo.jpg

# Structured JSON from a folder of style references
imagine describe -i ./styles/ --json -o style.json

# Per-invocation provider + model override
imagine describe -i photo.jpg --provider openai -m gpt-5.4

# See what instruction the active describer sends
imagine describe --show-instructions

# Custom instruction (replaces the built-in prompt entirely)
imagine describe -i photo.jpg -p "Rate this composition 1-10 and explain why"

# Extra context prepended to the built-in prompt
imagine describe -i photo.jpg -a "Focus on the lighting and color grading"
```

**Set a persistent describe default** different from the image-gen default:

```bash
imagine providers use openai --vision      # sets vision_default_provider
imagine providers select --vision          # interactive picker
```

### Provider management

Four subcommands cover inspection and configuration. Every write is atomic and preserves your file's comments.

| Command | Purpose |
|---|---|---|
| `imagine providers` | List configured providers with status pills and capability badges |
| `imagine providers show` | Same as bare `imagine providers` — explicit alias |
| `imagine providers add <name>` | Register credentials (interactive form in a TTY, flags otherwise) |
| `imagine providers use <name>` | Set `default_provider` |
| `imagine providers use <name> --vision` | Set `vision_default_provider` |
| `imagine providers select` | Interactive picker for `default_provider` |
| `imagine providers select --vision` | Interactive picker for `vision_default_provider` (filtered to describers) |

Listing output:

```
  PROVIDERS

  ●  gemini   ACTIVE   DEFAULT    generate  describe  upscale  mask
  ·  openai            VISION     generate  describe
  ·  vertex                       generate  describe  upscale  mask

  3 configured  ·  /Users/you/.config/imagine/config.yaml
```

Pills + badges:
- `●` green bullet — the currently-active image-gen provider
- `ACTIVE` — same info, explicit
- `DEFAULT` — matches `default_provider:` in config
- `VISION` — matches `vision_default_provider:` (only shown when it differs from `DEFAULT`)
- `NOT BUILT-IN` — a provider your config lists that this binary wasn't compiled with
- `generate` / `describe` / `upscale` / `mask` — the capabilities this provider implements (`imagine`, `imagine describe`, `imagine upscale`, and `--mask` / `--mask-file` edits)

`providers add <name> --help` shows the exact fields for each provider (api_key, vision_model, gcp_project, location as applicable). Non-TTY invocation with missing required fields errors with the exact flag names — deterministic output for scripts and CI.

OpenAI is multi-auth: `imagine providers add openai` opens an API-key / ChatGPT-subscription picker in a terminal. Headless, pick the method explicitly — `imagine providers add openai --api-key sk-…` or `imagine providers add openai login` (the latter still needs a browser for the OAuth round-trip). See [Credentials](#openai-api-key-or-chatgpt-subscription).

[↑ Back to top](#table-of-contents)

---

## Output formats

**Input** (reference images for edit mode): `.jpg`, `.jpeg`, `.png`, `.gif`, `.webp`

**Output** — driven by the `-f` filename extension:
- `.png` (default). The Gemini API returns JPEG for some models; imagine converts it so a `.png` file always holds PNG data.
- `.jpg` / `.jpeg`: for Gemini/Vertex, imagine converts PNG locally at quality 95 (JPEG passes through as is). For OpenAI, the API returns JPEG directly.
- `.webp`: OpenAI only. Gemini/Vertex reject it before any API call.

[↑ Back to top](#table-of-contents)

---

## AI agent skill

If you use an AI coding agent (Claude Code, Cursor, Cline, Codex, Amp, Gemini CLI, Copilot, and others), install the bundled imagine skill and your agent will know the whole tool — config file schema, provider resolution, flag ownership per provider, size matrix, error handling, the works. It'll even auto-install the CLI if needed.

Install via the [`skills`](https://skills.sh) CLI — pick whichever package manager you have:

```bash
npx skills add AhmedAburady/imagine-cli
# or
bunx skills add AhmedAburady/imagine-cli
# or
pnpm dlx skills add AhmedAburady/imagine-cli
```

The installer asks which agents to install for, then symlinks the skill into each agent's skills directory. After that, a prompt like "use imagine to generate a cyberpunk city banner" triggers the skill automatically.

The skill source lives at [`skills/imagine-cli/`](skills/imagine-cli/) in this repo.

[↑ Back to top](#table-of-contents)

---

## Development

imagine is built around a small provider framework so adding a new backend is almost entirely local to its own package. You write a tagged `Options` struct, implement `Generate`, and register a Bundle — the framework handles Cobra flag binding, validation, HTTP plumbing, model-level flag enforcement, and test coverage.

- **[Docs/adding-a-provider.md](Docs/adding-a-provider.md)** — step-by-step guide for adding a new provider (file layout, `flagspec` tags, `transport` helpers, `providertest` harness, worked example).

Key packages for provider authors:

| Package | Purpose |
|---|---|
| [`providers/flagspec`](providers/flagspec/) | Reflection-based flag DSL — declare flags as struct tags |
| [`internal/transport`](internal/transport/) | Shared HTTP primitives: `PostJSON[R]`, auth injectors, `APIError`, base64 decode |
| [`providers/providertest`](providers/providertest/) | Contract test harness — one-line `TestContract` runs 14 invariants |
| [`providers`](providers/) | Core interfaces: `Provider`, `Bundle`, `RequestLabeler`, `ResolvedModeler` |

Files you **don't** edit when adding a provider: `commands/`, `cli/`, `api/`, `config/`, `cmd/imagine/main.go`. If a change there seems necessary, that's a framework gap worth an issue.

The browser pages (the `--mask` editor) live in [`web/`](web/): a TanStack Start app on Bun, with its conventions in [`web/AGENTS.md`](web/AGENTS.md). After changing it, run `just web-check` and `just web-build`, and commit the build in `internal/webui/dist`, which the binary embeds; the release workflow fails on a stale build.

[↑ Back to top](#table-of-contents)

---

## Troubleshooting

**`no provider configured`** — create the config file with at least one provider under `providers:`. The path is OS-specific; run `imagine -p test` with no config and the error tells you the exact path. See [Configuration](#configuration).

**`unknown model "xyz" for provider "..."`** — the active provider doesn't know that model. Run `imagine --help` to see the accepted models for the active provider.

**`--X is not supported by provider "Y"`** — you used a flag that belongs to a different provider. The error tells you which providers *do* support it. Example: `--grounding` is Gemini/Vertex-only; swap providers or drop the flag.

**Ctrl+C hangs** — it shouldn't. imagine uses context cancellation; in-flight HTTP requests are aborted when you press Ctrl+C. Mid-run cancellations print a graceful summary of what succeeded and exit with code 130.

**Vertex "failed to create Vertex AI client"** — you haven't run `gcloud auth application-default login` yet, or the project id in your config is wrong / doesn't have the Vertex AI API enabled.

[↑ Back to top](#table-of-contents)

---

## Contributing

Bugs, features, and PRs welcome. Adding a new provider is one new directory under `providers/` plus one blank-import line in [`providers/all/all.go`](providers/all/all.go) — see [Development](#development) and the full [adding-a-provider guide](Docs/adding-a-provider.md).

---

## License

AGPL-3.0 — see [LICENSE](LICENSE).

---

<div align="center">

Built in Go. No TUI, no env vars, no ceremony.

</div>
