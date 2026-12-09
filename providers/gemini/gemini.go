// Package gemini implements the Provider interface for Google's Gemini image
// models, using the public generativelanguage REST API (API key auth).
//
// For Gemini via Vertex AI (service-account auth, enterprise quota), see the
// sibling `providers/vertex` package.
package gemini

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/internal/transport"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// Stays v1beta: v1 rejects image search as a tool ("not enabled for api
// version v1"), though it serves plain generation fine.
const baseURL = "https://generativelanguage.googleapis.com/v1beta/models/"

// httpClient is shared by all Provider instances via package-level init.
// transport.NewClient provides pooling defaults.
var httpClient = transport.NewClient(RequestTimeout)

// Provider is the Gemini direct-REST implementation of providers.Provider.
type Provider struct {
	apiKey      string
	visionModel string
	store       *bool // nil: the project's logging setting decides
}

// New builds a Gemini provider from auth. Errors when api_key is empty.
func New(auth providers.Auth) (providers.Provider, error) {
	key := auth.Get("api_key")
	if key == "" {
		return nil, errors.New("gemini provider requires providers.gemini.api_key in ~/.config/imagine/config.yaml")
	}
	store, err := parseStore(auth.Get("store"))
	if err != nil {
		return nil, err
	}
	return &Provider{apiKey: key, visionModel: auth.Get("vision_model"), store: store}, nil
}

// parseStore reads the optional store setting. Empty sends nothing, so the
// project's Logs and Datasets setting applies (new paid projects log
// generateContent requests by default since 2026-10-26).
func parseStore(raw string) (*bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return nil, nil
	case "true":
		v := true
		return &v, nil
	case "false":
		v := false
		return &v, nil
	}
	return nil, fmt.Errorf("providers.gemini.store must be true or false, got %q", raw)
}

// ConfigSchema declares the fields `imagine providers add gemini` collects.
func (p *Provider) ConfigSchema() []providers.ConfigField {
	return []providers.ConfigField{
		{
			Key:         "api_key",
			Title:       "API Key",
			Description: "Gemini API key from Google AI Studio (aistudio.google.com/app/apikey)",
			Secret:      true,
			Required:    true,
		},
		{
			Key:         "vision_model",
			Title:       "Vision Model",
			Description: "Model for `imagine describe` (a multimodal Gemini model; default gemini-4-neon)",
			Default:     DefaultVisionModel,
		},
		{
			Key:         "store",
			Title:       "Store Requests",
			Description: "false keeps requests out of Gemini API logs; empty follows the project setting",
		},
	}
}

// Info returns Gemini's static metadata.
func (p *Provider) Info() providers.Info {
	return providers.Info{
		Name:         "gemini",
		DisplayName:  "Google Gemini",
		Summary:      "Google Gemini image models via generativelanguage.googleapis.com",
		DefaultModel: ModelNB3,
		Models:       Models(false),
		Capabilities: providers.Capabilities{
			Edit:         true,
			Grounding:    true,
			Thinking:     true,
			ImageSearch:  true,
			MaxBatchN:    1,
			Sizes:        Sizes(),
			AspectRatios: AspectRatios(),
		},
	}
}

// Generate performs one Gemini API call for a single image (MaxBatchN=1).
func (p *Provider) Generate(ctx context.Context, req providers.Request) (*providers.Response, error) {
	opts, ok := req.Options.(*Options)
	if !ok {
		return nil, fmt.Errorf("gemini: internal: expected *Options, got %T", req.Options)
	}

	url := baseURL + opts.Model + ":generateContent"
	if req.Masked != nil {
		return RunMaskChain(ctx, req.Masked, func(ctx context.Context, base images.Reference, region providers.MaskRegion) (providers.File, error) {
			parsed, err := transport.PostJSON[geminiResponse](ctx, httpClient, url, transport.QueryKey("key", p.apiKey), buildMaskedRequest(base, region, req.References, opts, p.store))
			if err != nil {
				return providers.File{}, err
			}
			files, err := filesFrom(parsed)
			if err != nil {
				return providers.File{}, err
			}
			return files[0], nil
		})
	}

	body := buildRequest(req.Prompt, req.References, opts, p.store)
	parsed, err := transport.PostJSON[geminiResponse](ctx, httpClient, url, transport.QueryKey("key", p.apiKey), body)
	if err != nil {
		return nil, err
	}
	return imagesFrom(parsed)
}

