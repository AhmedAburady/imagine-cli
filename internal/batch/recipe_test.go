package batch_test

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/AhmedAburady/imagine-cli/internal/batch"
	"github.com/AhmedAburady/imagine-cli/internal/recipes"
	"github.com/AhmedAburady/imagine-cli/providers/gemini"
)

func recipeStore(t *testing.T) *recipes.Store {
	t.Helper()
	return &recipes.Store{
		Dir: t.TempDir(),
		Official: fstest.MapFS{
			"depth.yaml": {Data: []byte(
				"description: Depth\nrequires-input: true\nmodel: nb3\nsize: 2K\nthinking: high\nprompt: Make a depth map.\n")},
			"keep.yaml":  {Data: []byte("replace: true\nsize: 4K\n")},
			"print.yaml": {Data: []byte("command: upscale\nsize: 8K\n")},
		},
	}
}

func writePNG(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "room.png")
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestResolve_RecipeUnderEntry(t *testing.T) {
	spec := &batch.Spec{Entries: []batch.Entry{{Key: "room", Raw: map[string]any{
		"recipe": "depth",
		"input":  writePNG(t),
		"size":   "4K",
		"prompt": "Treat the glass as opaque.",
	}}}}
	resolved, err := batch.Resolve(batch.ResolveContext{
		Spec: spec, CLIOptions: defaultCLI(), Cmd: stubCmd(t), Config: stubConfig(),
		DefaultProvider: "gemini", Recipes: recipeStore(t),
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	r := resolved[0]
	if want := "Make a depth map.\n\nTreat the glass as opaque."; r.Request.Prompt != want {
		t.Errorf("prompt %q, want %q", r.Request.Prompt, want)
	}
	opts := r.ProviderOpts.(*gemini.Options)
	if opts.Size != "4K" || opts.Thinking != "HIGH" || opts.Model != gemini.ModelNB3 {
		t.Errorf("options %+v: want the entry's size over the recipe's, the recipe's thinking and model", opts)
	}
}

func TestResolve_RecipeErrors(t *testing.T) {
	for name, raw := range map[string]map[string]any{
		"needs input": {"recipe": "depth"},
		"missing":     {"recipe": "nope", "prompt": "x"},
		"upscale":     {"recipe": "print", "prompt": "x"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := batch.Resolve(batch.ResolveContext{
				Spec:       &batch.Spec{Entries: []batch.Entry{{Key: "e", Raw: raw}}},
				CLIOptions: defaultCLI(), Cmd: stubCmd(t), Config: stubConfig(),
				DefaultProvider: "gemini", Recipes: recipeStore(t),
			})
			if err == nil {
				t.Fatal("resolved, want an error")
			}
			if name == "needs input" && !strings.Contains(err.Error(), "edits an image") {
				t.Errorf("error %v", err)
			}
		})
	}
}

// An entry's filename drops the recipe's replace, as -f drops it on the CLI.
func TestResolve_RecipeExcludedKey(t *testing.T) {
	spec := &batch.Spec{Entries: []batch.Entry{{Key: "e", Raw: map[string]any{
		"recipe": "keep", "input": writePNG(t), "filename": "out.png", "prompt": "x",
	}}}}
	resolved, err := batch.Resolve(batch.ResolveContext{
		Spec: spec, CLIOptions: defaultCLI(), Cmd: stubCmd(t), Config: stubConfig(),
		DefaultProvider: "gemini", Recipes: recipeStore(t),
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	r := resolved[0]
	if r.Params.PreserveFilename || r.Params.OutputFilename != "out.png" {
		t.Errorf("params %+v: the entry's filename should win over the recipe's replace", r.Params)
	}
	if opts := r.ProviderOpts.(*gemini.Options); opts.Size != "4K" {
		t.Errorf("size %s: want the recipe's", opts.Size)
	}
}
