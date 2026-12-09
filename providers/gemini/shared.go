package gemini

import (
	"github.com/spf13/cobra"

	"github.com/AhmedAburady/imagine-cli/internal/gvision"
	"github.com/AhmedAburady/imagine-cli/providers"
	"github.com/AhmedAburady/imagine-cli/providers/flagspec"
)

// The parts of a provider that Vertex shares with Gemini: it serves the
// same models, so it takes the same flags, capabilities and describe setup.

// Capabilities are the Google image models' capabilities, on either
// transport.
func Capabilities() providers.Capabilities {
	return providers.Capabilities{
		Edit:         true,
		Grounding:    true,
		Thinking:     true,
		ImageSearch:  true,
		MaxBatchN:    1,
		Sizes:        Sizes(),
		AspectRatios: AspectRatios(),
	}
}

// BindFlags binds Options' flags. flagspec.Bind is idempotent by flag name,
// so it is safe alongside the other providers; it panics on malformed tags
// (a programmer error, caught at init).
func BindFlags(cmd *cobra.Command) { flagspec.Bind(cmd, Options{}) }

// VisionSpec is `imagine describe` on the Google models.
func VisionSpec() *providers.Vision {
	return &providers.Vision{
		DefaultModel:  DefaultVisionModel,
		Efforts:       VisionEfforts(),
		DefaultEffort: gvision.DefaultEffort,
	}
}

// VisionModelField is the config field naming the describe model. The
// default is shown from Default, not repeated in the description.
func VisionModelField() providers.ConfigField {
	return providers.ConfigField{
		Key:         "vision_model",
		Title:       "Vision Model",
		Description: "Model for `imagine describe` (a multimodal Gemini model)",
		Default:     DefaultVisionModel,
	}
}
