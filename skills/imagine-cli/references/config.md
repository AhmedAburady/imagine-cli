# imagine config file reference

imagine reads one YAML file. No environment variables. The file is written by `imagine providers add <name> --flags` / `imagine providers use <name>`, or edited by hand — both paths preserve comments, blank lines, and unrelated keys.

This doc covers the file schema. Commands are documented inline in SKILL.md.

## Location

| OS | Path |
|---|---|
| Linux, macOS, *BSD | `~/.config/imagine/config.yaml` |
| Windows | `%AppData%\imagine\config.yaml` (typically `C:\Users\<name>\AppData\Roaming\imagine\config.yaml`) |

Both `config.yaml` and `config.yml` are accepted. imagine checks `.yaml` first, then `.yml`.

### macOS rationale

imagine intentionally uses `~/.config/imagine/` rather than `~/Library/Application Support/imagine/` even on macOS. Reasons: the XDG-style path has no spaces, it's easy to browse, and it plays nicely with dotfiles repos. Users who symlink their dotfiles directory get imagine's config along for free.

## Full schema

```yaml
default_provider: gemini                # image-gen default — optional, see precedence below
vision_default_provider: openai         # describe default — optional, falls back to default_provider

providers:
  gemini:
    api_key: AIza-your-key-here
    vision_model: gemini-4-neon       # optional, defaults to gemini-4-neon

  openai:
    auth_method: api_key                # "api_key" (default) or "subscription"
    api_key: sk-your-openai-key-here    # only for auth_method: api_key
    vision_model: gpt-6.1-sol               # optional, defaults to gpt-6.1-sol

  vertex:
    gcp_project: your-gcp-project-id
    location: global                    # optional, defaults to "global"; nb3, flash and upscale run only here
    vision_model: gemini-4-neon
```

Per-provider config is **flat**: every key/value under `providers.<name>` is a direct field (no nested `provider_options:` sub-map). Each provider declares its fields via a `ConfigSchema` in the code, and `imagine providers add` surfaces them as flags + form inputs.

### Fields

| Field | Required | Notes |
|---|---|---|
| `default_provider` | No | Provider for image generation when `--provider` is omitted. If empty, imagine picks the first provider under `providers:` alphabetically. |
| `vision_default_provider` | No | Provider for `imagine describe` when `--provider` is omitted. Falls back to `default_provider` when empty. Must name a describe-capable provider. |
| `providers.<name>` | Yes (at least one) | Per-provider block. The `<name>` must be one of the providers compiled into this binary (currently `gemini`, `vertex`, `openai`). |
| `providers.gemini.api_key` | Yes | Google AI Studio API key. |
| `providers.openai.auth_method` | No | `api_key` (default) or `subscription` (ChatGPT sign-in). Inferred from the presence of `api_key` when omitted. See the OpenAI setup section below. |
| `providers.openai.api_key` | For `api_key` | OpenAI platform API key. Not read when `auth_method: subscription`. |
| `providers.gemini.store` | No | `false` keeps generate and describe requests out of the Gemini API's Logs and Datasets. Unset follows the project setting (new paid projects log requests by default since 2026-10-26). |
| `providers.vertex.gcp_project` | Yes | GCP project id with Vertex AI API enabled. |
| `providers.vertex.location` | No | Vertex region. Defaults to `global`. `nb3` (Nano Banana 3) and `flash` (Nano Banana 2.1) run only in `global`; the describe default `gemini-4-neon` runs in `global`, `us` and `eu`. |
| `providers.<name>.vision_model` | No | Model `imagine describe` uses for this provider. Defaults: `gemini-4-neon` (gemini and vertex), `gpt-6.1-sol` (openai). |

### Legacy `provider_options:` shape (still supported on read)

Earlier versions nested Vertex's fields under a `provider_options:` sub-map. imagine's loader reads both shapes transparently:

```yaml
# Legacy — loads correctly, migrates to flat on next write
providers:
  vertex:
    provider_options:
      gcp_project: X
      location: Y
```

Running any `providers add` / `use` / `select` command rewrites the file in the flat shape. The user's comments and blank lines are preserved through the migration.

