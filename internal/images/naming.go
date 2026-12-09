package images

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

// FilenameParams captures everything ResolveFilename needs. Keeping this
// neutral (no dependency on api.Config) avoids an import cycle.
type FilenameParams struct {
	Custom       string // -f flag (e.g. "image.png")
	Preserve     bool   // -r flag
	RefInputPath string // used when Preserve is true
	Index        int    // 0-based image index in this batch
	Total        int    // total images requested (n)
}

// ResolveFilename applies the -f → -r → default precedence rule to produce
// the output filename for a single generated image. The returned name is
// just the base (e.g. "sunset_2.png"), not a full path.
//
// Rules:
//   - -f "image.png":   single → "image.png"; multi → "image_1.png", "image_2.png", …
//     .jpg/.jpeg and .webp are honoured; anything else falls back to .png.
//     MatchExt corrects the result once the provider's bytes are known.
//   - -r with RefInputPath "photo.jpg": single → "photo.png"; multi → "photo_1.png", …
//   - Neither: default "generated_{index+1}_{YYYYMMDD_HHMMSS}.png".
func ResolveFilename(p FilenameParams) string {
	switch {
	case p.Custom != "":
		rawExt := strings.ToLower(filepath.Ext(p.Custom))
		stem := strings.TrimSuffix(p.Custom, filepath.Ext(p.Custom))
		ext := ".png"
		switch rawExt {
		case ".jpg", ".jpeg":
			ext = ".jpg"
		case ".webp":
			ext = ".webp"
		}
		if p.Total > 1 {
			return fmt.Sprintf("%s_%d%s", stem, p.Index+1, ext)
		}
		return stem + ext

	case p.Preserve && p.RefInputPath != "":
		base := filepath.Base(p.RefInputPath)
		stem := strings.TrimSuffix(base, filepath.Ext(base))
		if p.Total > 1 {
			return fmt.Sprintf("%s_%d.png", stem, p.Index+1)
		}
		return stem + ".png"

	default:
		return fmt.Sprintf("generated_%d_%s.png", p.Index+1, time.Now().Format("20060102_150405"))
	}
}

// MatchExt swaps a filename's image extension for the one its bytes call for,
// so a provider that cannot honour the requested format (Gemini has no WebP)
// never writes PNG data under .webp, nor WebP data under .png. A .webp name
// for a provider without WebP is rejected up front (CheckOutputFormat), so
// this is a safety net.
func MatchExt(filename string, data []byte) string {
	var want string
	switch http.DetectContentType(data) {
	case "image/png":
		want = ".png"
	case "image/jpeg":
		want = ".jpg"
	case "image/webp":
		want = ".webp"
	default:
		return filename
	}
	ext := filepath.Ext(filename)
	if strings.EqualFold(ext, want) || (want == ".jpg" && strings.EqualFold(ext, ".jpeg")) {
		return filename
	}
	return strings.TrimSuffix(filename, ext) + want
}

// OutputPath places a resolved filename: an absolute -f is used as written,
// anything else lands under the output folder.
func OutputPath(folder, filename string) string {
	if filepath.IsAbs(filename) {
		return filename
	}
	return filepath.Join(folder, filename)
}

// RealPath is path made absolute, with the symlinks of its deepest existing
// folder resolved, so two spellings of one file (out/ and a link to it, or
// a relative and an absolute name) compare equal. Folders that don't exist
// yet are kept as written.
func RealPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	dir, rest := filepath.Dir(abs), filepath.Base(abs)
	for {
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return abs
		}
		rest = filepath.Join(filepath.Base(dir), rest)
		dir = parent
	}
}

// HasJPEGExt reports whether a filename's extension is .jpg or .jpeg.
func HasJPEGExt(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".jpg" || ext == ".jpeg"
}

// Output MIME types: PNG unless the filename asks for JPEG.
const (
	MIMEPNG  = "image/png"
	MIMEJPEG = "image/jpeg"
)

// OutputMIME is the image type a filename asks for: JPEG for .jpg or
// .jpeg, PNG otherwise.
func OutputMIME(filename string) string {
	if HasJPEGExt(filename) {
		return MIMEJPEG
	}
	return MIMEPNG
}

// MIMESVG is the type Nano Banana 3 returns for a layered SVG.
const MIMESVG = "image/svg+xml"

// WithExt swaps a filename's extension.
func WithExt(filename, ext string) string {
	return strings.TrimSuffix(filename, filepath.Ext(filename)) + ext
}

// PartName names file k (2, 3, …) of one output whose plain name is already
// taken by an earlier file of that output: poster.png → poster_part2.png.
func PartName(filename string, k int) string {
	ext := filepath.Ext(filename)
	return fmt.Sprintf("%s_part%d%s", strings.TrimSuffix(filename, ext), k, ext)
}