// buildMaskedRequest is buildRequest for one mask region: the base tagged
// BASE_IMAGE, the mask tagged MASK, then any references and the prompt. The
// size is left unsent: the output keeps the base image's size, and 4K or 8K
// returns a 400.
func buildMaskedRequest(base images.Reference, region providers.MaskRegion, refs []images.Reference, opts *Options, store *bool) geminiRequest {
	body := buildRequest(region.Prompt, refs, opts, store)
	parts := []part{
		{InlineData: inline(base), ImageMetadata: &imageMetadata{ReferenceType: "BASE_IMAGE"}},
		{InlineData: inline(region.Mask), ImageMetadata: &imageMetadata{ReferenceType: "MASK"}},
	}
	for _, ref := range refs {
		parts = append(parts, part{InlineData: inline(ref)})
	}
	body.Contents[0].Parts = append(parts, part{Text: region.Prompt})
	body.GenerationConfig.ImageConfig.ImageSize = ""
	body.GenerationConfig.ImageConfig.AspectRatio = ""
	return body
}

func inline(ref images.Reference) *inlineData {
	return &inlineData{MimeType: ref.MimeType, Data: base64.StdEncoding.EncodeToString(ref.Data)}
}

// imagesFrom reads one output's files from a generateContent response.
func imagesFrom(parsed *geminiResponse) (*providers.Response, error) {
	files, err := filesFrom(parsed)
	if err != nil {
		return nil, err
	}
	return &providers.Response{Images: []providers.GeneratedImage{{File: files[0], Extra: files[1:]}}}, nil
}

// filesFrom returns every image part of a response, in order. Thought parts
// are interim drafts and are skipped. With no image it surfaces the API's
// explanatory text, when there is any.
func filesFrom(parsed *geminiResponse) ([]providers.File, error) {
	var files []providers.File
	for _, c := range parsed.Candidates {
		for _, pt := range c.Content.Parts {
			if pt.Thought || pt.InlineData == nil || !strings.HasPrefix(pt.InlineData.MimeType, "image/") {
				continue
			}
			data, err := transport.DecodeB64(pt.InlineData.Data)
			if err != nil {
				return nil, err
			}
			files = append(files, providers.File{Data: data, MimeType: pt.InlineData.MimeType})
		}
	}
	if len(files) > 0 {
		return files, nil
	}
	for _, c := range parsed.Candidates {
		for _, pt := range c.Content.Parts {
			if pt.Text != "" {
				return nil, fmt.Errorf("no image in response. API said: %s", pt.Text)
			}
		}
	}
	return nil, errors.New("no image in response")
}

// buildRequest assembles the generateContent body; pure, so tests can pin it.
func buildRequest(prompt string, refs []images.Reference, opts *Options, store *bool) geminiRequest {
	parts := []part{{Text: prompt}}
	for _, ref := range refs {
		parts = append(parts, part{
			InlineData: &inlineData{
				MimeType: ref.MimeType,
				Data:     base64.StdEncoding.EncodeToString(ref.Data),
			},
		})
	}

	body := geminiRequest{
		Contents: []content{{Parts: parts}},
		GenerationConfig: generationConfig{
			ResponseModalities: []string{"TEXT", "IMAGE"},
			ImageConfig: imageConfig{
				AspectRatio: opts.AspectRatio,
				ImageSize:   opts.Size,
				Background:  strings.ToUpper(opts.Background),
				Task:        opts.ImageTask(),
			},
		},
		Store: store,
	}
	if gs := buildSearchTool(opts.Grounding, opts.ImageSearch); gs != nil {
		body.Tools = append(body.Tools, tool{GoogleSearch: gs})
	}
	if opts.Thinking != "" {
		body.GenerationConfig.ThinkingConfig = &thinkingConfig{ThinkingLevel: opts.Thinking}
	}
	if TakesOutputFormat(opts.Model) {
		body.GenerationConfig.ResponseFormat = &responseFormat{Image: &imageFormat{MimeType: wireMIME(opts.OutputMIME)}}
	}

	return body
}

