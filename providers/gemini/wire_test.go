package gemini

import (
	"encoding/json"
	"strings"
	"testing"
)

// The Gemini API takes the output format under generationConfig.responseFormat
// (imageConfig.imageOutputOptions is Vertex only and returns a 400 here).
func TestOutputFormat_OnTheWire(t *testing.T) {
	cases := []struct {
		model, mime, want string
		has               bool
	}{
		{ModelNB3, MIMEPNG, `"responseFormat":{"image":{"mimeType":"IMAGE_PNG"}}`, true},
		{ModelNB3, MIMEJPEG, `"responseFormat":{"image":{"mimeType":"IMAGE_JPEG"}}`, true},
		{ModelFlash, MIMEPNG, `"responseFormat"`, false},
		{ModelPro, MIMEJPEG, `"responseFormat"`, false},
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
