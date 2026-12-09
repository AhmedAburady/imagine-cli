package vertex

import (
	"context"
	"fmt"

	"google.golang.org/genai"

	"github.com/AhmedAburady/imagine-cli/providers"
	"github.com/AhmedAburady/imagine-cli/providers/gemini"
)

// Upscale implements providers.Upscaler on Vertex: Nano Banana 3 direct
// upsampling, served from the global location only.
func (p *Provider) Upscale(ctx context.Context, req providers.UpscaleRequest) (*providers.Response, error) {
	if err := checkLocation(gemini.ModelNB3, p.location); err != nil {
		return nil, err
	}
	client, err := p.client(ctx)
	if err != nil {
		return nil, err
	}

	// Images only: a text part, an aspect ratio or a tool each return a 400.
	parts := make([]*genai.Part, 0, len(req.Images))
	for _, ref := range req.Images {
		parts = append(parts, &genai.Part{InlineData: &genai.Blob{MIMEType: ref.MimeType, Data: ref.Data}})
	}
	resp, err := client.Models.GenerateContent(ctx, gemini.ModelNB3,
		[]*genai.Content{{Parts: parts, Role: "user"}},
		&genai.GenerateContentConfig{
			ResponseModalities: []string{"IMAGE"},
			ImageConfig: &genai.ImageConfig{
				ImageSize:          req.Size,
				Task:               genai.ImageTaskUpscale,
				ImageOutputOptions: &genai.ImageConfigImageOutputOptions{MIMEType: req.OutputMIME},
			},
		})
	if err != nil {
		return nil, fmt.Errorf("upscale failed: %w", err)
	}
	files, err := filesOf(resp)
	if err != nil {
		return nil, err
	}
	return gemini.UpscaleResponse(files, len(req.Images))
}

// Compile-time check: the Vertex provider upscales.
var _ providers.Upscaler = (*Provider)(nil)