// buildSearchTool nests image search inside google_search per the current docs.
// Grounding alone stays a bare googleSearch, which is what it has always sent.
func buildSearchTool(grounding, images bool) *googleSearch {
	if !images {
		if !grounding {
			return nil
		}
		return &googleSearch{}
	}
	st := &searchTypes{ImageSearch: &struct{}{}}
	if grounding {
		st.WebSearch = &struct{}{}
	}
	return &googleSearch{SearchTypes: st}
}

// -- Wire types (private). -----------------------------------------------------

type inlineData struct {
	MimeType string `json:"mime_type"`
	Data     string `json:"data"`
}

type part struct {
	Text          string         `json:"text,omitempty"`
	InlineData    *inlineData    `json:"inline_data,omitempty"`
	ImageMetadata *imageMetadata `json:"imageMetadata,omitempty"`
}

// imageMetadata tags an input image's role in a mask edit.
type imageMetadata struct {
	ReferenceType string `json:"referenceType"` // BASE_IMAGE or MASK
}

type content struct {
	Parts []part `json:"parts"`
}

type imageConfig struct {
	AspectRatio string `json:"aspectRatio,omitempty"`
	ImageSize   string `json:"imageSize,omitempty"`
	Background  string `json:"background,omitempty"` // AUTO, OPAQUE, TRANSPARENT
	Task        string `json:"task,omitempty"`       // SVG_LAYERING
}

type generationConfig struct {
	ResponseModalities []string        `json:"responseModalities"`
	ImageConfig        imageConfig     `json:"imageConfig"`
	ThinkingConfig     *thinkingConfig `json:"thinkingConfig,omitempty"`
	ResponseFormat     *responseFormat `json:"responseFormat,omitempty"`
}

// responseFormat names the output image format. The Gemini API takes it here,
// not in imageConfig.imageOutputOptions (Vertex only).
type responseFormat struct {
	Image *imageFormat `json:"image,omitempty"`
}

type imageFormat struct {
	MimeType string `json:"mimeType"`
}

// wireMIME maps a MIME type to the Gemini API's ImageResponseFormat enum.
func wireMIME(mime string) string {
	if mime == MIMEJPEG {
		return "IMAGE_JPEG"
	}
	return "IMAGE_PNG"
}

type thinkingConfig struct {
	ThinkingLevel string `json:"thinkingLevel"`
}

type searchTypes struct {
	WebSearch   *struct{} `json:"webSearch,omitempty"`
	ImageSearch *struct{} `json:"imageSearch,omitempty"`
}

type googleSearch struct {
	SearchTypes *searchTypes `json:"searchTypes,omitempty"`
}

type tool struct {
	GoogleSearch *googleSearch `json:"googleSearch,omitempty"`
}

type geminiRequest struct {
	Contents         []content        `json:"contents"`
	GenerationConfig generationConfig `json:"generationConfig"`
	Tools            []tool           `json:"tools,omitempty"`
	Store            *bool            `json:"store,omitempty"`
}

type responseInlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type responsePart struct {
	Text       string              `json:"text,omitempty"`
	InlineData *responseInlineData `json:"inlineData,omitempty"`
	Thought    bool                `json:"thought,omitempty"`
}

type responseContent struct {
	Parts []responsePart `json:"parts"`
	Role  string         `json:"role"`
}

type candidate struct {
	Content responseContent `json:"content"`
}

type geminiResponse struct {
	Candidates []candidate `json:"candidates"`
}
