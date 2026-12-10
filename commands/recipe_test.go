package commands

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/config"
	"github.com/AhmedAburady/imagine-cli/internal/recipes"
	official "github.com/AhmedAburady/imagine-cli/recipes"
)

// recipeHome points the config folder at a temporary one, as
// tempConfigDir does, with Gemini as the default provider, and returns the
// recipes folder in it.
func recipeHome(t *testing.T) string {
	t.Helper()
	cfgPath := tempConfigDir(t)
	cfg := "default_provider: gemini\nproviders:\n  gemini:\n    api_key: test-key\n"
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(config.DefaultConfigDir(), "recipes")
}

// writeRecipe saves a recipe of the user's own.
func writeRecipe(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func testPNG(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "room.png")
	if err := os.WriteFile(path, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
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

// preRun parses args on the root command and runs its PreRunE, which
// applies a recipe and checks the run, without generating anything.
func preRun(t *testing.T, args ...string) error {
	t.Helper()
	root := NewRootCmd("test", "gemini", "")
	if err := root.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	return root.PreRunE(root, root.Flags().Args())
}

func TestApplyRecipe_FillsOnlyUnsetFlags(t *testing.T) {
	recipeHome(t)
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
	dir := recipeHome(t)
	writeRecipe(t, dir, "batchy", "provider: openai\noutput: renders\nfilename: hero.png\ncount: 3\n")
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

// A recipe that sets both -f and -r is caught, not half applied.
func TestRecipe_BothExcludedFlags(t *testing.T) {
	dir := recipeHome(t)
	writeRecipe(t, dir, "both", "prompt: x\nfilename: out.png\nreplace: true\n")
	if err := preRun(t, "--recipe", "both", "-i", testPNG(t)); err == nil || !strings.Contains(err.Error(), "exclude each other") {
		t.Errorf("error %v, want -f and -r refused", err)
	}
}

// A typed -f drops the recipe's replace, as -r drops its filename.
func TestRecipe_TypedFilenameDropsReplace(t *testing.T) {
	dir := recipeHome(t)
	writeRecipe(t, dir, "keep", "prompt: x\nreplace: true\n")
	if err := preRun(t, "--recipe", "keep", "-i", testPNG(t), "-f", "out.png"); err != nil {
		t.Errorf("-f over a replace recipe: %v", err)
	}
}

// A typed --mask-file drops the recipe's mask editor.
func TestRecipe_MaskFileDropsMask(t *testing.T) {
	dir := recipeHome(t)
	writeRecipe(t, dir, "inpaint", "model: nb3\nmask: true\n")
	root := NewRootCmd("test", "gemini", "")
	if err := root.ParseFlags([]string{"--mask-file", "m.png"}); err != nil {
		t.Fatal(err)
	}
	if _, err := applyRecipe(root, "inpaint", recipes.Imagine); err != nil {
		t.Fatal(err)
	}
	if got := root.Flags().Lookup("mask").Value.String(); got != "false" {
		t.Errorf("--mask %s: a typed --mask-file should drop the recipe's mask", got)
	}
}

// A recipe the default provider can't run says which providers can, in its
// own terms rather than a flag the user never typed.
func TestRecipe_ProviderMismatchNamesTheRecipe(t *testing.T) {
	cfgPath := tempConfigDir(t)
	if err := os.WriteFile(cfgPath, []byte("default_provider: openai\nproviders:\n  openai:\n    api_key: k\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := preRun(t, "--recipe", "depth", "-i", testPNG(t))
	if err == nil || !strings.Contains(err.Error(), "recipe depth sets") || !strings.Contains(err.Error(), "--provider gemini or --provider vertex") {
		t.Errorf("error %v", err)
	}
	// A flag the user typed is still reported as theirs.
	err = preRun(t, "-p", "x", "--thinking", "high")
	if err == nil || strings.Contains(err.Error(), "recipe") {
		t.Errorf("typed flag: %v", err)
	}
}

// A recipe naming another provider runs on that provider's own defaults,
// not the defaults of the provider the command started with.
func TestRecipe_ProviderGetsItsOwnDefaults(t *testing.T) {
	cfgPath := tempConfigDir(t)
	cfg := "default_provider: gemini\nproviders:\n  gemini:\n    api_key: k\n  openai:\n    api_key: k\n"
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	writeRecipe(t, filepath.Join(config.DefaultConfigDir(), "recipes"), "oai", "provider: openai\nprompt: A red fox\n")
	if err := preRun(t, "--recipe", "oai"); err != nil {
		t.Errorf("an openai recipe from a gemini default: %v", err)
	}
}

// A mask recipe opens the editor, which asks for the prompt: none is needed.
func TestRecipe_MaskNeedsNoPrompt(t *testing.T) {
	dir := recipeHome(t)
	writeRecipe(t, dir, "inpaint", "requires-input: true\nmodel: nb3\nmask: true\n")
	if err := preRun(t, "--recipe", "inpaint", "-i", testPNG(t)); err != nil {
		t.Errorf("mask recipe: %v", err)
	}
}

func TestRecipe_TypesAreStrict(t *testing.T) {
	dir := recipeHome(t)
	writeRecipe(t, dir, "loose", "prompt: x\nembed-metadata: \"true\"\n")
	if _, err := applyRecipe(NewRootCmd("test", "gemini", ""), "loose", recipes.Imagine); err == nil || !strings.Contains(err.Error(), "true or false") {
		t.Errorf("a quoted bool: %v", err)
	}
	writeRecipe(t, dir, "count", "prompt: x\ncount: two\n")
	if _, err := applyRecipe(NewRootCmd("test", "gemini", ""), "count", recipes.Imagine); err == nil || !strings.Contains(err.Error(), "whole number") {
		t.Errorf("a text count: %v", err)
	}
	// Text flags take a number as text, as batch files do.
	writeRecipe(t, dir, "wide", "prompt: x\naspect-ratio: 16:9\nsize: 2048\n")
	root := NewRootCmd("test", "gemini", "")
	if _, err := applyRecipe(root, "wide", recipes.Imagine); err != nil {
		t.Fatal(err)
	}
	if got := root.Flags().Lookup("size").Value.String(); got != "2048" {
		t.Errorf("size %q", got)
	}
}

func TestApplyRecipe_OtherCommands(t *testing.T) {
	dir := recipeHome(t)
	writeRecipe(t, dir, "print", "command: upscale\nsize: 8K\nembed-metadata: true\n")
	writeRecipe(t, dir, "alt", "command: describe\nprompt: Write alt text in one sentence.\neffort: low\n")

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

	// A typed --prompt wins over the recipe's.
	desc = newDescribeCmd("gemini")
	if err := desc.ParseFlags([]string{"-p", "Mine."}); err != nil {
		t.Fatal(err)
	}
	if _, err := applyRecipe(desc, "alt", recipes.Describe); err != nil {
		t.Fatal(err)
	}
	if got := desc.Flags().Lookup("prompt").Value.String(); got != "Mine." {
		t.Errorf("describe prompt %q: the typed one should win", got)
	}

	// A recipe runs only on its own command.
	for _, tc := range []struct {
		recipe, command, want string
	}{
		{"depth", recipes.Upscale, "imagine --recipe depth"},
		{"print", recipes.Imagine, "imagine upscale --recipe print"},
		{"alt", recipes.Upscale, "imagine describe --recipe alt"},
	} {
		_, err := applyRecipe(newUpscaleCmd(), tc.recipe, tc.command)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s on %s: %v", tc.recipe, tc.command, err)
		}
	}
}

func TestValidateRecipe(t *testing.T) {
	validate := newRecipeValidator()
	for body, want := range map[string]string{
		"prompt: x\nmodel: pro\n":                     "",
		"command: upscale\nsize: 8K\n":                "",
		"command: describe\neffort: low\n":            "",
		"prompt: x\nmodle: pro\n":                     "no --modle flag",
		"command: upscale\nthinking: high\n":          "imagine upscale has no --thinking flag",
		"prompt: x\nembed-metadata: \"yes\"\n":        "true or false",
		"prompt: x\nfilename: a.png\nreplace: true\n": "exclude each other",
		"prompt: x\nmask: true\nmask-file: m.png\n":   "exclude each other",
		// Values a run would refuse.
		"command: upscale\nsize: 16K\n":                              "16K",
		"prompt: x\nmodel: banana9\n":                                "banana9",
		"prompt: x\nmodel: pro\nthinking: high\n":                    "thinking",
		"prompt: x\nprovider: openai\nthinking: high\n":              "doesn't take --thinking",
		"prompt: x\ncount: 50\n":                                     "between 1 and 20",
		"command: describe\neffort: ludicrous\n":                     "ludicrous",
		"prompt: x\nprovider: openai\nmodel: flare\nquality: high\n": "",
	} {
		r, err := recipesParse(t, body)
		if err != nil {
			t.Fatal(err)
		}
		err = validate(r)
		switch {
		case want == "" && err != nil:
			t.Errorf("%q: %v", body, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%q: %v, want %q", body, err, want)
		}
	}
}

// Every recipe shipped in the binary runs on its command.
func TestOfficialRecipesValidate(t *testing.T) {
	listed, err := (&recipes.Store{Official: official.FS}).List()
	if err != nil || len(listed) == 0 {
		t.Fatalf("no official recipes: %v", err)
	}
	validate := newRecipeValidator()
	for _, l := range listed {
		if l.Err != nil {
			t.Errorf("%s: %v", l.Name, l.Err)
			continue
		}
		if err := validate(l.Recipe); err != nil {
			t.Error(err)
		}
	}
}

// recipesParse parses a recipe body through a store, as the CLI reads one.
func recipesParse(t *testing.T, body string) (*recipes.Recipe, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "r.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return (&recipes.Store{Dir: dir, Official: os.DirFS(t.TempDir())}).Get("r")
}

func TestApplyRecipe_UnknownFlag(t *testing.T) {
	dir := recipeHome(t)
	writeRecipe(t, dir, "odd", "command: upscale\nthinking: high\n")
	if _, err := applyRecipe(newUpscaleCmd(), "odd", recipes.Upscale); err == nil || !strings.Contains(err.Error(), "no --thinking flag") {
		t.Errorf("error %v", err)
	}
}

func TestRecipeFlag_NeedsAnImage(t *testing.T) {
	dir := recipeHome(t)
	writeRecipe(t, dir, "print", "command: upscale\nsize: 4K\n")
	writeRecipe(t, dir, "alt", "command: describe\nprompt: alt text\n")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--recipe", "depth", "-f", "out.png"}, "edits an image"},
		{[]string{"upscale", "--recipe", "print"}, "upscales an image: add -i"},
		{[]string{"describe", "--recipe", "alt"}, "describes an image: add -i"},
		// The recipe is checked first: a wrong or missing one says so.
		{[]string{"upscale", "--recipe", "depth"}, "imagine --recipe depth"},
		{[]string{"upscale", "--recipe", "nope"}, "no recipe"},
		{[]string{"describe", "--recipe", "print"}, "imagine upscale --recipe print"},
	} {
		if _, err := run(t, tc.args...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestRecipeFlag_NotWithABatchFile(t *testing.T) {
	recipeHome(t)
	batch := filepath.Join(t.TempDir(), "jobs.yaml")
	if err := os.WriteFile(batch, []byte("a:\n  prompt: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "--recipe", "depth", "-p", batch); err == nil || !strings.Contains(err.Error(), "recipe:") {
		t.Fatalf("error %v, want a pointer to the entry key", err)
	}
}

// TestEditorHelper is the editor the edit tests run: it appends
// IMAGINE_TEST_EDIT to the file it is given, then exits with
// IMAGINE_TEST_EDIT_EXIT, if set.
func TestEditorHelper(t *testing.T) {
	text, ok := os.LookupEnv("IMAGINE_TEST_EDIT")
	if !ok {
		return // a normal test run: only the edit tests run it as their editor
	}
	path := os.Args[len(os.Args)-1]
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err == nil {
		_, err = f.WriteString(text)
		_ = f.Close()
	}
	if err != nil {
		os.Exit(3)
	}
	if os.Getenv("IMAGINE_TEST_EDIT_EXIT") != "" {
		os.Exit(1)
	}
	os.Exit(0)
}

// useEditor makes this test binary the editor, appending text.
func useEditor(t *testing.T, text string, fail bool) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		exe = `"` + exe + `"`
	} else {
		exe = "'" + strings.ReplaceAll(exe, "'", `'\''`) + "'" // sh -c reads it
	}
	t.Setenv("VISUAL", exe+" -test.run=^TestEditorHelper$ --")
	t.Setenv("IMAGINE_TEST_EDIT", text)
	if fail {
		t.Setenv("IMAGINE_TEST_EDIT_EXIT", "1")
	} else {
		t.Setenv("IMAGINE_TEST_EDIT_EXIT", "")
	}
}

func TestEditorCommand(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "nano")
	if got := strings.Join(editorCommand("f.yaml").Args, " "); !strings.Contains(got, "nano") {
		t.Errorf("EDITOR: %s", got)
	}
	t.Setenv("VISUAL", "code --wait")
	if got := strings.Join(editorCommand("f.yaml").Args, " "); !strings.Contains(got, "code --wait") || strings.Contains(got, "nano") {
		t.Errorf("VISUAL over EDITOR: %s", got)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	want := "vi"
	if runtime.GOOS == "windows" {
		want = "notepad"
	}
	if got := strings.Join(editorCommand("f.yaml").Args, " "); !strings.Contains(got, want) {
		t.Errorf("fallback: %s, want %s", got, want)
	}
}

func TestRecipeCommands(t *testing.T) {
	dir := recipeHome(t)

	t.Run("list", func(t *testing.T) {
		out, err := run(t, "recipe", "list")
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"depth", "layers", "normals"} {
			if !strings.Contains(out, name) {
				t.Errorf("list misses %s:\n%s", name, out)
			}
		}
	})

	t.Run("show", func(t *testing.T) {
		out, err := run(t, "recipe", "show", "depth")
		if err != nil || !strings.Contains(out, "built-in") || !strings.Contains(out, "prompt:") {
			t.Fatalf("show: %v\n%s", err, out)
		}
	})

	t.Run("edit unchanged", func(t *testing.T) {
		// Closing the editor without a change leaves the built-in in use.
		useEditor(t, "", false)
		out, err := run(t, "recipe", "edit", "normals")
		if err != nil || !strings.Contains(out, "unchanged") {
			t.Fatalf("edit: %v\n%s", err, out)
		}
		if _, err := os.Stat(filepath.Join(dir, "normals.yaml")); !os.IsNotExist(err) {
			t.Error("an unchanged copy was left behind")
		}
	})

	t.Run("edit", func(t *testing.T) {
		// Editing an official recipe copies it out and marks it edited.
		useEditor(t, "aspect-ratio: \"16:9\"\n", false)
		out, err := run(t, "recipe", "edit", "depth")
		if err != nil || !strings.Contains(out, "edited") {
			t.Fatalf("edit: %v\n%s", err, out)
		}
		r, err := recipes.Open().Get("depth")
		if err != nil || r.Values["aspect-ratio"] != "16:9" || r.Path != filepath.Join(dir, "depth.yaml") {
			t.Fatalf("after edit: %+v %v", r, err)
		}

		// An edit that breaks the file, or names a flag the command lacks,
		// says so and how to fix it.
		useEditor(t, "thinking: [\n", false)
		if _, err := run(t, "recipe", "edit", "depth"); err == nil || !strings.Contains(err.Error(), "imagine recipe edit depth") {
			t.Fatalf("broken edit: %v", err)
		}
		useEditor(t, "", false)
		writeRecipe(t, dir, "depth", "prompt: x\nmodle: pro\n")
		if _, err := run(t, "recipe", "edit", "depth"); err == nil || !strings.Contains(err.Error(), "no --modle flag") {
			t.Fatalf("typo edit: %v", err)
		}

		// A new name starts a custom recipe.
		if out, err := run(t, "recipe", "edit", "hero"); err != nil || !strings.Contains(out, "custom") {
			t.Errorf("new recipe: %v\n%s", err, out)
		}

		// An editor that fails is reported, with the file's path.
		useEditor(t, "", true)
		if _, err := run(t, "recipe", "edit", "hero"); err == nil || !strings.Contains(err.Error(), "hero.yaml") {
			t.Errorf("failing editor: %v", err)
		}

		// No draft is left behind.
		drafts, err := filepath.Glob(filepath.Join(dir, ".*-edit-*"))
		if err != nil || len(drafts) != 0 {
			t.Errorf("drafts left: %v %v", drafts, err)
		}
	})

	t.Run("list with a broken recipe", func(t *testing.T) {
		writeRecipe(t, dir, "broken", "prompt: [\n")
		if out, err := run(t, "recipe", "list"); err != nil || !strings.Contains(out, "broken") {
			t.Errorf("list with a broken recipe: %v\n%s", err, out)
		}
	})

	t.Run("reset", func(t *testing.T) {
		writeRecipe(t, dir, "hero", "prompt: x\n")
		if _, err := recipes.Open().Prepare("depth"); err != nil {
			t.Fatal(err)
		}
		out, err := run(t, "recipe", "reset", "depth")
		if err != nil || !strings.Contains(out, "built-in") {
			t.Fatalf("reset: %v\n%s", err, out)
		}
		if _, err := os.Stat(filepath.Join(dir, "depth.yaml")); !os.IsNotExist(err) {
			t.Error("reset left the file")
		}
		if _, err := run(t, "recipe", "reset", "hero"); err == nil || !strings.HasPrefix(err.Error(), "recipe hero is your own") {
			t.Errorf("reset of a custom recipe: %v", err)
		}
	})
}

func TestPrintUpdate(t *testing.T) {
	var out bytes.Buffer
	printUpdate(&out, nil)
	if out.Len() != 0 {
		t.Errorf("no results printed %q", out.String())
	}
	printUpdate(&out, []recipes.UpdateResult{
		{Name: "depth", Outcome: recipes.Added},
		{Name: "layers", Outcome: recipes.Unchanged},
		{Name: "normals", Outcome: recipes.KeptEdit},
		{Name: "future", Outcome: recipes.Invalid, Err: errors.New("recipe future: no --seed flag")},
	})
	for _, want := range []string{"depth  added", "layers  unchanged", "normals  kept your edits", "future  skipped: recipe future: no --seed flag"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}

func TestSplitCommandLine(t *testing.T) {
	for in, want := range map[string][]string{
		`notepad`:     {"notepad"},
		`code --wait`: {"code", "--wait"},
		`"C:\Program Files\Notepad++\notepad++.exe" -multiInst`: {`C:\Program Files\Notepad++\notepad++.exe`, "-multiInst"},
		`  "a b"  c  `: {"a b", "c"},
		`x""y`:         {"xy"},
	} {
		if got := splitCommandLine(in); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
