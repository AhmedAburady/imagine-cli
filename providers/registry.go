package providers

import (
	"context"
	"fmt"
	"io"
	"slices"
	"sort"

	"github.com/spf13/cobra"
)

// Bundle is the CLI-facing wiring for a provider: how to construct it,
// attach its provider-private flags to a cobra command, declare which flags
// it honours, and harvest them into a Request.Options map at run time.
type Bundle struct {
	// Factory builds a Provider from the resolved Auth. Returns an error if a
	// required credential is missing.
	Factory func(Auth) (Provider, error)

	// BindFlags registers the provider's private flags on the given cobra
	// command. Must be idempotent: providers that share flags (Gemini ↔
	// Vertex both use --grounding / --thinking) each call BindFlags, and the
	// second call must no-op.
	BindFlags func(cmd *cobra.Command)

	// SupportedFlags lists the provider-private flag names this provider
	// honours. When the active provider is X and the user explicitly set a
	// flag Y that isn't in X's SupportedFlags (and Y isn't a common flag),
	// the CLI rejects the call in PreRunE. Common flags (prompt, output,
	// n, …) are NOT listed here.
	SupportedFlags []string

	// ReadFlags harvests flag values from the cobra command into an opaque
	// options value that ends up in Request.Options. The provider decodes it
	// inside Generate (typically a *XOptions struct, or a legacy
	// map[string]any). Returns an error when a provider-specific flag value
	// is invalid (unknown model, out-of-range size, …).
	ReadFlags func(cmd *cobra.Command) (any, error)

	// ParseOptions populates the provider's Options value from a generic
	// key/value map (e.g. parsed YAML or JSON for one batch entry). The
	// returned value has the same shape ReadFlags would produce — Generate
	// type-asserts both paths identically. Keys are the same long flag
	// names declared in SupportedFlags; missing keys fall back to the
	// provider's defaults; unknown keys return an error.
	//
	// Common carries per-entry hints from common flags (filename, etc.)
	// that some providers fold into their private options (OpenAI's
	// output_format depends on the filename's extension).
	//
	// Optional: if nil, the provider does not yet support batch-file
	// invocation. Wiring it costs one line per provider when Options uses
	// flagspec — call flagspec.Parse(prototype, values, info).
	ParseOptions func(values map[string]any, common Common) (any, error)

	// Info mirrors Provider.Info so the registry can answer queries without
	// constructing the provider.
	Info Info

	// Examples returns the provider-specific block rendered under the
	// EXAMPLES section of `imagine --help`. The provider owns this text so
	// adding a new provider requires no edits to commands/. Empty → no
	// EXAMPLES section.
	Examples func() string

	// ConfigSchema describes the fields `providers add` collects.
	ConfigSchema []ConfigField

	// Vision is non-nil iff the provider implements Describer.
	Vision *Vision

	// Upscale is non-nil iff the provider implements Upscaler.
	Upscale *Upscale

	// Mask is non-nil iff the provider's Generate handles Request.Masked.
	Mask *MaskSpec

	// AuthMethods lets a provider offer more than one way to authenticate
	// (e.g. an API key OR an interactive subscription sign-in). When set,
	// `providers add` records the chosen method's Key under auth_method and
	// the Factory branches on it. Empty → the provider uses ConfigSchema.
	AuthMethods []AuthMethod
}

// AuthMethod is one credential strategy a provider supports. Exactly one of
// Fields (a static form) or Login (an interactive flow, e.g. OAuth) is set;
// the chosen method's Key is persisted as auth_method so the Factory can
// route. Reusable across providers — any multi-auth provider declares these.
type AuthMethod struct {
	Key         string                                         // persisted as auth_method, e.g. "api_key"
	Title       string                                         // chooser label
	Description string                                         // one-line chooser help
	Fields      []ConfigField                                  // form-based onboarding
	Login       func(ctx context.Context, out io.Writer) error // interactive onboarding
}

// Common carries per-entry runtime hints to ParseOptions when a batch
// file invokes the CLI. Fields here are common-flag values resolved per
// entry — providers that fold them into their private options (e.g.
// OpenAI's output_format from the filename extension) read them through
// this struct rather than reaching into the cobra command.
type Common struct {
	// Filename is the entry's effective output filename (after CLI defaults
	// and entry overrides have been merged). Empty when neither the entry
	// nor the CLI specified one.
	Filename string
}

// ProvidersSupportingUpscale returns upscale-capable provider names, sorted.
func ProvidersSupportingUpscale() []string {
	var out []string
	for name, b := range registry {
		if b.Upscale != nil {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// ProvidersSupportingDescribe returns describe-capable provider names, sorted.
func ProvidersSupportingDescribe() []string {
	var out []string
	for name, b := range registry {
		if b.Vision != nil {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

var registry = map[string]Bundle{}

// Register adds a provider to the registry. Usually called from init() in the
// provider's own package so the CLI picks it up via a single blank import.
func Register(name string, b Bundle) {
	if _, exists := registry[name]; exists {
		panic(fmt.Sprintf("providers: duplicate registration for %q", name))
	}
	registry[name] = b
}

// Get returns the Bundle registered under name.
func Get(name string) (Bundle, bool) {
	b, ok := registry[name]
	return b, ok
}

// List returns all registered provider names, sorted alphabetically.
func List() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// ProvidersSupportingFlag returns the names of providers whose
// SupportedFlags include flagName. Used by the CLI to format a helpful
// "--X is not valid for provider 'Y' (used by: Z)" error message.
func ProvidersSupportingFlag(flagName string) []string {
	var out []string
	for name, b := range registry {
		if slices.Contains(b.SupportedFlags, flagName) {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}
