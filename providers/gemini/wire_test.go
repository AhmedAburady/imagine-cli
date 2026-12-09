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
