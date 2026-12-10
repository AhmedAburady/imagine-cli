package batch_test

import (
	"bytes"
	"image"
	"image/png"
	"io/fs"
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
			"named.yaml": {Data: []byte("filename: fixed.png\nprompt: A poster.\n")},
			"hq.yaml":    {Data: []byte("model: pro\nsize: 4K\n")},
			"print.yaml": {Data: []byte("command: upscale\nsize: 8K\n")},
			"alt.yaml":   {Data: []byte("command: describe\nprompt: alt text\n")},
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

func resolveOne(t *testing.T, raw map[string]any) (batch.Resolved, error) {
	t.Helper()
	resolved, err := batch.Resolve(batch.ResolveContext{
		Spec:       &batch.Spec{Entries: []batch.Entry{{Key: "e", Raw: raw}}},
		CLIOptions: defaultCLI(), Cmd: stubCmd(t), Config: stubConfig(),
		DefaultProvider: "gemini", Recipes: recipeStore(t),
	})
	if err != nil {
		return batch.Resolved{}, err
	}
	return resolved[0], nil
}

func TestResolve_RecipeErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		raw  map[string]any
		want string
	}{
		"needs input":   {map[string]any{"recipe": "depth"}, "edits an image"},
		"missing":       {map[string]any{"recipe": "nope", "prompt": "x"}, `no recipe "nope"`},
		"upscale":       {map[string]any{"recipe": "print", "prompt": "x"}, "imagine upscale, which batch files don't run"},
		"describe":      {map[string]any{"recipe": "alt", "prompt": "x"}, "imagine describe, which batch files don't run"},
		"not text":      {map[string]any{"recipe": 123, "prompt": "x"}, "recipe:"},
		"settings only": {map[string]any{"recipe": "hq"}, "prompt is required"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := resolveOne(t, tc.raw); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want %q", err, tc.want)
			}
		})
	}
}

func TestResolve_RecipePromptOnly(t *testing.T) {
	r, err := resolveOne(t, map[string]any{"recipe": "depth", "input": writePNG(t)})
	if err != nil {
		t.Fatal(err)
	}
	if r.Request.Prompt != "Make a depth map." {
		t.Errorf("prompt %q, want the recipe's alone", r.Request.Prompt)
	}
}

