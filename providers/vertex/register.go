package vertex

import (
	"github.com/spf13/cobra"

	"github.com/AhmedAburady/imagine-cli/internal/gvision"
	"github.com/AhmedAburady/imagine-cli/providers"
	"github.com/AhmedAburady/imagine-cli/providers/flagspec"
	"github.com/AhmedAburady/imagine-cli/providers/gemini"
)

// init self-registers the Vertex provider. Vertex serves Gemini's models, so
// it binds and parses gemini.Options through providers/flagspec.
func init() {
	info := (&Provider{}).Info()
	providers.Register("vertex", providers.Bundle{
		Factory: New,
		BindFlags: func(cmd *cobra.Command) {
			// flagspec.Bind is idempotent by flag name: safe alongside the other
			// providers. Panics on malformed tags (programmer error at init time).
			flagspec.Bind(cmd, gemini.Options{})
		},
		ReadFlags:      gemini.ReadFlags(info),
		ParseOptions:   gemini.ParseOptions(info),
		SupportedFlags: flagspec.FieldNames(gemini.Options{}),
		Examples:       gemini.Examples, // Vertex reuses Gemini's examples
		Info:           info,
		ConfigSchema:   (&Provider{}).ConfigSchema(),
		Upscale:        gemini.UpscaleSpec(),
		Mask:           gemini.MaskSpec(),
		Vision: &providers.Vision{
			DefaultModel:  DefaultVisionModel,
			Efforts:       gemini.VisionEfforts(),
			DefaultEffort: gvision.DefaultEffort,
		},
	})
}
