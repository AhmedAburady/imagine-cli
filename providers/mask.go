package providers

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif" // decoders CheckBase needs
	_ "image/jpeg"
	"image/png"
	"math"
	"os"

	_ "golang.org/x/image/webp"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/internal/paths"
)

// MaskedEdit is a binary-mask edit: each region's white pixels are redrawn
// from its prompt while the rest of Base is kept. Regions run in order, each
// on the previous result (the API takes one mask per call, and its output
// keeps the base image's exact size, so every mask still fits).
type MaskedEdit struct {
	Base    images.Reference
	Regions []MaskRegion
}

// MaskRegion is one mask and what to paint in it.
type MaskRegion struct {
	Mask   images.Reference // PNG, Base's size, white = edit
	Prompt string
}

// MaskSource is implemented by provider Options that take a mask: the
// browser editor (editor) or a mask file. The CLI turns either into
// Request.Masked before Generate.
type MaskSource interface {
	MaskSource() (editor bool, file string)
}

// MaskSpec declares binary-mask editing on the Bundle: the base-image size
// window, so the CLI can check a mask file and the editor can fit an image.
type MaskSpec struct {
	Model     string
	ModelName string // for display: "Nano Banana 3"

	// Base images must hold MinTiles to MaxTiles 32x32-px tiles (partial
	// tiles count), at a ratio of at most MaxRatio:1.
	MinTiles, MaxTiles, MaxRatio int
}

// TileSize is the side, in pixels, of the tiles the image limits count.
const TileSize = 32

// Tiles counts the TileSize x TileSize tiles of a w x h image, partial tiles
// included.
func Tiles(w, h int) int {
	return ((w + TileSize - 1) / TileSize) * ((h + TileSize - 1) / TileSize)
}

// squareSide is the side of a square image of about this many tiles.
func squareSide(tiles int) int { return int(math.Sqrt(float64(tiles))) * TileSize }

// CheckBase rejects a base image the API refuses: outside the size window,
// too wide, or with transparent pixels. The size is read from the header
// first, so an image too large to edit is never decoded.
func (s *MaskSpec) CheckBase(base images.Reference) error {
	if o := images.JPEGOrientation(base.Data); o > 1 {
		return fmt.Errorf("its EXIF data rotates it (orientation %d), so a mask drawn on the file would not line up: re-save it upright, or paint the mask with --mask, which handles the rotation", o)
	}
	w, h, err := images.Dimensions(base)
	if err != nil {
		return err
	}
	// The same order as the editor's fitToLimits, so both name the same
	// problem first.
	switch tiles := Tiles(w, h); {
	case max(w, h) > min(w, h)*s.MaxRatio:
		return fmt.Errorf("%dx%d is wider than the 1:%d to %d:1 a mask edit accepts", w, h, s.MaxRatio, s.MaxRatio)
	case tiles < s.MinTiles:
		side := squareSide(s.MinTiles)
		return fmt.Errorf("%dx%d is too small for a mask edit (at least about %dx%d)", w, h, side, side)
	case tiles > s.MaxTiles:
		side := squareSide(s.MaxTiles)
		return fmt.Errorf("%dx%d is too large for a mask edit (at most about %dx%d, %.1f MP): scale it down, then upscale the result with imagine upscale", w, h, side, side, float64(s.MaxTiles*TileSize*TileSize)/1e6)
	}
	img, _, err := image.Decode(bytes.NewReader(base.Data))
	if err != nil {
		return fmt.Errorf("read image: %w", err)
	}
	if !opaque(img) {
		return errors.New("it has transparent pixels; a mask edit needs a fully opaque image")
	}
	return nil
}