## Provider resolution precedence

imagine resolves the active provider per invocation:

```
--provider <name>                    # CLI flag — wins if set
  ↓
default_provider                     # from config.yaml
  ↓
first under providers:               # alphabetical order
  ↓
error: no provider configured
```

## Credential setup per provider

### Gemini (direct REST, API key)

1. Get a free API key at https://aistudio.google.com/app/apikey.
2. Paste into the config:

```yaml
providers:
  gemini:
    api_key: AIza-your-key-here
```

That's it.

### OpenAI — two auth methods

The `openai` provider authenticates one of two mutually-exclusive ways (`auth_method`):

**1. API key** (headless-friendly) — pay-as-you-go via the OpenAI Platform.

```bash
imagine providers add openai --api-key sk-your-openai-key-here
```

```yaml
providers:
  openai:
    auth_method: api_key
    api_key: sk-your-openai-key-here
```

Needs organization verification enabled on the account for GPT Image models — see OpenAI's docs.

**2. ChatGPT subscription** — images billed to the user's ChatGPT plan, no API key. The backend runs its own `gpt-image-2-codex`.

```bash
imagine providers add openai login    # opens the user's BROWSER for OAuth sign-in
```

```yaml
providers:
  openai:
    auth_method: subscription
    # no api_key — OAuth tokens live in ~/.config/imagine/openai-subscription-auth.json (0600)
```

The `login` command runs a one-time browser OAuth sign-in on a `localhost` callback, then caches refreshable tokens in a separate `0600` file. It reaches gpt-image-2 through OpenAI's ChatGPT backend (an unpublished endpoint — best-effort). **Agents: do not run `login` headless** — it blocks on the browser callback; have the user run it. Once signed in, generation works identically to the API-key method.

### Vertex AI (GCP project + ADC, no key in config)

Two setup steps on the machine:

1. A GCP project with the Vertex AI API enabled.
2. `gcloud auth application-default login` — imagine uses Application Default Credentials. No key to paste in the config.

Then register the project with imagine:

```bash
imagine providers add vertex --gcp-project my-project-id --location global
```

Or edit the YAML directly (flat shape):

```yaml
providers:
  vertex:
    gcp_project: my-project-id
    location: global          # optional — "global" when omitted
```

If running in a CI environment or on a server, use a service account:
```bash
gcloud auth activate-service-account --key-file=service-account.json
export GOOGLE_APPLICATION_CREDENTIALS="path/to/service-account.json"
```

imagine doesn't read `GOOGLE_APPLICATION_CREDENTIALS` itself — it's the standard env var that the Google SDK respects when building the ADC.

## Minimal configs by use case

**Just Gemini:**
```yaml
providers:
  gemini:
    api_key: AIza-your-key-here
```

**Just OpenAI (API key):**
```yaml
providers:
  openai:
    auth_method: api_key
    api_key: sk-your-key-here
```

**Just OpenAI (ChatGPT subscription):** run `imagine providers add openai login`, which writes:
```yaml
providers:
  openai:
    auth_method: subscription
```

**Both, default to OpenAI:**
```yaml
default_provider: openai
providers:
  gemini:
    api_key: AIza-your-key-here
  openai:
    api_key: sk-your-key-here
```

**All three:**
```yaml
default_provider: gemini
providers:
  gemini:
    api_key: AIza-your-key-here
  openai:
    api_key: sk-your-key-here
  vertex:
    gcp_project: my-project
    location: global
```

## Anti-patterns

- **Don't** include providers you haven't configured — they take up space and confuse `imagine providers show`.
- **Don't** add unknown top-level fields. imagine's YAML parser accepts them but doesn't do anything with them, so unused fields are dead weight.
- **Don't** quote string values unless they contain special YAML characters. `api_key: sk-...` is fine; `api_key: "sk-..."` is allowed but unnecessary.
- **Don't** check this file into a public git repo. API keys in the config are not protected by anything beyond `chmod 0600`.
- **Don't** mix YAML and JSON syntax. The old `config.json` format from banana-cli is not accepted.
