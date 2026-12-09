package providers

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/AhmedAburady/imagine-cli/internal/images"
)

// Upscale declares direct upscaling on the Bundle. Non-nil means the
// Provider also implements Upscaler.
type Upscale struct {
	// Model names what runs the upscale, for status output.
	Model string

	// Sizes are the accepted -s values; the first is the default.
	Sizes []string

	// MaxInputs is how many images one call takes; more are split across calls.
	MaxInputs int

	// Check rejects an input the API would refuse at this size, before any
	// call. width and height come from the image header.
	Check func(width, height int, size string) error
}

// NormalizeSize canonicalises -s against Sizes ("4k" -> "4K"); empty picks
// the default.
func (u *Upscale) NormalizeSize(size string) (string, error) {
	if len(u.Sizes) == 0 {
		return "", fmt.Errorf("upscaling with %s declares no sizes", u.Model)
	}
	if size == "" {
		return u.Sizes[0], nil
	}
	i := slices.IndexFunc(u.Sizes, func(s string) bool { return strings.EqualFold(s, size) })
	if i < 0 {
		return "", fmt.Errorf("invalid --size %q for upscale (valid: %s)", size, strings.Join(u.Sizes, ", "))
	}
	return u.Sizes[i], nil
}

// CheckInput runs Check, when the provider declares one.
func (u *Upscale) CheckInput(width, height int, size string) error {
	if u.Check == nil {
		return nil
	}
	return u.Check(width, height, size)
}

// Upscaler is implemented by providers that enlarge existing images without
// changing their content.
type Upscaler interface {
	// Upscale returns one image per input, in input order.
	Upscale(ctx context.Context, req UpscaleRequest) (*Response, error)
}

// UpscaleRequest is one upscale call: at most Upscale.MaxInputs images.
type UpscaleRequest struct {
	Images     []images.Reference
	Size       string // one of Upscale.Sizes
	OutputMIME string // image/png or image/jpeg, from the output filename
}
