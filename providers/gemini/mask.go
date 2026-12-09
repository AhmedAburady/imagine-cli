package gemini

import (
	"context"
	"fmt"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// MaskSpec is the Bundle.Mask both Google providers register: Nano Banana 3
// binary-mask editing takes a base of 256 to 4096 32-px tiles (about
// 512x512 to 2048x2048; probed live 2026-12-09: 1024x256 and 2048x2048
// pass, 500x400 and 2100x2100 are refused) at up to 8:1.
func MaskSpec() *providers.MaskSpec {
	return &providers.MaskSpec{Model: ModelNB3, ModelName: "Nano Banana 3", MinTiles: 256, MaxTiles: 4096, MaxRatio: 8}
}

// ForMaskChain is opts for the calls of a mask edit: each region's output
// is the next region's base, so they ask for PNG and nothing is lost between
// regions. The saved file is converted to the -f format once, at the end.
func (o *Options) ForMaskChain() *Options {
	c := *o
	c.OutputMIME = images.MIMEPNG
	return &c
}

// EditFunc runs one region of a mask edit on base and returns the result.
type EditFunc func(ctx context.Context, base images.Reference, region providers.MaskRegion) (providers.File, error)

// RunMaskChain applies the regions in order, each on the previous result:
// the API takes one mask per call and keeps the base image's exact size, so
// every later mask still lines up.
func RunMaskChain(ctx context.Context, m *providers.MaskedEdit, edit EditFunc) (*providers.Response, error) {
	base := m.Base
	var last providers.File
	for i, region := range m.Regions {
		f, err := edit(ctx, base, region)
		if err != nil {
			if len(m.Regions) > 1 {
				return nil, fmt.Errorf("region %d of %d: %w", i+1, len(m.Regions), err)
			}
			return nil, err
		}
		last = f
		base = images.Reference{MimeType: f.MimeType, Data: f.Data}
	}
	return &providers.Response{Images: []providers.GeneratedImage{{File: last}}}, nil
}
