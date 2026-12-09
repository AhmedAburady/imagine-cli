package gemini

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/AhmedAburady/imagine-cli/providers"
)

// Canonical model IDs, as Google lists them. Deprecated IDs are not accepted.
const (
	ModelNB3       = "gemini-nano-banana-3"
	ModelFlash     = "gemini-nano-banana-2.1"
	ModelPro       = "gemini-3-pro-image"
	ModelFlashLite = "gemini-3.1-flash-lite-image"
)

// RequestTimeout bounds one image call on both platforms. Google asks for at
// least 300s on 4K and 8K output, layer splits and layered SVG; 8K at high
// thinking can take longer still.
const RequestTimeout = 10 * time.Minute

// modelSpec is the single per-model table. Info.Models (Gemini and Vertex),
// the thinking gate, the Vertex location check and the output-format choice
// all derive from it, so adding a model touches this table only.
type modelSpec struct {
	ID          string
	Aliases     []string
	Description string
	Flags       []string // model-gated flags it honours
	Sizes       []string
	Thinking    []string // accepted --thinking levels; nil: none
	GlobalOnly  bool     // Vertex serves it from the global location alone

	// OutputFormat: the model takes an output MIME type and, without one,
	// returns opaque images as JPEG, so the request names the -f format.
	OutputFormat bool

	// MultiFile: an output can hold several files (see providers.ModelInfo).
	MultiFile bool
}

var (
	thinkingFull = []string{"MINIMAL", "MEDIUM", "HIGH"}
	thinkingLite = []string{"MINIMAL", "HIGH"}
)

var modelSpecs = []modelSpec{
	{
		ID:           ModelNB3,
		Aliases:      []string{"nb3", "banana3"},
		Description:  "Nano Banana 3 (default): most precise edits, 1K to 8K, transparent backgrounds, layered SVG, mask edits; supports --thinking, --image-search, --background, --svg and --mask.",
		Flags:        []string{"grounding", "thinking", "image-search", "background", "svg", "mask", "mask-file"},
		Sizes:        []string{"1K", "2K", "4K", "8K"},
		Thinking:     thinkingFull,
		GlobalOnly:   true,
		OutputFormat: true,
		MultiFile:    true,
	},
	{
		ID:          ModelFlash,
		Aliases:     []string{"flash"},
		Description: "Nano Banana 2.1: fast and low-cost, 1K to 4K; supports --thinking and --image-search.",
		Flags:       []string{"grounding", "thinking", "image-search"},
		Sizes:       []string{"1K", "2K", "4K"},
		Thinking:    thinkingFull,
		GlobalOnly:  true,
	},
	{
		ID:          ModelPro,
		Aliases:     []string{"pro"},
		Description: "Nano Banana Pro: studio-quality text and layouts, 1K to 4K; no --thinking or --image-search.",
		Flags:       []string{"grounding"},
		Sizes:       []string{"1K", "2K", "4K"},
	},
	{
		ID:          ModelFlashLite,
		Aliases:     []string{"flash-lite", "lite"},
		Description: "Nano Banana 2 Lite: fastest and cheapest, 1K only; --thinking minimal or high, no grounding.",
		Flags:       []string{"thinking"},
		Sizes:       []string{"1K"},
		Thinking:    thinkingLite,
	},
}

func spec(model string) (modelSpec, bool) {
	i := slices.IndexFunc(modelSpecs, func(s modelSpec) bool { return s.ID == model })
	if i < 0 {
		return modelSpec{}, false
	}
	return modelSpecs[i], true
}

// Models builds Info.Models for Gemini (vertex false) or Vertex (vertex true,
// which notes the models it serves from the global location alone).
func Models(vertex bool) []providers.ModelInfo {
	out := make([]providers.ModelInfo, 0, len(modelSpecs))
	for _, s := range modelSpecs {
		desc := s.Description
		if vertex && s.GlobalOnly {
			desc += " Global location only."
		}
		out = append(out, providers.ModelInfo{
			ID:             s.ID,
			Aliases:        slices.Clone(s.Aliases),
			Description:    desc,
			SupportedFlags: slices.Clone(s.Flags),
			Sizes:          slices.Clone(s.Sizes),
			MultiFile:      s.MultiFile,
		})
	}
	return out
}

// Sizes is the union of every model's sizes, the provider-wide -s set.
func Sizes() []string { return []string{"1K", "2K", "4K", "8K"} }

// AspectRatios is the set every current model accepts.
func AspectRatios() []string {
	return []string{
		"1:1", "1:4", "1:8", "2:3", "3:2", "3:4", "4:1",
		"4:3", "4:5", "5:4", "8:1", "9:16", "16:9", "21:9",
	}
}

// GlobalOnly reports whether Vertex serves the model from the global
// location alone.
func GlobalOnly(model string) bool {
	s, ok := spec(model)
	return ok && s.GlobalOnly
}

// TakesOutputFormat reports whether the request should name the output MIME
// type for this model.
func TakesOutputFormat(model string) bool {
	s, ok := spec(model)
	return ok && s.OutputFormat
}

// thinkingLevels lists the --thinking values a model documents; nil means the
// model takes no thinking level at all (CheckModel reports that case).
func thinkingLevels(model string) []string {
	s, _ := spec(model)
	return s.Thinking
}

// checkThinking turns an opaque API 400 into a local error naming the model.
func checkThinking(model, level string) error {
	levels := thinkingLevels(model)
	if level == "" || len(levels) == 0 || slices.Contains(levels, level) {
		return nil
	}
	return fmt.Errorf("--thinking %s is not supported by model %q (supported: %s)",
		strings.ToLower(level), model, strings.ToLower(strings.Join(levels, ", ")))
}
