package gemini_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
	"github.com/AhmedAburady/imagine-cli/providers/gemini"
	_ "github.com/AhmedAburady/imagine-cli/providers/vertex" // registers "vertex"
)

// Both Google providers read the same model table and Options, so every rule
// here must hold on each.
var googleBundles = []string{"gemini", "vertex"}

func bundle(t *testing.T, name string) providers.Bundle {
	t.Helper()
	b, ok := providers.Get(name)
	if !ok {
		t.Fatalf("%s Bundle not registered", name)
	}
	return b
}

// readFlags drives the real Bundle wiring, Validate hook included.
func readFlags(t *testing.T, name string, args ...string) (*gemini.Options, error) {
	t.Helper()
	b := bundle(t, name)
	cmd := &cobra.Command{Use: "test", Run: func(*cobra.Command, []string) {}}
	cmd.Flags().StringP("filename", "f", "", "common -f flag")
	b.BindFlags(cmd)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	raw, err := b.ReadFlags(cmd)
	if err != nil {
		return nil, err
	}
	return raw.(*gemini.Options), nil
}

func forEachBundle(t *testing.T, fn func(t *testing.T, name string)) {
	for _, name := range googleBundles {
		t.Run(name, func(t *testing.T) { fn(t, name) })
	}
}

func TestDefaultModel_IsNanoBanana3(t *testing.T) {
	forEachBundle(t, func(t *testing.T, name string) {
		opts, err := readFlags(t, name)
		if err != nil {
			t.Fatalf("defaults: %v", err)
		}
		if opts.Model != gemini.ModelNB3 {
			t.Errorf("default model: got %q, want %q", opts.Model, gemini.ModelNB3)
		}
		if opts.Size != "1K" || opts.AspectRatio != "" || opts.Thinking != "" || opts.Grounding || opts.ImageSearch {
			t.Errorf("defaults changed: %+v", opts)
		}
	})
}

func TestAliases_ResolveToCanonicalIDs(t *testing.T) {
	cases := map[string]string{
		"nb3": gemini.ModelNB3, "banana3": gemini.ModelNB3, gemini.ModelNB3: gemini.ModelNB3,
		"flash": gemini.ModelFlash, gemini.ModelFlash: gemini.ModelFlash,
		"pro": gemini.ModelPro, gemini.ModelPro: gemini.ModelPro,
		"flash-lite": gemini.ModelFlashLite, "lite": gemini.ModelFlashLite, gemini.ModelFlashLite: gemini.ModelFlashLite,
	}
	forEachBundle(t, func(t *testing.T, name string) {
		for in, want := range cases {
			opts, err := readFlags(t, name, "--model", in)
			if err != nil {
				t.Errorf("--model %s: %v", in, err)
				continue
			}
			if opts.Model != want {
				t.Errorf("--model %s resolved to %q, want %q", in, opts.Model, want)
			}
		}
	})
}

// Deprecated and shut-down IDs are not accepted: Google lists replacements.
func TestDeprecatedIDs_Rejected(t *testing.T) {
	forEachBundle(t, func(t *testing.T, name string) {
		for _, id := range []string{
			"gemini-3.1-flash-image", "gemini-3.1-flash-image-preview",
			"gemini-3-pro-image-preview", "gemini-2.5-flash-image",
		} {
			if _, err := readFlags(t, name, "--model", id); err == nil {
				t.Errorf("--model %s should be rejected", id)
			}
		}
	})
}

