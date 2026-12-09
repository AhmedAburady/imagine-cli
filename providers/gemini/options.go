package gemini

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
	"github.com/AhmedAburady/imagine-cli/providers/flagspec"
)

// Output MIME types the image models can be asked for.
const (
	MIMEPNG  = "image/png"
	MIMEJPEG = "image/jpeg"
)

// Options is the parameter struct of both Google providers: Vertex serves
// the same models under another transport, so it binds and parses this same
// struct. flagspec reflects the tags at registration to bind Cobra flags, and
// again at PreRunE (or per batch entry) to populate it. Generate type-asserts
// Request.Options to *Options: no string keys, no silent zero-value fallbacks.
//
// Shared flag names register idempotently alongside other providers' Options;
// the active provider registers first, so its desc+default text wins in
// `--help`.
type Options struct {
	Model       string `flag:"model,m"        desc:"Model: nb3, flash, pro, flash-lite" default:"nb3" enum:"@models"`
	Size        string `flag:"size,s"         desc:"Image size: 1K, 2K, 4K, 8K (8K: nb3 only; flash-lite: 1K only)" default:"1K" enum:"1K,2K,4K,8K"`
	AspectRatio string `flag:"aspect-ratio,a" desc:"Aspect ratio: 14 options, see ASPECT RATIOS (default: Auto)"`
	Grounding   bool   `flag:"grounding,g"    desc:"Enable Google Search grounding (not on flash-lite)"`
	Thinking    string `flag:"thinking,t"     desc:"Thinking level: minimal, medium, high (medium: nb3 and flash; not on pro)" enum:"MINIMAL,MEDIUM,HIGH"`
	ImageSearch bool   `flag:"image-search,I" desc:"Enable Image Search grounding (nb3 and flash)"`
	Background  string `flag:"background"     desc:"Background: auto, opaque, transparent (nb3 only; transparent needs png output; default: auto)" enum:"auto,opaque,transparent"`
	SVG         bool   `flag:"svg"            desc:"Also return an editable layered SVG of the image (nb3 only; no grounding)"`
	Mask        bool   `flag:"mask"           desc:"Paint what to change on the -i image in your browser, then edit only there (nb3 only)"`
	MaskFile    string `flag:"mask-file"      desc:"Edit only the white area of this PNG mask, the -i image's size (nb3 only)"`

	// OutputMIME is derived from the -f filename's extension by the bundle
	// hooks before Generate. Not a CLI flag.
	OutputMIME string `flag:"-"`
}

// RequestLabel implements providers.RequestLabeler for status output.
func (o *Options) RequestLabel() string {
	return o.Model
}

// ResolvedModel implements providers.ResolvedModeler so the model-level
// flag-support gate can look up the model's per-model SupportedFlags.
func (o *Options) ResolvedModel() string {
	return o.Model
}

// Normalize runs after flagspec's reflection-based population. Strings are
// already trimmed by flagspec, and enum fields are canonicalised by their tag.
func (o *Options) Normalize() {
	o.AspectRatio = strings.TrimSpace(o.AspectRatio)
	if o.Background == "auto" { // the API default; leave it unsent
		o.Background = ""
	}
}

// Validate is flagspec's hook; it runs on the CLI and batch paths alike.
func (o *Options) Validate(info providers.Info) error {
	if err := info.CheckSize(o.Model, o.Size); err != nil {
		return err
	}
	if err := CheckThinking(o.Model, o.Thinking); err != nil {
		return err
	}
	if o.SVG && (o.Grounding || o.ImageSearch) {
		return errors.New("--svg cannot be combined with --grounding or --image-search (the API runs no tools for layered SVG)")
	}
	if err := o.checkMask(); err != nil {
		return err
	}
	return info.CheckAspectRatio(o.AspectRatio)
}

// checkMask rejects what a mask edit refuses or silently ignores: its output
// always keeps the base image's size.
func (o *Options) checkMask() error {
	flag := ""
	switch {
	case o.Mask && o.MaskFile != "":
		return errors.New("--mask opens the editor and --mask-file takes a ready mask; use one")
	case o.Mask:
		flag = "--mask"
	case o.MaskFile != "":
		flag = "--mask-file"
	default:
		return nil
	}
	switch {
	case o.Size == "4K" || o.Size == "8K":
		return fmt.Errorf("%s keeps the image's own size, so --size %s does not apply; upscale the result with imagine upscale", flag, o.Size)
	case o.AspectRatio != "":
		return fmt.Errorf("%s keeps the image's own shape, so --aspect-ratio does not apply", flag)
	case o.SVG:
		return fmt.Errorf("%s cannot be combined with --svg", flag)
	}
	return nil
}

// MaskSource implements providers.MaskSource.
func (o *Options) MaskSource() (editor bool, file string) {
	return o.Mask, o.MaskFile
}

// ImageTask is the imageConfig.task to send; empty lets the model decide.
func (o *Options) ImageTask() string {
	if o.SVG {
		return "SVG_LAYERING"
	}
	return ""
}

// finish runs once the -f filename is known, which is after flagspec's
// Validate hook: a transparent background needs an alpha channel, and JPEG
// has none (the API returns a 400 for the pair).
func (o *Options) finish(filename string) (*Options, error) {
	o.OutputMIME = MIMEPNG
	if images.HasJPEGExt(filename) {
		o.OutputMIME = MIMEJPEG
	}
	if o.Background == "transparent" && o.OutputMIME == MIMEJPEG {
		return nil, errors.New("--background transparent needs a png output (-f ends in .jpg/.jpeg)")
	}
	return o, nil
}

// ReadFlags is the Bundle.ReadFlags hook Gemini and Vertex share.
func ReadFlags(info providers.Info) func(*cobra.Command) (any, error) {
	return func(cmd *cobra.Command) (any, error) {
		raw, err := flagspec.Read(cmd, Options{}, info)
		if err != nil {
			return nil, err
		}
		filename, _ := cmd.Flags().GetString("filename")
		return raw.(*Options).finish(filename)
	}
}

// ParseOptions is the Bundle.ParseOptions hook Gemini and Vertex share.
func ParseOptions(info providers.Info) func(map[string]any, providers.Common) (any, error) {
	return func(values map[string]any, common providers.Common) (any, error) {
		raw, err := flagspec.Parse(Options{}, values, info)
		if err != nil {
			return nil, err
		}
		return raw.(*Options).finish(common.Filename)
	}
}
