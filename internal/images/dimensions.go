package images

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif" // registers the decoders DecodeConfig needs
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"
)

// Dimensions reads an image's width and height from its header, without
// decoding the pixels.
func Dimensions(ref Reference) (width, height int, err error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(ref.Data))
	if err != nil {
		return 0, 0, fmt.Errorf("read image size: %w", err)
	}
	return cfg.Width, cfg.Height, nil
}