func TestSizes_PerModel(t *testing.T) {
	accepted := map[string][]string{
		"nb3":        {"1K", "2K", "4K", "8K"},
		"flash":      {"1K", "2K", "4K"},
		"pro":        {"1K", "2K", "4K"},
		"flash-lite": {"1K"},
	}
	forEachBundle(t, func(t *testing.T, name string) {
		for model, sizes := range accepted {
			for _, size := range gemini.Sizes() {
				_, err := readFlags(t, name, "--model", model, "--size", size)
				if want := slices.Contains(sizes, size); want != (err == nil) {
					t.Errorf("-m %s -s %s: accepted=%v, want %v (err %v)", model, size, err == nil, want, err)
				}
				if err != nil && !strings.Contains(err.Error(), "--size") {
					t.Errorf("-m %s -s %s: error should name the flag, got %q", model, size, err)
				}
			}
			// No current model renders 512, so the enum rejects it everywhere.
			if _, err := readFlags(t, name, "--model", model, "--size", "512"); err == nil {
				t.Errorf("-m %s -s 512 should be rejected", model)
			}
		}
	})
}

func TestThinking_PerModel(t *testing.T) {
	accepted := map[string][]string{
		"nb3":        {"minimal", "medium", "high"},
		"flash":      {"minimal", "medium", "high"},
		"flash-lite": {"minimal", "high"},
	}
	forEachBundle(t, func(t *testing.T, name string) {
		for model, levels := range accepted {
			for _, level := range []string{"minimal", "medium", "high"} {
				_, err := readFlags(t, name, "--model", model, "--thinking", level)
				if want := slices.Contains(levels, level); want != (err == nil) {
					t.Errorf("-m %s -t %s: accepted=%v, want %v (err %v)", model, level, err == nil, want, err)
				}
			}
		}
		if _, err := readFlags(t, name, "--thinking", "extreme"); err == nil {
			t.Error("an unknown --thinking level should be rejected")
		}
	})
}

// Model-gated flags are checked in providers.CheckModel, not the flag layer.
func TestModelGatedFlags(t *testing.T) {
	supported := map[string][]string{
		gemini.ModelNB3:       {"grounding", "thinking", "image-search", "background", "svg", "mask", "mask-file"},
		gemini.ModelFlash:     {"grounding", "thinking", "image-search"},
		gemini.ModelPro:       {"grounding"},
		gemini.ModelFlashLite: {"thinking"},
	}
	forEachBundle(t, func(t *testing.T, name string) {
		b := bundle(t, name)
		for model, flags := range supported {
			for _, flag := range []string{"grounding", "thinking", "image-search", "background", "svg", "mask", "mask-file"} {
				errs := providers.CheckModel([]string{flag}, b, &gemini.Options{Model: model})
				if want := slices.Contains(flags, flag); want != (len(errs) == 0) {
					t.Errorf("--%s on %s: accepted=%v, want %v (%v)", flag, model, len(errs) == 0, want, errs)
				}
			}
		}
	})
}

func TestOutputMIME_FollowsFilename(t *testing.T) {
	cases := map[string]string{
		"":          images.MIMEPNG,
		"out.png":   images.MIMEPNG,
		"out.jpg":   images.MIMEJPEG,
		"out.JPEG":  images.MIMEJPEG,
		"noext":     images.MIMEPNG,
		"dir/a.png": images.MIMEPNG,
	}
	forEachBundle(t, func(t *testing.T, name string) {
		for filename, want := range cases {
			args := []string{}
			if filename != "" {
				args = append(args, "-f", filename)
			}
			opts, err := readFlags(t, name, args...)
			if err != nil {
				t.Fatalf("-f %q: %v", filename, err)
			}
			if opts.OutputMIME != want {
				t.Errorf("-f %q: OutputMIME %q, want %q", filename, opts.OutputMIME, want)
			}
		}
		raw, err := bundle(t, name).ParseOptions(map[string]any{}, providers.Common{Filename: "batch.jpg"})
		if err != nil {
			t.Fatalf("ParseOptions: %v", err)
		}
		if got := raw.(*gemini.Options).OutputMIME; got != images.MIMEJPEG {
			t.Errorf("batch filename batch.jpg: OutputMIME %q, want %q", got, images.MIMEJPEG)
		}
	})
}

