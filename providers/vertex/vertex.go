// Package vertex implements the Provider interface for Gemini image models
// accessed via Google Vertex AI (GCP project + Application Default Credentials,
// not an API key). Supports grounding + thinking, same model lineup as the
// direct Gemini provider but under a different auth/transport.
package vertex

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/genai"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
	"github.com/AhmedAburady/imagine-cli/providers/gemini"
)

// Provider is the Vertex AI implementation of providers.Provider.
type Provider struct {
	project     string
	location    string
	visionModel string
}

// New builds a Vertex provider. Reads gcp_project and location from the
// flat auth map.
func New(auth providers.Auth) (providers.Provider, error) {
	project := auth.Get("gcp_project")
	if project == "" {
		return nil, errors.New("vertex provider requires providers.vertex.gcp_project in ~/.config/imagine/config.yaml")
	}
	location := auth.Get("location")
	if location == "" {
		location = "global"
	}
	return &Provider{project: project, location: location, visionModel: auth.Get("vision_model")}, nil
}

// ConfigSchema declares the fields `imagine providers add vertex` collects.
// Vertex uses Application Default Credentials — no API key in config.
func (p *Provider) ConfigSchema() []providers.ConfigField {
	return []providers.ConfigField{
		{
			Key:         "gcp_project",
			Title:       "GCP Project",
			Description: "GCP project ID with the Vertex AI API enabled",
			Required:    true,
		},
		{
			Key:         "location",
			Title:       "Location",
			Description: "Vertex AI region (default: global)",
			Default:     "global",
		},
		{
			Key:         "vision_model",
			Title:       "Vision Model",
			Description: "Model for `imagine describe` (a multimodal Gemini model; default gemini-4-neon)",
			Default:     DefaultVisionModel,
		},
	}
}

// Info mirrors Gemini's models (Vertex is Gemini under a different transport).
func (p *Provider) Info() providers.Info {
	return providers.Info{
		Name:         "vertex",
		DisplayName:  "Vertex AI (Gemini)",
		Summary:      "Gemini models via Google Vertex AI (GCP project + ADC auth)",
		DefaultModel: gemini.ModelNB3,
		Models:       gemini.Models(true),
		Capabilities: providers.Capabilities{
			Edit:         true,
			Grounding:    true,
			Thinking:     true,
			ImageSearch:  true,
			MaxBatchN:    1,
			Sizes:        gemini.Sizes(),
			AspectRatios: gemini.AspectRatios(),
		},
	}
}

// searchTool mirrors the Gemini provider's buildSearchTool: image search
// nests under google_search.searchTypes, and web search joins it only when
// grounding is on. Grounding alone stays a bare googleSearch.
func searchTool(grounding, images bool) *genai.GoogleSearch {
	if !images {
		if !grounding {
			return nil
		}
		return &genai.GoogleSearch{}
	}
	st := &genai.SearchTypes{ImageSearch: &genai.ImageSearch{}}
	if grounding {
		st.WebSearch = &genai.WebSearch{}
	}
	return &genai.GoogleSearch{SearchTypes: st}
}

// checkLocation turns Vertex's opaque 404 for a regional endpoint into a fix.
func checkLocation(model, location string) error {
	if location == "global" || !gemini.GlobalOnly(model) {
		return nil
	}
	return fmt.Errorf("model %q is served only in the Vertex \"global\" location (configured: %q); set providers.vertex.location to global", model, location)
}

