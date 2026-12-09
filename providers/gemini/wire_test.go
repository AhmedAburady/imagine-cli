package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// The Gemini API takes the output format under generationConfig.responseFormat
// (imageConfig.imageOutputOptions is Vertex only and returns a 400 here).
func TestOutputFormat_OnTheWire(t *testing.T) {
	cases := []struct {
		model, mime, want string
		has               bool
	}{
		{ModelNB3, images.MIMEPNG, `"responseFormat":{"image":{"mimeType":"IMAGE_PNG"}}`, true},
		{ModelNB3, images.MIMEJPEG, `"responseFormat":{"image":{"mimeType":"IMAGE_JPEG"}}`, true},
		{ModelFlash, images.MIMEPNG, `"responseFormat"`, false},
		{ModelPro, images.MIMEJPEG, `"responseFormat"`, false},
	}
	for _, c := range cases {
		body, err := json.Marshal(buildRequest("p", nil, &Options{Model: c.model, Size: "1K", OutputMIME: c.mime}, nil))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(body), c.want) != c.has {
			t.Errorf("%s %s: body %s, want contains %s = %v", c.model, c.mime, body, c.want, c.has)
		}
	}
}

func TestBackground_OnTheWire(t *testing.T) {
	for bg, want := range map[string]string{
		"":            `"imageConfig":{"imageSize":"1K"}`,
		"transparent": `"background":"TRANSPARENT"`,
		"opaque":      `"background":"OPAQUE"`,
	} {
		body, err := json.Marshal(buildRequest("p", nil, &Options{Model: ModelNB3, Size: "1K", Background: bg}, nil))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), want) {
			t.Errorf("background %q: body %s, want %s", bg, body, want)
		}
	}
}

func TestSVG_OnTheWire(t *testing.T) {
	body, err := json.Marshal(buildRequest("p", nil, &Options{Model: ModelNB3, Size: "1K", SVG: true}, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"task":"SVG_LAYERING"`) {
		t.Errorf("body %s, want imageConfig.task SVG_LAYERING", body)
	}
}

// Shapes as Nano Banana 3 returns them (probed live 2026-12-09): SVG layering
// interleaves MEDIA_PROCESSING tool parts before the SVG and its PNG preview;
// thought parts are drafts and never saved.
func TestImagesFrom_ResponseShapes(t *testing.T) {
	const raw = `{"candidates":[{"content":{"parts":[
		{"thoughtSignature":"x","toolCall":{"toolType":"MEDIA_PROCESSING","id":"1"}},
		{"thoughtSignature":"x","toolResponse":{"toolType":"MEDIA_PROCESSING","id":"1"}},
		{"thought":true,"inlineData":{"mimeType":"image/png","data":"ZHJhZnQ="}},
		{"inlineData":{"mimeType":"image/svg+xml","data":"PHN2Zy8+"}},
		{"inlineData":{"mimeType":"image/png","data":"cHJldmlldw=="},"thoughtSignature":"x"}
	]}}]}`
	var parsed geminiResponse
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatal(err)
	}
	resp, err := imagesFrom(&parsed)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Images) != 1 {
		t.Fatalf("got %d outputs, want 1", len(resp.Images))
	}
	img := resp.Images[0]
	if img.MimeType != "image/svg+xml" || string(img.Data) != "<svg/>" {
		t.Errorf("first file: %s %q, want the SVG", img.MimeType, img.Data)
	}
	if len(img.Extra) != 1 || string(img.Extra[0].Data) != "preview" {
		t.Errorf("extra files: %+v, want the PNG preview only", img.Extra)
	}
}

func TestImagesFrom_TextOnlySurfacesTheReason(t *testing.T) {
	var parsed geminiResponse
	_ = json.Unmarshal([]byte(`{"candidates":[{"content":{"parts":[{"text":"I can't draw that."}]}}]}`), &parsed)
	if _, err := imagesFrom(&parsed); err == nil || !strings.Contains(err.Error(), "I can't draw that.") {
		t.Errorf("want the API's text in the error, got %v", err)
	}
}

// A mask edit tags the base and the mask, keeps references after them, puts
// the prompt last, and sends no size (the output keeps the base's size).
func TestMaskedRequest_OnTheWire(t *testing.T) {
	base := images.Reference{MimeType: "image/png", Data: []byte("base")}
	mask := images.Reference{MimeType: "image/png", Data: []byte("mask")}
	ref := images.Reference{MimeType: "image/jpeg", Data: []byte("ref")}
	req := buildMaskedRequest(base, providers.MaskRegion{Mask: mask, Prompt: "make it blue"}, []images.Reference{ref},
		&Options{Model: ModelNB3, Size: "2K", AspectRatio: "16:9", OutputMIME: images.MIMEPNG}, nil)
	parts := req.Contents[0].Parts
	if len(parts) != 4 {
		t.Fatalf("got %d parts, want base, mask, reference, prompt", len(parts))
	}
	if parts[0].ImageMetadata == nil || parts[0].ImageMetadata.ReferenceType != "BASE_IMAGE" ||
		parts[1].ImageMetadata == nil || parts[1].ImageMetadata.ReferenceType != "MASK" ||
		parts[2].ImageMetadata != nil || parts[3].Text != "make it blue" {
		t.Errorf("parts out of shape: %+v", parts)
	}
	body, _ := json.Marshal(req)
	for _, banned := range []string{`"imageSize"`, `"aspectRatio"`} {
		if strings.Contains(string(body), banned) {
			t.Errorf("body must not carry %s: %s", banned, body)
		}
	}
	if !strings.Contains(string(body), `"imageMetadata":{"referenceType":"MASK"}`) {
		t.Errorf("body %s lacks the camelCase imageMetadata the API reads", body)
	}
}

// Regions run in order, each on the previous result.
func TestRunMaskChain(t *testing.T) {
	m := &providers.MaskedEdit{
		Base:    images.Reference{Data: []byte("v0")},
		Regions: []providers.MaskRegion{{Prompt: "a"}, {Prompt: "b"}, {Prompt: "c"}},
	}
	var seen []string
	resp, err := RunMaskChain(t.Context(), m, func(_ context.Context, base images.Reference, r providers.MaskRegion) (providers.File, error) {
		seen = append(seen, string(base.Data)+"+"+r.Prompt)
		return providers.File{Data: []byte(string(base.Data) + r.Prompt), MimeType: "image/png"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(seen, " "); got != "v0+a v0a+b v0ab+c" {
		t.Errorf("calls %q, want each region on the previous result", got)
	}
	if string(resp.Images[0].Data) != "v0abc" {
		t.Errorf("final %q, want v0abc", resp.Images[0].Data)
	}
	_, err = RunMaskChain(t.Context(), m, func(context.Context, images.Reference, providers.MaskRegion) (providers.File, error) {
		return providers.File{}, errors.New("boom")
	})
	if err == nil || !strings.Contains(err.Error(), "region 1 of 3") {
		t.Errorf("want the failing region named, got %v", err)
	}
}