// Pinned so a doc-driven narrowing of the set has to fail a test first.
func TestAspectRatios_MatchesAPIAcceptedSet(t *testing.T) {
	want := []string{
		"1:1", "1:4", "1:8", "2:3", "3:2", "3:4", "4:1",
		"4:3", "4:5", "5:4", "8:1", "9:16", "16:9", "21:9",
	}
	if got := gemini.AspectRatios(); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAspectRatios_AcceptedOnEveryModel(t *testing.T) {
	forEachBundle(t, func(t *testing.T, name string) {
		for _, model := range []string{"nb3", "flash", "pro", "flash-lite"} {
			for _, ar := range gemini.AspectRatios() {
				if _, err := readFlags(t, name, "--model", model, "--aspect-ratio", ar); err != nil {
					t.Errorf("-m %s -a %s should be accepted: %v", model, ar, err)
				}
			}
		}
	})
}

func TestAspectRatios_RejectsUnsupportedRatio(t *testing.T) {
	forEachBundle(t, func(t *testing.T, name string) {
		// 9:21 appears in Google's Vertex model card but the API rejects it.
		for _, ar := range []string{"9:21", "16;9", "3:1", "square"} {
			if _, err := readFlags(t, name, "--aspect-ratio", ar); err == nil {
				t.Errorf("--aspect-ratio %s should be rejected", ar)
			}
		}
	})
}

func TestGlobalOnly(t *testing.T) {
	for model, want := range map[string]bool{
		gemini.ModelNB3: true, gemini.ModelFlash: true,
		gemini.ModelPro: false, gemini.ModelFlashLite: false, "unknown": false,
	} {
		if got := gemini.GlobalOnly(model); got != want {
			t.Errorf("GlobalOnly(%s) = %v, want %v", model, got, want)
		}
	}
}

func TestBackground(t *testing.T) {
	forEachBundle(t, func(t *testing.T, name string) {
		for in, want := range map[string]string{"auto": "", "opaque": "opaque", "transparent": "transparent", "TRANSPARENT": "transparent"} {
			opts, err := readFlags(t, name, "--background", in)
			if err != nil {
				t.Fatalf("--background %s: %v", in, err)
			}
			if opts.Background != want {
				t.Errorf("--background %s: got %q, want %q", in, opts.Background, want)
			}
		}
		if _, err := readFlags(t, name, "--background", "clear"); err == nil {
			t.Error("--background clear should be rejected")
		}
		// JPEG has no alpha channel; the API returns a 400 for the pair.
		for _, f := range []string{"cut.jpg", "cut.jpeg"} {
			if _, err := readFlags(t, name, "--background", "transparent", "-f", f); err == nil || !strings.Contains(err.Error(), "png") {
				t.Errorf("--background transparent -f %s: want a png error, got %v", f, err)
			}
		}
		if _, err := readFlags(t, name, "--background", "opaque", "-f", "flat.jpg"); err != nil {
			t.Errorf("--background opaque -f flat.jpg should be accepted: %v", err)
		}
		if _, err := bundle(t, name).ParseOptions(map[string]any{"background": "transparent"}, providers.Common{Filename: "batch.jpg"}); err == nil {
			t.Error("batch entry background: transparent with a .jpg filename should be rejected")
		}
	})
}

func TestSVG(t *testing.T) {
	forEachBundle(t, func(t *testing.T, name string) {
		opts, err := readFlags(t, name, "--svg")
		if err != nil {
			t.Fatalf("--svg: %v", err)
		}
		if got := opts.ImageTask(); got != "SVG_LAYERING" {
			t.Errorf("--svg task: got %q, want SVG_LAYERING", got)
		}
		if plain, _ := readFlags(t, name); plain.ImageTask() != "" {
			t.Errorf("no --svg: task %q, want empty", plain.ImageTask())
		}
		// The API runs no tools during SVG layering.
		for _, tool := range []string{"--grounding", "--image-search"} {
			if _, err := readFlags(t, name, "--svg", tool); err == nil {
				t.Errorf("--svg %s should be rejected", tool)
			}
		}
	})
}
