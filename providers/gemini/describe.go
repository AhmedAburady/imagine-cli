package gemini

import (
	"context"

	"google.golang.org/genai"

	"github.com/AhmedAburady/imagine-cli/internal/gvision"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// DefaultVisionModel is GA on both the Gemini API (paid tier) and Vertex
// (global, us, eu); the Vertex provider reuses it. Any other model, such as
// gemini-4-carbon or gemini-3.8-flash, stays reachable with -m.
const DefaultVisionModel = "gemini-4-neon"

// visionEfforts are gemini-4-neon's thinking levels; "minimal" returns a 400.
func visionEfforts() []string { return []string{"low", "medium", "high", "xhigh"} }

func (p *Provider) Describe(ctx context.Context, req providers.DescribeRequest) (*providers.ImageDescription, error) {
	model := req.Model
	if model == "" {
		model = p.visionModel
	}
	if model == "" {
		model = DefaultVisionModel
	}
	return gvision.Describe(ctx, &genai.ClientConfig{APIKey: p.apiKey}, model, req, p.store)
}

func (p *Provider) DefaultInstructions() (text, json string) {
	return gvision.TextInstruction, gvision.JSONInstruction
}
