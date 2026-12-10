package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/internal/recipes"
)

// tempHome points the config folder, and so the recipes folder, at a
// temporary home with Gemini as the default provider.
func tempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	dir := filepath.Join(home, ".config", "imagine")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := "default_provider: gemini\nproviders:\n  gemini:\n    api_key: test-key\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	return home
}

// writeRecipe saves a recipe of the user's own.
func writeRecipe(t *testing.T, home, name, body string) {
	t.Helper()
	dir := filepath.Join(home, ".config", "imagine", "recipes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := NewRootCmd("test", "gemini", "")
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestApplyRecipe_FillsOnlyUnsetFlags(t *testing.T) {
	tempHome(t)
	root := NewRootCmd("test", "gemini", "")
	if err := root.ParseFlags([]string{"--size", "4K"}); err != nil {
		t.Fatal(err)
	}
	r, err := applyRecipe(root, "depth", recipes.Imagine)
	if err != nil {
		t.Fatal(err)
	}
	if got := root.Flags().Lookup("size").Value.String(); got != "4K" {
		t.Errorf("size %s: the typed flag should win", got)
	}
	if got := root.Flags().Lookup("thinking").Value.String(); got != "high" {
		t.Errorf("thinking %q: want the recipe's", got)
	}
	if got := root.Flags().Lookup("prompt").Value.String(); got != "[]" {
		t.Errorf("-p %q: on imagine the recipe's prompt goes before -p, not into it", got)
	}
	if !strings.Contains(r.Prompt, "depth map") {
		t.Errorf("recipe prompt %q", r.Prompt)
	}
}

func TestApplyRecipe_AnyFlagButTheUserWins(t *testing.T) {
	home := tempHome(t)
	writeRecipe(t, home, "batchy", "provider: openai\noutput: renders\nfilename: hero.png\ncount: 3\n")
	root := NewRootCmd("test", "gemini", "")
	if err := root.ParseFlags([]string{"-r", "-n", "2"}); err != nil {
		t.Fatal(err)
	}
	if _, err := applyRecipe(root, "batchy", recipes.Imagine); err != nil {
		t.Fatal(err)
	}
	for flag, want := range map[string]string{"provider": "openai", "output": "renders", "count": "2", "filename": ""} {
		if got := root.Flags().Lookup(flag).Value.String(); got != want {
			t.Errorf("--%s %q, want %q", flag, got, want)
		}
	}
}

func TestApplyRecipe_OtherCommands(t *testing.T) {
	home := tempHome(t)
	writeRecipe(t, home, "print", "command: upscale\nsize: 8K\nembed-metadata: true\n")
	writeRecipe(t, home, "alt", "command: describe\nprompt: Write alt text in one sentence.\neffort: low\n")

	up := newUpscaleCmd()
	if _, err := applyRecipe(up, "print", recipes.Upscale); err != nil {
		t.Fatal(err)
	}
	if got := up.Flags().Lookup("size").Value.String(); got != "8K" {
		t.Errorf("upscale size %q", got)
	}

	desc := newDescribeCmd("gemini")
	if _, err := applyRecipe(desc, "alt", recipes.Describe); err != nil {
		t.Fatal(err)
	}
	if got := desc.Flags().Lookup("prompt").Value.String(); got != "Write alt text in one sentence." {
		t.Errorf("describe prompt %q: the recipe's prompt is the instruction", got)
	}

	// A recipe runs only on its own command.
	_, err := applyRecipe(newUpscaleCmd(), "depth", recipes.Upscale)
	if err == nil || !strings.Contains(err.Error(), "imagine --recipe depth") {
		t.Errorf("depth on upscale: %v", err)
	}
	_, err = applyRecipe(NewRootCmd("test", "gemini", ""), "print", recipes.Imagine)
	if err == nil || !strings.Contains(err.Error(), "imagine upscale --recipe print") {
		t.Errorf("an upscale recipe on imagine: %v", err)
	}
}

func TestApplyRecipe_UnknownFlag(t *testing.T) {
	home := tempHome(t)
	writeRecipe(t, home, "odd", "command: upscale\nthinking: high\n")
	if _, err := applyRecipe(newUpscaleCmd(), "odd", recipes.Upscale); err == nil || !strings.Contains(err.Error(), "no --thinking flag") {
		t.Errorf("error %v", err)
	}
}

func TestRecipeFlag_NeedsAnImage(t *testing.T) {
	home := tempHome(t)
	if _, err := run(t, "--recipe", "depth", "-f", "out.png"); err == nil || !strings.Contains(err.Error(), "edits an image") {
		t.Errorf("imagine: %v", err)
	}
	writeRecipe(t, home, "print", "command: upscale\nsize: 4K\n")
	if _, err := run(t, "upscale", "--recipe", "print"); err == nil || !strings.Contains(err.Error(), "add -i") {
		t.Errorf("upscale: %v", err)
	}
}

func TestRecipeFlag_UnknownRecipe(t *testing.T) {
	tempHome(t)
	if _, err := run(t, "--recipe", "nope", "-p", "x"); err == nil || !strings.Contains(err.Error(), "no recipe") {
		t.Fatalf("error %v", err)
	}
}

func TestRecipeFlag_NotWithABatchFile(t *testing.T) {
	home := tempHome(t)
	batch := filepath.Join(home, "jobs.yaml")
	if err := os.WriteFile(batch, []byte("a:\n  prompt: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "--recipe", "depth", "-p", batch); err == nil || !strings.Contains(err.Error(), "recipe:") {
		t.Fatalf("error %v, want a pointer to the entry key", err)
	}
}

func TestRecipeCommands(t *testing.T) {
	home := tempHome(t)
	dir := filepath.Join(home, ".config", "imagine", "recipes")

	out, err := run(t, "recipe", "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"depth", "layers", "normals"} {
		if !strings.Contains(out, name) {
			t.Errorf("list misses %s:\n%s", name, out)
		}
	}

	out, err = run(t, "recipe", "show", "depth")
	if err != nil || !strings.Contains(out, "built-in") || !strings.Contains(out, "prompt:") {
		t.Fatalf("show: %v\n%s", err, out)
	}

	// The editor appends a line, as a user would.
	t.Setenv("VISUAL", `printf 'aspect-ratio: "16:9"\n' >>`)
	out, err = run(t, "recipe", "edit", "depth")
	if err != nil || !strings.Contains(out, "edited") {
		t.Fatalf("edit: %v\n%s", err, out)
	}
	r, err := recipes.Open().Get("depth")
	if err != nil || r.Values["aspect-ratio"] != "16:9" || r.Path != filepath.Join(dir, "depth.yaml") {
		t.Fatalf("after edit: %+v %v", r, err)
	}

	// An edit that breaks the file says so and how to fix it.
	t.Setenv("VISUAL", `printf 'thinking: [\n' >>`)
	if _, err := run(t, "recipe", "edit", "depth"); err == nil || !strings.Contains(err.Error(), "imagine recipe edit depth") {
		t.Fatalf("broken edit: %v", err)
	}

	out, err = run(t, "recipe", "reset", "depth")
	if err != nil || !strings.Contains(out, "built-in") {
		t.Fatalf("reset: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "depth.yaml")); !os.IsNotExist(err) {
		t.Error("reset left the file")
	}
}
