package vertex

import (
	"github.com/AhmedAburady/imagine-cli/providers"
	"github.com/AhmedAburady/imagine-cli/providers/flagspec"
	"github.com/AhmedAburady/imagine-cli/providers/gemini"
)

// init self-registers the Vertex provider. Vertex serves Gemini's models, so
// it shares Gemini's options, flags, upscale, mask and describe setup.
func init() {
	info := (&Provider{}).Info()
	providers.Register("vertex", providers.Bundle{
		Factory:        New,
		BindFlags:      gemini.BindFlags,
		ReadFlags:      gemini.ReadFlags(info),
		ParseOptions:   gemini.ParseOptions(info),
		SupportedFlags: flagspec.FieldNames(gemini.Options{}),
		Examples:       gemini.Examples,
		Info:           info,
		ConfigSchema:   (&Provider{}).ConfigSchema(),
		Upscale:        gemini.UpscaleSpec(),
		Mask:           gemini.MaskSpec(),
		Vision:         gemini.VisionSpec(),
	})
}
