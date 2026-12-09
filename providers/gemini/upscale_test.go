package gemini

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// The 8K rows are the live results of 2026-12-09.
func TestCheckUpscale(t *testing.T) {
	cases := []struct {
		w, h int
		size string
		ok   bool
		want string
	}{
		{1024, 1024, "8K", false, "too small for 8K"},
		{2048, 1024, "8K", false, "too small for 8K"}, // exactly 2048 tiles
		{2049, 1024, "8K", true, ""},                  // a partial tile counts
		{2080, 1024, "8K", true, ""},
		{1500, 1500, "8K", true, ""},
		{4096, 512, "8K", true, ""}, // long side 4096
		{1024, 1024, "4K", true, ""},
		{16, 16, "2K", true, ""},
		{15, 64, "2K", false, "px a side"},
		{16385, 1024, "2K", false, "px a side"},
		{9000, 9000, "2K", false, "8192x8192"},
		{9000, 1000, "2K", false, "aspect ratios"},
		{8000, 1000, "2K", true, ""},
	}
	for _, c := range cases {
		err := checkUpscale(c.w, c.h, c.size)
		if c.ok != (err == nil) {
			t.Errorf("%dx%d to %s: accepted=%v, want %v (%v)", c.w, c.h, c.size, err == nil, c.ok, err)
			continue
		}
		if err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%dx%d to %s: error %q, want it to mention %q", c.w, c.h, c.size, err, c.want)
		}
	}
}

// Images only: a text part, an aspect ratio or a tool returns a 400.
func TestUpscaleRequest_OnTheWire(t *testing.T) {
	body, err := json.Marshal(buildUpscaleRequest(providers.UpscaleRequest{
		Images:     []images.Reference{{MimeType: "image/png", Data: []byte("a")}, {MimeType: "image/jpeg", Data: []byte("b")}},
		Size:       "4K",
		OutputMIME: images.MIMEJPEG,
	}, nil))
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)
	for _, want := range []string{`"task":"UPSCALE"`, `"imageSize":"4K"`, `"mimeType":"IMAGE_JPEG"`, `"responseModalities":["IMAGE"]`} {
		if !strings.Contains(got, want) {
			t.Errorf("body %s is missing %s", got, want)
		}
	}
	for _, banned := range []string{`"text"`, `"aspectRatio"`, `"tools"`, `"thinkingConfig"`} {
		if strings.Contains(got, banned) {
			t.Errorf("body %s must not carry %s", got, banned)
		}
	}
	if n := strings.Count(got, `"inline_data"`); n != 2 {
		t.Errorf("want 2 image parts, got %d", n)
	}
}

func TestUpscaleResponse_OnePerInput(t *testing.T) {
	files := []providers.File{{Data: []byte("1")}, {Data: []byte("2")}}
	resp, err := UpscaleResponse(files, 2)
	if err != nil || len(resp.Images) != 2 || string(resp.Images[1].Data) != "2" || len(resp.Images[0].Extra) != 0 {
		t.Fatalf("got %+v, %v; want one output per input, in order", resp, err)
	}
	if _, err := UpscaleResponse(files, 3); err == nil {
		t.Error("a count mismatch must fail rather than mislabel files")
	}
}
