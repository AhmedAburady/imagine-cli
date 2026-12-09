package gemini

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/AhmedAburady/imagine-cli/internal/transport"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// Nano Banana 3 direct upsampling (imageConfig.task UPSCALE), shared by the
// Gemini and Vertex providers. Limits are Google's documented ones, and the
// 8K minimum was confirmed live on 2026-12-09.
const (
	upscaleMaxInputs = 14
	upscaleMinSide   = 16
	upscaleMaxSide   = 16384
	upscaleMaxPixels = 8192 * 8192
	upscaleMaxRatio  = 8

	// 8K takes a 2K-tier input: more than 2048 tiles of 32x32 px (partial
	// tiles count), or a long side of at least 4096 px. 2048x1024 (exactly
	// 2048 tiles) is refused; 2049x1024, 1500x1500 and 4096x512 pass.
	tile           = 32
	tiles8KMin     = 2048
	longSide8KMin  = 4096
	upscaleTaskAPI = "UPSCALE"
)

// UpscaleSpec is the Bundle.Upscale both Google providers register.
func UpscaleSpec() *providers.Upscale {
	return &providers.Upscale{
		Model:     ModelNB3,
		Sizes:     []string{"2K", "4K", "8K"},
		MaxInputs: upscaleMaxInputs,
		Check:     CheckUpscale,
	}
}

// CheckUpscale rejects an input the API refuses at this size, naming the fix.
func CheckUpscale(w, h int, size string) error {
	long, short := max(w, h), min(w, h)
	switch {
	case short < upscaleMinSide || long > upscaleMaxSide:
		return fmt.Errorf("%dx%d is outside the %d to %d px a side upscaling accepts", w, h, upscaleMinSide, upscaleMaxSide)
	case w*h > upscaleMaxPixels:
		return fmt.Errorf("%dx%d is over the 8192x8192 (67 MP) upscaling accepts", w, h)
	case long > short*upscaleMaxRatio:
		return fmt.Errorf("%dx%d is wider than the 1:8 to 8:1 aspect ratios upscaling accepts", w, h)
	case size == "8K" && !reaches8K(w, h):
		return fmt.Errorf("%dx%d is too small for 8K, which needs at least a 2K input: upscale it with -s 2K first, then run -s 8K on the result", w, h)
	}
	return nil
}

func reaches8K(w, h int) bool {
	tiles := ((w + tile - 1) / tile) * ((h + tile - 1) / tile)
	return tiles > tiles8KMin || max(w, h) >= longSide8KMin
}

// Upscale implements providers.Upscaler on the Gemini API.
func (p *Provider) Upscale(ctx context.Context, req providers.UpscaleRequest) (*providers.Response, error) {
	url := baseURL + ModelNB3 + ":generateContent"
	parsed, err := transport.PostJSON[geminiResponse](ctx, httpClient, url, transport.QueryKey("key", p.apiKey), buildUpscaleRequest(req, p.store))
	if err != nil {
		return nil, err
	}
	files, err := filesFrom(parsed)
	if err != nil {
		return nil, err
	}
	return UpscaleResponse(files, len(req.Images))
}

// buildUpscaleRequest sends images only: a text part, an aspect ratio or a
// tool each return a 400 for the upscale task.
func buildUpscaleRequest(req providers.UpscaleRequest, store *bool) geminiRequest {
	parts := make([]part, 0, len(req.Images))
	for _, ref := range req.Images {
		parts = append(parts, part{InlineData: &inlineData{
			MimeType: ref.MimeType,
			Data:     base64.StdEncoding.EncodeToString(ref.Data),
		}})
	}
	return geminiRequest{
		Contents: []content{{Parts: parts}},
		GenerationConfig: generationConfig{
			ResponseModalities: []string{"IMAGE"},
			ImageConfig:        imageConfig{ImageSize: req.Size, Task: upscaleTaskAPI},
			ResponseFormat:     &responseFormat{Image: &imageFormat{MimeType: wireMIME(req.OutputMIME)}},
		},
		Store: store,
	}
}

// UpscaleResponse maps the returned images to the inputs, one each in input
// order, and refuses a count mismatch rather than mislabel a file.
func UpscaleResponse(files []providers.File, inputs int) (*providers.Response, error) {
	if len(files) != inputs {
		return nil, fmt.Errorf("upscale returned %d images for %d inputs", len(files), inputs)
	}
	out := make([]providers.GeneratedImage, len(files))
	for i, f := range files {
		out[i] = providers.GeneratedImage{File: f}
	}
	return &providers.Response{Images: out}, nil
}

// Compile-time check: the Gemini provider upscales.
var _ providers.Upscaler = (*Provider)(nil)
