---
name: imagine-cli
description: imagine is a command-line tool that generates and edits images with Google Gemini, Vertex AI and OpenAI (gpt-image-2.5), upscales and describes images, runs many jobs from one YAML/JSON batch file, and saves flags as reusable recipes (built-in ones split layers and make depth and surface normal maps). Use it whenever the user wants images generated, edited, upscaled, split into layers or turned into depth maps from the terminal, mentions imagine, its recipes or its providers, needs to set up a Gemini / OpenAI / Vertex key or a ChatGPT sign-in, or hands over a batch file of image jobs, even if they never say "imagine".
---

# imagine

`imagine -p "prompt"` generates an image with the configured default provider. Add `-i photo.png` and the same command edits.

## Rules

1. **Use the default provider and model.** Don't add `--provider` or `-m` unless the user names a provider or model. `imagine providers` shows which one is active.
2. **Ask before generating** when the request leaves out something that changes the result: size or aspect ratio, how many images, where to save, file name or format. Ask once, offer the valid values for the active provider (below), then run. Skip asking when the user already said, or told you to use defaults.
3. **Never run interactive commands.** `imagine providers add <name>` without credential flags, `imagine providers add openai login` and `imagine recipe edit` wait for a human. Ask the user to run them in their own terminal.
4. **Batch files:** the entry key is the file name, there is no `name:` key, and settings shared by every entry go on the command, not in each entry. See [Batch files](#batch-files).

## Setup

If `imagine` is not installed (`command -v imagine`), install it for the platform:

```bash
# macOS (Homebrew)
brew install AhmedAburady/tap/imagine

# Linux (and macOS without Homebrew)
curl -fsSL https://imagine-cli.com/install.sh | sh

# Fallback (Go 1.27.5+)
go install github.com/AhmedAburady/imagine-cli/cmd/imagine@latest
```

Then check what is configured and active:

```bash
imagine providers                      # what is configured, and which is active
```

On Windows (or without Go/Homebrew/curl), download a release archive or binary from https://github.com/AhmedAburady/imagine-cli/releases/latest and put it on `PATH`.

Register a provider with flags (never the bare form):

```bash
imagine providers add gemini --api-key AIza-XXX
imagine providers add openai --api-key sk-XXX
imagine providers add vertex --gcp-project <id> --location global   # needs `gcloud auth application-default login` first
imagine providers use <name>                                         # set the default; add --vision for describe
```

OpenAI can also bill a ChatGPT plan instead of an API key: the user runs `imagine providers add openai login` (browser sign-in) themselves.

## Generate and edit

| Flag | Purpose |
|---|---|
| `-p` | Prompt text or a file path. Repeat to join parts in order (`-p style.md -p "at night"`). |
| `-o` | Output folder (default `.`) |
| `-f` | File name. `.jpg` gives JPEG, `.webp` WebP (OpenAI with an API key only), anything else PNG. With `-n` > 1: `name_1.png`, `name_2.png`, ... |
| `-n` | Number of images, 1-20 |
| `-i` | Reference image or folder, repeatable. Switches to edit mode. |
| `-r` | Name the output after the single `-i` file (not with `-f`) |
| `--embed-metadata` | Store prompt, model and provider in the PNG (`imagine metadata file.png` reads them back) |
| `--recipe` | Start from a saved recipe (see [Recipes](#recipes)); flags you pass win, `-p` adds to its prompt |

### Provider options

Values to offer when asking (rule 2). A flag the active provider doesn't have is an error.

**Gemini and Vertex** (details: [references/gemini.md](references/gemini.md))
- `-m nb3` (default, Nano Banana 3) / `flash` (Nano Banana 2.1) / `pro` / `flash-lite`
- `-s 1K` (default) / `2K` / `4K` / `8K`; `8K` is `nb3` only, `flash-lite` is 1K only
- `-a` aspect ratio: `1:1 1:4 1:8 2:3 3:2 3:4 4:1 4:3 4:5 5:4 8:1 9:16 16:9 21:9`; omit for auto
- `-g` web grounding (not `flash-lite`), `-I` image search (`nb3`, `flash`), `-t minimal|medium|high` thinking (not `pro`; `medium` is `nb3` and `flash` only)
- `--background auto|opaque|transparent` (`nb3`; transparent needs PNG output), `--svg` editable layered SVG plus PNG preview (`nb3`; not with `-g`/`-I`)
- Layer splits, depth maps and surface normal maps: use the official recipes (`--recipe layers|depth|normals` with `-i`, see [Recipes](#recipes)). Cutouts come from the prompt with `-i`. Every returned image is saved (`name.png`, `name_part2.png`, ...)
- Edit only part of an image (`nb3`): `--mask-file mask.png` (a PNG of the `-i` image's size, white = edit) for scripts; `--mask` opens a browser editor for a person to paint, so don't run it unattended

**OpenAI** (details: [references/openai.md](references/openai.md))
- `-m flare` (default) / `sunburst` (best for precise edits) / `image2`
- `-s auto` (default), `1K`, `2K`, `4K`, or `WxH` (e.g. `1536x1024`; edges multiple of 16, max edge 3840, ratio up to 3:1)
- `-q auto|low|medium|high`, plus `xhigh|max` on flare and sunburst
- `--background auto|opaque|transparent` (transparent: PNG or WebP output), `--moderation auto|low`, `--compression 0-100` (JPEG/WebP)
- On a ChatGPT sign-in the backend picks its own image model and output size (the prompt steers the aspect), and `-q xhigh|max` is refused; use an API key when the exact model, size or quality matters.

## Upscale

Enlarges existing images with Nano Banana 3 (Gemini or Vertex only); no prompt.

```bash
imagine upscale -i photo.png -s 4K          # photo_4K.png
imagine upscale -i ./shots/ -o ./big        # every image in the folder, at 2K (default)
imagine upscale -i photo.png -s 8K -f poster.png
```

`-s 2K|4K|8K`. `-f` only with one input. `8K` needs at least a 2K input: if imagine says the image is too small, upscale to `2K` first and run `-s 8K` on that file.

## Recipes

A recipe is saved flags, with or without a prompt. `--recipe <name>` starts a run from one on `imagine`, `imagine upscale` or `imagine describe`. Official: `layers` (split the `-i` image into full-canvas layers, background first), `depth` (metric depth map), `normals` (surface normal map); all need `-i`, run on Nano Banana 3, and should be saved as `.png`.

```bash
imagine -i room.png --recipe depth -f room_depth.png
imagine -i poster.png --recipe layers -p "Layers: the background, the cat, the title" -f poster.png
```

- Flags you pass win over the recipe's; on `imagine`, `-p` adds to its prompt. In a batch entry, `recipe: depth` (imagine recipes only): command-line flags still win over the recipe, and the entry's keys win over both.
- The official recipes need Gemini or Vertex: with OpenAI as the default, add `--provider gemini` (imagine names the providers that can run a recipe when the active one can't).
- `imagine recipe list` shows them all with their command; `show <name>` prints one; `reset <name>` drops edits; `update` downloads new official ones and keeps edited files.
- `imagine recipe edit <name>` is interactive (it opens `$VISUAL`, `$EDITOR` or `vi`): don't run it. To create or change a recipe, write `~/.config/imagine/recipes/<name>.yaml` directly, or ask the user to run `edit`.
- Files live in `~/.config/imagine/recipes/<name>.yaml`: any flag long name of the command except `input`, plus `description`, `command` (`imagine` default, `upscale`, `describe`), `prompt`, `requires-input`.

Full guide: https://imagine-cli.com/docs/guides/recipes

## Batch files

`-p jobs.yaml` (or `.yml`, `.json`) runs every entry in parallel after validating them all.

```yaml
hero:                         # writes hero.png; the key is the file name
  prompt: "A samurai at dusk, cinematic"
banner:                       # writes banner.png
  prompt: prompts/banner.md   # a file path works as a prompt
  aspect-ratio: "21:9"        # set only what differs from the command
icons:                        # count 3 writes icons_1.png ... icons_3.png
  prompt: "Minimal app icon, flat"
  count: 3
```

```bash
imagine -p jobs.yaml -o renders/ -s 2K    # -o, -s and other flags apply to every entry
```

- **The key is the name.** `hero:` writes `hero.png`. Keys are bare stems (no `.png`, no dots). There is no `name:` key; use `filename:` only for a different name or a `.jpg`.
- **Shared settings come from the command.** `-o`, `-n`, `-s`, `-m` and the rest are defaults for every entry. Don't repeat `output:` or any other shared value per entry; set a key in an entry only when that entry is different.
- **Entry keys are long flag names.** Common: `prompt` (required unless the `recipe` has one), `recipe`, `separator`, `provider`, `output`, `filename`, `count`, `input`, `replace`, `embed-metadata`. Plus the active provider's own (`model`, `size`, `aspect-ratio`, `quality`, ...).
- `-r` and `--recipe` are not allowed on a batch command; use `replace: true` or `recipe:` in the entry.
- A relative prompt file path resolves from the batch file's folder; `input:` and `output:` paths resolve from the current directory.

Full schema: https://imagine-cli.com/docs/guides/batch-files

## Describe

Turns images into a style description you can reuse as a prompt.

```bash
imagine describe -i photo.jpg                     # prose
imagine describe -i ./refs/ --json -o style.json  # structured
imagine describe -i photo.jpg -a "focus on lighting"
```

`-m` overrides the vision model (defaults: `gemini-4-neon` on Gemini and Vertex, `gpt-6.1-sol` on OpenAI, `gpt-6-luna` on a Free or Go ChatGPT sign-in); `-e` sets the reasoning effort.

## When something fails

Error messages name the fix. The full list is in [references/troubleshooting.md](references/troubleshooting.md); config details in [references/config.md](references/config.md).

Full documentation lives at https://imagine-cli.com/docs (agents can read https://imagine-cli.com/llms.txt or append `.md` to any docs page URL).