// CheckMask rejects a mask the API refuses for this base: not a PNG, another
// size, transparent, or with nothing to edit.
func (s *MaskSpec) CheckMask(base, mask images.Reference) error {
	if !bytes.HasPrefix(mask.Data, []byte("\x89PNG\r\n\x1a\n")) {
		return errors.New("the mask must be a PNG")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(mask.Data))
	if err != nil {
		return fmt.Errorf("read mask: %w", err)
	}
	bw, bh, err := images.Dimensions(base)
	if err != nil {
		return err
	}
	// Sizes first: a mask of another size is never decoded.
	if cfg.Width != bw || cfg.Height != bh {
		return fmt.Errorf("the mask is %dx%d but the image is %dx%d; they must match", cfg.Width, cfg.Height, bw, bh)
	}
	m, err := png.Decode(bytes.NewReader(mask.Data))
	if err != nil {
		return fmt.Errorf("read mask: %w", err)
	}
	mb := m.Bounds()
	if !opaque(m) {
		return errors.New("the mask has transparent pixels; use black (keep) and white (edit) only")
	}
	for y := mb.Min.Y; y < mb.Max.Y; y++ {
		for x := mb.Min.X; x < mb.Max.X; x++ {
			if g := color.GrayModel.Convert(m.At(x, y)).(color.Gray); g.Y > 127 {
				return nil
			}
		}
	}
	return errors.New("the mask is all black; paint the area to edit in white")
}

func opaque(img image.Image) bool {
	if o, ok := img.(interface{ Opaque() bool }); ok {
		return o.Opaque()
	}
	return true
}

// SplitMaskBase picks the image a mask edit works on: the first -i, which
// must name one file, not a folder. inputs are the -i paths and refs the
// images loaded from them; the rest stay references. flag names the option
// asking, for its errors.
func SplitMaskBase(flag string, inputs []string, refs []images.Reference) (images.Reference, []images.Reference, error) {
	if len(inputs) == 0 || len(refs) == 0 {
		return images.Reference{}, nil, fmt.Errorf("%s needs the image to edit as the first -i", flag)
	}
	if info, err := os.Stat(inputs[0]); err != nil || info.IsDir() {
		return images.Reference{}, nil, fmt.Errorf("%s edits one image: the first -i must be a file, not %s", flag, inputs[0])
	}
	return refs[0], refs[1:], nil
}

// FileEdit builds a one-region mask edit from a mask file. inputs are the -i
// paths and refs the images loaded from them; see SplitMaskBase.
func (s *MaskSpec) FileEdit(inputs []string, refs []images.Reference, maskPath, prompt string) (*MaskedEdit, []images.Reference, error) {
	base, rest, err := SplitMaskBase("--mask-file", inputs, refs)
	if err != nil {
		return nil, nil, err
	}
	if err := s.CheckBase(base); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", base.Path, err)
	}
	maskPath = paths.ExpandTilde(maskPath) // batch files are not shell-expanded
	loaded, err := images.Load(maskPath)
	if err != nil {
		return nil, nil, fmt.Errorf("--mask-file: %w", err)
	}
	if len(loaded) != 1 {
		return nil, nil, fmt.Errorf("--mask-file must name one PNG file, not %s", maskPath)
	}
	if err := s.CheckMask(base, loaded[0]); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", maskPath, err)
	}
	edit := &MaskedEdit{Base: base, Regions: []MaskRegion{{Mask: loaded[0], Prompt: prompt}}}
	return edit, rest, nil
}

// ApplyMaskFile turns a --mask-file in the provider options into
// req.Masked. It is a no-op without one; the editor (--mask) is the
// caller's to run. inputs are the -i paths, in order.
func ApplyMaskFile(req *Request, b Bundle, inputs []string) error {
	ms, ok := req.Options.(MaskSource)
	if !ok {
		return nil
	}
	_, file := ms.MaskSource()
	if file == "" {
		return nil
	}
	if b.Mask == nil {
		return fmt.Errorf("provider %q cannot edit with a mask", b.Info.Name)
	}
	edit, refs, err := b.Mask.FileEdit(inputs, req.References, file, req.Prompt)
	if err != nil {
		return err
	}
	req.Masked, req.References = edit, refs
	return nil
}