// Generate runs one image generation via Vertex. MaxBatchN=1.
func (p *Provider) Generate(ctx context.Context, req providers.Request) (*providers.Response, error) {
	opts, ok := req.Options.(*gemini.Options)
	if !ok {
		return nil, fmt.Errorf("vertex: internal: expected *gemini.Options, got %T", req.Options)
	}
	if err := checkLocation(opts.Model, p.location); err != nil {
		return nil, err
	}

	client, err := p.client(ctx)
	if err != nil {
		return nil, err
	}

	if req.Masked != nil {
		return gemini.RunMaskChain(ctx, req.Masked, func(ctx context.Context, base images.Reference, region providers.MaskRegion) (providers.File, error) {
			tagged := []*genai.Part{
				{InlineData: blob(base), ImageMetadata: &genai.ImageMetadata{ReferenceType: genai.ImageReferenceTypeBaseImage}},
				{InlineData: blob(region.Mask), ImageMetadata: &genai.ImageMetadata{ReferenceType: genai.ImageReferenceTypeMask}},
			}
			// The output keeps the base image's size: send none (4K or 8K is a 400).
			cfg := generateConfig(opts)
			cfg.ImageConfig.ImageSize, cfg.ImageConfig.AspectRatio = "", ""
			parts := append(append(tagged, refParts(req.References)...), genai.NewPartFromText(region.Prompt))
			resp, err := client.Models.GenerateContent(ctx, opts.Model, turn(parts...), cfg)
			if err != nil {
				return providers.File{}, fmt.Errorf("generation failed: %w", err)
			}
			files, err := filesOf(resp)
			if err != nil {
				return providers.File{}, err
			}
			return files[0], nil
		})
	}

	parts := append([]*genai.Part{genai.NewPartFromText(req.Prompt)}, refParts(req.References)...)
	resp, err := client.Models.GenerateContent(ctx, opts.Model, turn(parts...), generateConfig(opts))
	if err != nil {
		return nil, fmt.Errorf("generation failed: %w", err)
	}

	// Every image part belongs to this one output: layers, cutouts, or a
	// layered SVG and its preview.
	files, err := filesOf(resp)
	if err != nil {
		return nil, err
	}
	return &providers.Response{Images: []providers.GeneratedImage{{File: files[0], Extra: files[1:]}}}, nil
}

// turn wraps parts as one user turn.
func turn(parts ...*genai.Part) []*genai.Content {
	return []*genai.Content{{Parts: parts, Role: "user"}}
}

// refParts are the reference images. Vertex takes raw bytes, no base64.
func refParts(refs []images.Reference) []*genai.Part {
	parts := make([]*genai.Part, 0, len(refs))
	for _, ref := range refs {
		parts = append(parts, &genai.Part{InlineData: blob(ref)})
	}
	return parts
}

func blob(ref images.Reference) *genai.Blob {
	return &genai.Blob{MIMEType: ref.MimeType, Data: ref.Data}
}

// generateConfig maps Options onto the request config.
func generateConfig(opts *gemini.Options) *genai.GenerateContentConfig {
	cfg := &genai.GenerateContentConfig{ResponseModalities: []string{"TEXT", "IMAGE"}}
	// The SDK omits empty fields, so an unset size or ratio stays unsent.
	cfg.ImageConfig = &genai.ImageConfig{
		AspectRatio: opts.AspectRatio,
		ImageSize:   opts.Size,
		Background:  genai.Background(strings.ToUpper(opts.Background)),
		Task:        genai.ImageTask(opts.ImageTask()),
	}
	if gemini.TakesOutputFormat(opts.Model) {
		cfg.ImageConfig.ImageOutputOptions = &genai.ImageConfigImageOutputOptions{MIMEType: opts.OutputMIME}
	}
	if gs := searchTool(opts.Grounding, opts.ImageSearch); gs != nil {
		cfg.Tools = append(cfg.Tools, &genai.Tool{GoogleSearch: gs})
	}
	if opts.Thinking != "" {
		cfg.ThinkingConfig = &genai.ThinkingConfig{ThinkingLevel: genai.ThinkingLevel(opts.Thinking)}
	}
	return cfg
}

// client builds a Vertex client with the long image-call timeout.
func (p *Provider) client(ctx context.Context) (*genai.Client, error) {
	timeout := gemini.RequestTimeout
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Project:     p.project,
		Location:    p.location,
		Backend:     genai.BackendVertexAI,
		HTTPOptions: genai.HTTPOptions{Timeout: &timeout},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Vertex AI client: %w", err)
	}
	return client, nil
}

// filesOf returns every image part of a response, in order. Thought parts
// are interim drafts and are skipped. With no image it surfaces the API's
// explanatory text, when there is any.
func filesOf(resp *genai.GenerateContentResponse) ([]providers.File, error) {
	var files []providers.File
	for _, c := range resp.Candidates {
		if c.Content == nil {
			continue
		}
		for _, pt := range c.Content.Parts {
			if pt.Thought || pt.InlineData == nil || len(pt.InlineData.Data) == 0 || !strings.HasPrefix(pt.InlineData.MIMEType, "image/") {
				continue
			}
			files = append(files, providers.File{Data: pt.InlineData.Data, MimeType: pt.InlineData.MIMEType})
		}
	}
	if len(files) > 0 {
		return files, nil
	}
	for _, c := range resp.Candidates {
		if c.Content == nil {
			continue
		}
		for _, pt := range c.Content.Parts {
			if pt.Text != "" {
				return nil, fmt.Errorf("no image in response. API said: %s", pt.Text)
			}
		}
	}
	return nil, errors.New("no image in response")
}
