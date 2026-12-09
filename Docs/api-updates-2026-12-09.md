# API updates - Gemini API, Vertex AI, Go toolchain (2026-12-09)

Research date: 2026-12-09. Method: Firecrawl scrapes of the Gemini API docs (changelog, models, Nano Banana 3 model card, image generation guide, generateContent reference, pricing, deprecations), the Vertex AI Nano Banana 3 and Gemini 4 Neon model cards and transparency guide, the Google Cloud launch post, the go-genai, adk-go and GitHub Actions release pages, and the Go 1.27 release notes. Live probes against both platforms. Builds on `Docs/api-updates-2026-11-02.md`.

## What this branch changed

| Area | Change | Live-verified |
|---|---|---|
| Default image model | `gemini-nano-banana-3` (aliases `nb3`, `banana3`) on Gemini and Vertex, replacing `pro` | both platforms |
| Model lineup | one table (`providers/gemini/models.go`) drives both providers: `nb3`, `flash` (`gemini-nano-banana-2.1`), `pro` (`gemini-3-pro-image`), `flash-lite` (`gemini-3.1-flash-lite-image`). Deprecated IDs (`gemini-3.1-flash-image`, `-preview` IDs) are rejected; `ModelInfo.DeprecatedAliases` is gone | every model, Gemini API |
| Sizes | `8K` on `nb3` only; others keep `1K` to `4K` (`flash-lite` `1K`) | `-s 8K -t high -a 16:9` -> 10880x6120 |
| Output format | `nb3` is asked for the `-f` format; otherwise it returns opaque images as JPEG | `.png` and `.jpg` |
| Timeouts | image calls wait up to 10 minutes on both platforms (was 120s on the Gemini API) | 8K at `-t high` took 1m20s |
| `--background` | `auto`, `opaque`, `transparent` on `nb3`; transparent with `.jpg` fails locally | both platforms; alpha 0..255; RGBA edit keeps alpha |
| Several files per output | layer splits and cutouts save every returned image (`name.png`, `name_part2.png`, ...) | 3-layer split (Gemini), 2 cutouts (Vertex) |
| `--svg` | `imageConfig.task: SVG_LAYERING`; saves `name.svg` and its `name.png` preview; refuses `-g`/`-I` | both platforms; batch entry |
| `imagine upscale` | task `UPSCALE` on both platforms: `-s 2K/4K/8K`, `<name>_<size>.png` or `-f`, 14 images per call (more split in parallel), every input checked locally first (sides, pixels, ratio, 8K minimum) | Gemini 1K -> 4K; Vertex folder of 3 in one call; Gemini 8K to `.jpg`; every refusal path |
| `--mask-file` | `imageMetadata.referenceType` `BASE_IMAGE` / `MASK` (camelCase on the Gemini API), prompt last, no size; checked locally first (PNG mask of the base's size with some white; opaque base of 256 to 4096 tiles at up to 8:1; EXIF-rotated JPEG refused) | both platforms; pixels outside the mask changed by 0.3/255 on average |
| `--mask` editor | browser editor at `/mask` of the new web UI (`web/`: TanStack Start in SPA mode, embedded via `internal/webui`); regions with a prompt each run in order; the result shows with a before/after slider that opens on the change, each saved file offers **Copy path** and **Edit** (another round on that result, `<name>_v2.png`, ...), and **Edit the original** starts over, until Done or the tab closes | end to end in a browser: paint, two regions, cancel, two rounds, Done, closed tab |
| Batch collisions | `_partN` names are reserved for the entry owning the stem; names compare without extension and case; a run never overwrites a file it wrote (it silently did: entry `hero_part2` was replaced by `hero`'s second layer) | repro batch now fails validation before any call |
| Describe | default `gemini-4-neon` on both platforms; efforts `low, medium, high, xhigh` (default stays `medium`) | both platforms, `--json`, `-e xhigh` |
| Toolchain | Go 1.26.6 -> 1.27.5; genai v1.77.0 -> v1.81.0; adk/v2 v2.6.0 -> v2.9.0; huh, lipgloss, bubbles off the deprecated `github.com/charmbracelet` v1 paths to `charm.land` v2; `github.com/google/uuid` -> stdlib `uuid`; release workflow on checkout v7, setup-go v7 (reads `go.mod`), action-gh-release v3 | build, tests, lint, `providers` and describe on the binary |

## Gemini API and Vertex AI (since 2026-11-02)

1. **`gemini-nano-banana-3`** (GA 2026-12-08, both platforms). Paid tier only on the Gemini API; Vertex serves it from `global` only, with no data residency or CMEK. Sizes `1K` (default), `2K`, `4K`, `8K` (no `512`); thinking `minimal, medium (default), high`; web and image search grounding; the same 14 aspect ratios. Vertex rejects `temperature`, `topP`, `topK` and `seed`. Image output $30/M tokens: $0.0336 at 1K, $0.0504 at 2K, $0.113 at 4K, $0.3402 at 8K, half that on Batch (https://ai.google.dev/gemini-api/docs/models/gemini-nano-banana-3, https://cloud.google.com/blog/products/ai-machine-learning/announcing-nano-banana-3).
2. **New generateContent fields** (https://ai.google.dev/api/generate-content):
   - `imageConfig.background`: `AUTO` (default), `OPAQUE`, `TRANSPARENT`. Transparent needs PNG; JPEG returns 400.
   - `imageConfig.task`: `UPSCALE` (image-only input, 1 to 14 images, `2K`/`4K`/`8K`, no aspect ratio, no tools) or `SVG_LAYERING` (single turn, no tools). The 8K minimum, probed live: more than 2,048 tiles of 32x32 px with partial tiles counted (2048x1024 refused; 2049x1024, 2080x1024 and 1500x1500 pass), or a long side of at least 4,096 px (4096x512 passes).
   - `Part.imageMetadata.referenceType`: `BASE_IMAGE` or `MASK` for hard-mask edits. At most one of each per call. The mask must be a lossless PNG with the base image's size (after EXIF orientation), opaque, white (>127) editable, at least one white pixel. The base must be fully opaque, 256 to 4096 32-px tiles (probed live: 1024x256 and 2048x2048 pass, 500x400 and 2100x2100 are refused), up to 8:1. The output always keeps the base's size; `imageSize` 4K/8K returns 400, other sizes and `aspectRatio` are ignored (https://docs.cloud.google.com/gemini/platform/models/capabilities/mask-edit-images). Several regions with their own prompts in one call are not documented, so imagine runs one call per region.
3. **Output format differs by platform.** The Gemini API takes `generationConfig.responseFormat.image.mimeType` (`IMAGE_PNG`, `IMAGE_JPEG`) and rejects `imageConfig.imageOutputOptions` ("Unknown name", live). Vertex takes `imageConfig.imageOutputOptions.mimeType`. Without one, NB3 returns opaque images as JPEG and transparent ones as PNG (live).
4. **Several images per call.** A layer split returns 3 to 6 full-canvas PNGs (background plate first, opaque; the rest RGBA), and multi-object cutouts one image each. `SVG_LAYERING` returns `toolCall`/`toolResponse` parts (`MEDIA_PROCESSING`), then the `image/svg+xml` part, then the PNG preview (live, 2026-12-09). Each layer is billed as a separate image.
5. **Prompt-only features.** Object segmentation, dense instance segmentation, metric depth and surface normals have no API field; the prompt steers them (https://ai.google.dev/gemini-api/docs/image-generation).
6. **Latency.** Google asks for a client timeout of at least 300s for 4K, 8K, layer splits and SVG.
7. **Deprecations.** `gemini-3.1-flash-image` is deprecated with no shutdown date, and Google names `gemini-nano-banana-3` its replacement. `gemini-2.5-flash-image` shuts down 2027-03-15. The `-preview` image IDs shut down 2026-06-25. `gemini-nano-banana-2.1`, `gemini-3-pro-image` and `gemini-3.1-flash-lite-image` have no shutdown date (https://ai.google.dev/gemini-api/docs/deprecations).
8. **Text models.** `gemini-4-neon` (GA 2026-11-18): paid tier only, $3/$15 per 1M tokens, thinking `low, medium, high (default), xhigh`, `minimal` returns 400; Vertex `global`, `us`, `eu`. `gemini-4-argon` is deprecated and routes to `gemini-4-carbon` from 2026-12-15. `gemini-4-hydrogen` (GA 2026-11-12) has a free tier.
9. **SDKs.** go-genai v1.81.0 (2026-12-08) adds `ImageConfig.Background`, `ImageConfig.Task` and `Part.ImageMetadata`. v1.78.0 switched the Gemini API default from `v1beta` to `v1`; describe and `store: false` work on `v1` (live), so nothing is pinned. Vertex keeps `v1beta1`. adk-go v2.8.0's breaking change (config path references) does not touch the repo.

## Go 1.27 (in use)

- Struct-literal keys may name promoted fields, so `providers.GeneratedImage{Data: d, MimeType: m}` still works after `GeneratedImage` started embedding `File`.
- New stdlib `uuid` package replaces `github.com/google/uuid` (still an indirect dependency through Google's modules).
- `go fix` modernizers ran clean; `encoding/json` is now backed by v2 with v1 semantics, no code change needed.
- lipgloss v2 no longer strips colour on a non-terminal writer: styled output prints through `lipgloss.Fprint*`, which downsamples per writer.

## Open items

1. **Upscale in batch files** (`upscale: true` entries) comes later.
2. **Interactions API.** NB3 also runs on the stateful Interactions API (`previous_interaction_id` for multi-turn edits without re-uploading). imagine stays on generateContent.
3. **Video input.** NB3, 2.1 and the 3.1 Flash models accept video as context; `-i` is image-only.
4. **Free-tier keys.** NB3 is paid-tier only, as are 2.1 and `pro` (the old default), so image generation needs a paid key as before. Describe moved to `gemini-4-neon`, also paid-tier only; on a free key, `-m gemini-4-hydrogen` works.