func TestResolve_RecipeCustomSeparator(t *testing.T) {
	r, err := resolveOne(t, map[string]any{"recipe": "depth", "input": writePNG(t), "prompt": "glass", "separator": "---"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "Make a depth map.\n---\nglass"; r.Request.Prompt != want {
		t.Errorf("prompt %q, want %q", r.Request.Prompt, want)
	}
}

// An entry's replace drops the recipe's filename.
func TestResolve_RecipeExcludedKeyReversed(t *testing.T) {
	r, err := resolveOne(t, map[string]any{"recipe": "named", "input": writePNG(t), "replace": true})
	if err != nil {
		t.Fatal(err)
	}
	if !r.Params.PreserveFilename || r.Params.OutputFilename == "fixed.png" {
		t.Errorf("params %+v: the entry's replace should win over the recipe's filename", r.Params)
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

// countFS counts the opens of each file.
type countFS struct {
	fs.FS
	opens map[string]int
}

func (c countFS) Open(name string) (fs.File, error) {
	c.opens[name]++
	return c.FS.Open(name)
}

// Entries naming one recipe read it once, and one entry's keys don't leak
// into the next.
func TestResolve_RecipeReadOnceAndIsolated(t *testing.T) {
	store := recipeStore(t)
	counted := countFS{FS: store.Official, opens: map[string]int{}}
	store.Official = counted
	img := writePNG(t)
	spec := &batch.Spec{Entries: []batch.Entry{
		{Key: "a", Index: 0, Raw: map[string]any{"recipe": "named", "input": img, "replace": true}},
		{Key: "b", Index: 1, Raw: map[string]any{"recipe": "named", "input": img, "size": "4K"}},
		{Key: "c", Index: 2, Raw: map[string]any{"recipe": "nope", "prompt": "x"}},
		{Key: "d", Index: 3, Raw: map[string]any{"recipe": "nope", "prompt": "x"}},
	}}
	_, err := batch.Resolve(batch.ResolveContext{
		Spec: spec, CLIOptions: defaultCLI(), Cmd: stubCmd(t), Config: stubConfig(),
		DefaultProvider: "gemini", Recipes: store,
	})
	if err == nil || strings.Count(err.Error(), `no recipe "nope"`) != 2 {
		t.Fatalf("error %v, want both nope entries reported", err)
	}
	if counted.opens["named.yaml"] != 1 || counted.opens["nope.yaml"] != 1 {
		t.Errorf("opens %v, want each recipe read once", counted.opens)
	}

	spec.Entries = spec.Entries[:2]
	resolved, err := batch.Resolve(batch.ResolveContext{
		Spec: spec, CLIOptions: defaultCLI(), Cmd: stubCmd(t), Config: stubConfig(),
		DefaultProvider: "gemini", Recipes: store,
	})
	if err != nil {
		t.Fatal(err)
	}
	if b := resolved[1]; b.Params.OutputFilename != "fixed.png" || b.Params.PreserveFilename {
		t.Errorf("entry b %+v: entry a's replace leaked into it", b.Params)
	}
}

func TestResolve_RecipeMaxParallelIgnored(t *testing.T) {
	store := recipeStore(t)
	store.Official = fstest.MapFS{"fast.yaml": {Data: []byte("prompt: x\nmax-parallel: 2\n")}}
	_, err := batch.Resolve(batch.ResolveContext{
		Spec:       &batch.Spec{Entries: []batch.Entry{{Key: "e", Raw: map[string]any{"recipe": "fast"}}}},
		CLIOptions: defaultCLI(), Cmd: stubCmd(t), Config: stubConfig(),
		DefaultProvider: "gemini", Recipes: store,
	})
	if err != nil {
		t.Errorf("a recipe's max-parallel in a batch: %v", err)
	}
}

func TestResolve_RecipeMaskFileDropsMask(t *testing.T) {
	store := recipeStore(t)
	store.Official = fstest.MapFS{"inpaint.yaml": {Data: []byte("model: nb3\nmask: true\n")}}
	merged := map[string]any{"recipe": "inpaint", "input": writePNG(t), "mask-file": "m.png", "prompt": "x"}
	_, err := batch.Resolve(batch.ResolveContext{
		Spec:       &batch.Spec{Entries: []batch.Entry{{Key: "e", Raw: merged}}},
		CLIOptions: defaultCLI(), Cmd: stubCmd(t), Config: stubConfig(),
		DefaultProvider: "gemini", Recipes: store,
	})
	if err != nil && strings.Contains(err.Error(), "mask: true opens") {
		t.Errorf("the entry's mask-file should drop the recipe's mask: %v", err)
	}
}

// As on a single run, a flag typed on the command line wins over an entry's
// recipe, and the entry's own key wins over both.
func TestResolve_TypedFlagBeatsRecipe(t *testing.T) {
	img := writePNG(t)
	for name, tc := range map[string]struct {
		raw  map[string]any
		want string
	}{
		"typed over recipe": {map[string]any{"recipe": "depth", "input": img}, "4K"},
		"entry over typed":  {map[string]any{"recipe": "depth", "input": img, "size": "1K"}, "1K"},
	} {
		t.Run(name, func(t *testing.T) {
			resolved, err := batch.Resolve(batch.ResolveContext{
				Spec:       &batch.Spec{Entries: []batch.Entry{{Key: "e", Raw: tc.raw}}},
				CLIOptions: defaultCLI(), Cmd: stubCmd(t, "--size", "4K"), Config: stubConfig(),
				DefaultProvider: "gemini", Recipes: recipeStore(t),
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := resolved[0].ProviderOpts.(*gemini.Options).Size; got != tc.want {
				t.Errorf("size %s, want %s", got, tc.want)
			}
		})
	}
}
