package providers

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/internal/images"
)

var spec = &MaskSpec{Model: "m", MinTiles: 256, MaxTiles: 4096, MaxRatio: 8}

func pngRef(t *testing.T, w, h int, fill func(x, y int) color.Color) images.Reference {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, fill(x, y))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return images.Reference{MimeType: "image/png", Data: buf.Bytes()}
}

func solid(c color.Color) func(int, int) color.Color { return func(int, int) color.Color { return c } }

// Bounds probed live on 2026-12-09.
func TestCheckBase(t *testing.T) {
	grey := solid(color.NRGBA{128, 128, 128, 255})
	cases := []struct {
		w, h int
		fill func(int, int) color.Color
		want string
	}{
		{1024, 768, grey, ""},
		{1024, 256, grey, ""},  // 256 tiles: the floor
		{2048, 2048, grey, ""}, // 4096 tiles: the ceiling
		{500, 400, grey, "too small"},
		{2100, 2100, grey, "too large"},
		{4600, 1000, grey, "too large"},
		{4608, 512, grey, "wider than"}, // 2304 tiles fit; 9:1 does not
		{3000, 300, grey, "wider than"},
		{1024, 768, solid(color.NRGBA{0, 0, 0, 0}), "transparent"},
	}
	for _, c := range cases {
		err := spec.CheckBase(pngRef(t, c.w, c.h, c.fill))
		if c.want == "" {
			if err != nil {
				t.Errorf("%dx%d: %v", c.w, c.h, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%dx%d: want %q, got %v", c.w, c.h, c.want, err)
		}
	}
}

func TestCheckMask(t *testing.T) {
	base := pngRef(t, 600, 500, solid(color.NRGBA{9, 9, 9, 255}))
	spot := func(x, y int) color.Color {
		if x > 100 && x < 200 && y > 100 && y < 200 {
			return color.White
		}
		return color.Black
	}
	if err := spec.CheckMask(base, pngRef(t, 600, 500, spot)); err != nil {
		t.Errorf("a valid mask: %v", err)
	}
	for want, mask := range map[string]images.Reference{
		"must match":  pngRef(t, 500, 500, spot),
		"all black":   pngRef(t, 600, 500, solid(color.Black)),
		"transparent": pngRef(t, 600, 500, solid(color.NRGBA{255, 255, 255, 0})),
		"PNG":         {MimeType: "image/jpeg", Data: []byte{0xFF, 0xD8}},
	} {
		if err := spec.CheckMask(base, mask); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}
