# Gemini and Vertex provider reference

Gemini (direct REST) and Vertex (Gemini via GCP) share the same model catalogue and flag set. The only difference is authentication. When a flag applies to both, the reference says "Gemini/Vertex".

## Models

Aliases resolve to canonical IDs. Omit `-m` to use the default.

| Alias | Canonical ID | Notes |
|---|---|---|
| `nb3`, `banana3` | `gemini-nano-banana-3` | **Default.** Nano Banana 3: Google's most precise image model. `1K` to `8K`, `--thinking` (`minimal`/`medium`/`high`, server default `medium`), `--image-search`, `--background`, `--svg`. Paid tier only. On Vertex it runs in the `global` location only. |
| `flash` | `gemini-nano-banana-2.1` | Nano Banana 2.1: fast and low-cost, `1K` to `4K`. Supports `--thinking` (`minimal`/`medium`/`high`) and `--image-search`. On Vertex it runs in the `global` location only. |
| `pro` | `gemini-3-pro-image` | Nano Banana Pro: studio-quality text and layouts, `1K` to `4K`. Does NOT support `--thinking` or `--image-search`. |
| `flash-lite`, `lite` | `gemini-3.1-flash-lite-image` | Fastest and cheapest (Nano Banana 2 Lite). **1K only** and no `--grounding` / `--image-search`. Supports `--thinking` `minimal` or `high`. |

`-m` also accepts the full canonical ID directly. Deprecated IDs (`gemini-3.1-flash-image`, `gemini-3-pro-image-preview`, `gemini-3.1-flash-image-preview`, `gemini-2.5-flash-image`) are rejected: use the models above.

## Flags

| Flag | Long | Values | Notes |
|---|---|---|---|
| `-m` | `--model` | `nb3` / `flash` / `pro` / `flash-lite` / full ID | Default `nb3` |
| `-s` | `--size` | `1K`, `2K`, `4K`, `8K` | Default `1K`. Not pixels; Gemini picks resolution within each tier. **`8K` is `nb3` only; `flash-lite` accepts `1K` only.** |
| `-a` | `--aspect-ratio` | 14 values: `1:1`, `1:4`, `1:8`, `2:3`, `3:2`, `3:4`, `4:1`, `4:3`, `4:5`, `5:4`, `8:1`, `9:16`, `16:9`, `21:9` | Omit for auto. Every model accepts the full set; anything else is rejected locally. |
| `-g` | `--grounding` | bool | Google Search grounding, pulling live web context into the prompt. **Not on `flash-lite`.** |
| `-t` | `--thinking` | `minimal` / `medium` / `high` | **Not on `pro`.** `medium` is `nb3` and `flash` only. Higher thinking = better reasoning, more tokens, more time. |
| `-I` | `--image-search` | bool | **`nb3` and `flash` only.** Image Search grounding. Add `-g` to search the web too. |
| | `--background` | `auto` / `opaque` / `transparent` | **`nb3` only.** Default `auto` (the model decides). `transparent` returns an RGBA PNG and needs a png output (`-f` not `.jpg`). Same flag as on OpenAI. |
| | `--svg` | bool | **`nb3` only.** Also returns an editable layered SVG (live `<text>`, `<g>` groups) saved as `<name>.svg` next to its PNG preview `<name>.png`. Not with `-g` or `-I`. |
| | `--mask` | bool | **`nb3` only.** Opens a browser editor on the first `-i` image: paint regions, a prompt each, Generate. `-p` is optional (prefills region 1). Interactive: a person must use it; not in batch files. |
| | `--mask-file` | path | **`nb3` only.** A PNG mask the size of the first `-i` image: white is edited, black kept. Needs `-p`. Works in batch files as `mask-file:`. |

## Capability matrix

| Feature | Gemini | Vertex |
|---|---|---|
| Generate | ✅ | ✅ |
| Edit (single ref) | ✅ | ✅ |
| Edit (multiple refs) | ✅ | ✅ |
| Edit (folder of refs) | ✅ | ✅ |
| Grounding (`-g`, nb3/flash/pro) | ✅ | ✅ |
| Thinking (`-t`, nb3/flash/flash-lite) | ✅ | ✅ |
| Image Search (`-I`, nb3/flash) | ✅ | ✅ |
| `8K` (nb3) | ✅ | ✅ |
| Transparent background (`--background`, nb3) | ✅ | ✅ |
| Layered SVG (`--svg`, nb3) | ✅ | ✅ |
| Several files per output (layers, cutouts) | ✅ | ✅ |
| MaxBatchN (images per API call) | 1 | 1 |

Because `MaxBatchN=1`, imagine's orchestrator issues `-n` parallel API calls — not one batched call. That's fine for small batches but adds latency for `-n 10+`.

## Nano Banana 3 workflows

Layer splits, depth maps and surface normal maps have official recipes: `--recipe layers`, `--recipe depth` and `--recipe normals` with `-i` send Google's prompt with `-s 2K -t high` (add `-p` to name the layers). Cutouts need no flag: ask for them in the prompt and pass the image with `-i`. When one call returns several images, imagine saves them all. The first keeps the plain name and the rest get `_part2`, `_part3`, … (`layers.png`, `layers_part2.png`, `layers_part3.png`); with `-n` they follow the numbered name (`layers_1_part2.png`). A file in a format the output has not used yet keeps the plain name (`poster.svg` and `poster.png` with `--svg`). The results table lists every file.

- **Transparent asset:** `imagine -p "a brass compass game icon" --background transparent -s 2K`. Leave background words such as "white background" or "checkerboard" out of the prompt.
- **Edit a transparent PNG and keep the alpha:** `imagine -p "turn the brass into verdigris copper" -i icon.png --background transparent`.
- **Layer split** (3 to 6 full-canvas PNGs, background first, then transparent foreground layers): `imagine -i poster.png --recipe layers -p "Layers: the background, the cat, the title" -f poster.png`.
- **Cutouts:** ask for one transparent cutout per object and add `--background transparent`; every returned image is transparent.
- **Depth and normal maps:** `--recipe depth` or `--recipe normals` with `-i`, saved as `.png`. For segmentation maps, describe the colour encoding in the prompt (see Google's "promptable visual perception" guide) and keep PNG output.
- **Layered SVG:** `imagine -p "a mid-century jazz poster titled PARIS JAZZ 2026" --svg -a 3:4`.

Complex layer splits, 4K and 8K at `-t high`, and SVG can take several minutes; imagine waits up to 10 minutes per call.

## Mask editing

Binary-mask edits change only the white area of a mask and keep the rest of the image (verified: pixels outside a mask change by about 0.3 of 255).

- **For a person:** `imagine -i photo.png --mask`. The browser editor paints the regions and sends them, shows the result with a before/after slider, and offers **Edit** on each saved file (round 2 saves `<name>_v2.png`, and so on) or **Edit the original** until **Done** or the tab is closed. Set `IMAGINE_NO_BROWSER=1` to print the URL instead of opening a browser.
- **For scripts or an agent:** make a PNG mask the image's size (white = edit) and run `imagine -p "what to paint there" -i photo.png --mask-file mask.png`.
- The output keeps the base image's exact size: `-s 4K`/`8K` and `-a` are refused. Upscale after with `imagine upscale`.
- The base must be fully opaque and hold 256 to 4096 tiles of 32x32 px (about 512x512 to 2048x2048) at up to 8:1. A camera JPEG its EXIF data rotates is refused with `--mask-file`; re-save it upright, or use `--mask`, which handles the rotation.
- More `-i` images after the first go along as references (for example, the object to put in the masked area).
- Several regions (editor only) run one call each, in order, each on the previous result.

## Upscale

`imagine upscale -i <image-or-folder> -s 2K|4K|8K` runs Nano Banana 3 direct upsampling (`imageConfig.task: UPSCALE`) on both providers. No prompt; composition and aspect ratio are kept. Outputs are `<name>_<size>.png` in `-o`, or the `-f` name for a single input. Up to 14 images per call; more are split. Local checks before any call: each side 16 to 16,384 px, at most 8192x8192, ratio 1:8 to 8:1, and for `8K` at least a 2K input (more than 2,048 tiles of 32x32 px, or a long side of 4,096 px; verified live). Vertex: `global` location only.

## Examples

```bash
# Basic (Nano Banana 3, 1K)
imagine -p "a sunset over mountains"

# Multiple images, 2K size, widescreen
imagine -p "a cityscape" -n 3 -s 2K -a 16:9 -o ./city

# 8K poster with deep thinking
imagine -p "an isometric city poster with tiny readable shop signs" -s 8K -t high -a 16:9

# Transparent product cutout
imagine -p "a ceramic coffee mug product shot" --background transparent

# Split a photo into layers
imagine -p "Decompose this image into 3 full-canvas layers: (1) the inpainted background, (2) the teapot on transparent, (3) the cup on transparent" -i photo.png -a 4:3 -t high -f layers.png

# Layered, editable SVG plus PNG preview
imagine -p "a flat logo with the words LUMA ROASTERS" --svg -f logo.png

# Flash with high thinking
imagine -p "intricate diagram of a watch mechanism" -m flash -t high

# Flash-lite: fastest and cheapest, 1K only
imagine -p "die-cut sticker of an avocado" -m flash-lite -a 1:1

# Grounding (adds live web context)
imagine -p "the latest design trends in 2026" -g

# Image search
imagine -p "cat wearing a Supreme hoodie" -I

# Edit, keep the input filename
imagine -p "convert to watercolor" -i photo.png -r

# Edit with multiple references
imagine -p "blend these styles" -i refA.png -i refB.png -n 4

# Vertex (same flags, different auth)
imagine -p "a cat" --provider vertex -n 3
```

## Output

- **Format:** PNG by default. imagine asks `nb3` for the format `-f` names (it would otherwise return opaque images as JPEG), and converts the other models' JPEG locally so `.png` always holds PNG data. If `-f` ends in `.jpg`/`.jpeg`, the file is JPEG. `-f x.webp` is rejected before any API call: neither provider returns WebP. `--svg` adds an `.svg` file as returned.
- **Resolution:** determined by `-s` tier and `-a`. Approximate:
  - `1K` → ~1024px on the long edge
  - `2K` → ~2048px
  - `4K` → ~4096px
  - `8K` (nb3) → about 67 MP, e.g. 8192x8192 at `1:1` or 10880x6120 at `16:9`

Exact dimensions are Gemini's choice — the API picks based on aspect ratio + size tier. Use OpenAI if you need deterministic pixel dimensions.

## Common pitfalls

- **`-t` on `-m pro` errors out.** imagine rejects the flag at validation time rather than sending it.
- **`-s 8K` on anything but `nb3` errors out.** Any `-s` but `1K` on `-m flash-lite` errors out too.
- **`-s 512` errors out on every model.** No current Gemini image model renders the 512 tier.
- **`-t medium` on `-m flash-lite` errors out.** flash-lite takes `minimal` or `high`.
- **`--background` or `--svg` on anything but `nb3` errors out.** `--background transparent -f x.jpg` errors out too: JPEG has no alpha channel.
- **`--svg` with `-g` or `-I` errors out.** The API runs no tools for layered SVG.
- **Vertex `nb3` or `flash` outside `global` errors out.** Both are served from the `global` location only; set `providers.vertex.location: global`.
- **`-g` on `-m flash-lite` errors out** on both providers.
- **`-I` on `-m pro` or `-m flash-lite` errors out** on both providers.
- **`nb3` has no free tier** (neither do `flash` and `pro`). The Gemini API refuses a free-tier key; use a paid key or Vertex.
- **Grounding adds latency.** Expect 10–20% longer generation times with `-g`.
- **No streaming.** imagine always waits for the full image.
- **`9:21` is not a valid ratio on either provider**, despite both Vertex model cards listing it - Vertex returns 400 INVALID_ARGUMENT (verified 2026-08-07), same as the direct Gemini API. Use `1:8` or `1:4` for tall formats.

## Aspect ratio reference

All 14 are accepted by every model. Dimensions shown for `nb3` at the `1K` tier:

| Ratio | 1K dimensions | Shape |
|---|---|---|
| `1:1` | 1024x1024 | square |
| `3:2` | 1248x832 | landscape |
| `4:3` | 1152x864 | landscape |
| `5:4` | 1120x895 | landscape |
| `16:9` | 1344x756 | widescreen |
| `21:9` | 1493x640 | ultrawide |
| `4:1` | 2048x512 | banner |
| `8:1` | 2816x352 | ultra-wide banner |
| `2:3` | 832x1248 | portrait |
| `3:4` | 864x1152 | portrait |
| `4:5` | 895x1120 | portrait |
| `9:16` | 756x1344 | vertical / story |
| `1:4` | 512x2048 | tall |
| `1:8` | 352x2816 | ultra-tall |

`nb3` sizes tiers by pixel area: `2K`, `4K` and `8K` scale each side by about 2x, 4x and 8x (8K at `16:9` is 10880x6120). `pro` and `flash` use slightly different 1K sizes (`16:9` is 1376x768) and stop at `4K`. `flash-lite` is 1K only. Treat the table as the target, not a guarantee: exact pixels are always the model's choice.
