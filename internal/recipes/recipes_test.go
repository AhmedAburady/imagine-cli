package recipes

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	official "github.com/AhmedAburady/imagine-cli/recipes"
)

const depthYAML = "description: Depth\nrequires-input: true\nmodel: nb3\nthinking: high\nprompt: |\n  Make a depth map.\n"

func testStore(t *testing.T) *Store {
	t.Helper()
	return &Store{
		Dir:      filepath.Join(t.TempDir(), "recipes"),
		Official: fstest.MapFS{"depth.yaml": {Data: []byte(depthYAML)}},
	}
}

func TestParse(t *testing.T) {
	r, err := Parse("depth", []byte(depthYAML))
	if err != nil {
		t.Fatal(err)
	}
	if r.Prompt != "Make a depth map." || r.Description != "Depth" || !r.RequiresInput || r.Command != Imagine {
		t.Errorf("parsed %+v", r)
	}
	if r.Values["model"] != "nb3" || r.Values["thinking"] != "high" || len(r.Values) != 2 {
		t.Errorf("values %v", r.Values)
	}

	// Settings alone are a recipe, and any flag but input may be set.
	r, err = Parse("hq", []byte("model: pro\nsize: 4K\nprovider: gemini\noutput: ~/renders\nfilename: out.png\ncount: 2\n"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Prompt != "" || r.Values["provider"] != "gemini" || r.Values["count"] != 2 {
		t.Errorf("settings recipe %+v", r)
	}
	if r, err := Parse("big", []byte("command: upscale\nsize: 8K\n")); err != nil || r.Command != Upscale {
		t.Errorf("upscale recipe: %+v %v", r, err)
	}

	for name, body := range map[string]string{
		"input":          "prompt: x\ninput: a.png\n",
		"nested recipe":  "prompt: x\nrecipe: depth\n",
		"unknown cmd":    "command: paint\n",
		"upscale prompt": "command: upscale\nprompt: x\n",
		"list value":     "prompt: x\nsize: [1K, 2K]\n",
		"prompt list":    "prompt: [a, b]\n",
		"not yaml":       "prompt: [\n",
	} {
		if _, err := Parse("t", []byte(body)); err == nil {
			t.Errorf("%s: parsed, want an error", name)
		}
	}
}

func TestOfficialRecipesParse(t *testing.T) {
	files, err := fs.Glob(official.FS, "*"+Ext)
	if err != nil || len(files) == 0 {
		t.Fatalf("no official recipes embedded: %v", err)
	}
	for _, f := range files {
		name := strings.TrimSuffix(f, Ext)
		if err := CheckName(name); err != nil {
			t.Error(err)
		}
		data, _ := fs.ReadFile(official.FS, f)
		r, err := Parse(name, data)
		if err != nil {
			t.Error(err)
			continue
		}
		if r.Description == "" {
			t.Errorf("%s has no description", name)
		}
	}
}

func TestSources(t *testing.T) {
	s := testStore(t)
	r, err := s.Get("depth")
	if err != nil || r.Source != BuiltIn || r.Path != "" {
		t.Fatalf("built-in: %+v %v", r, err)
	}

	// edit copies the built-in out, still official until changed.
	path, err := s.Prepare("depth")
	if err != nil {
		t.Fatal(err)
	}
	if r, _ := s.Get("depth"); r.Source != Official || r.Path != path {
		t.Errorf("copied out: %+v", r)
	}
	if err := os.WriteFile(path, []byte(depthYAML+"size: 4K\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.Get("depth"); r.Source != Edited || r.Values["size"] != "4K" {
		t.Errorf("edited: %+v", r)
	}

	// A new name starts from the starter, which is a valid recipe.
	path, err = s.Prepare("mine")
	if err != nil {
		t.Fatal(err)
	}
	if r, err := s.Get("mine"); err != nil || r.Source != Custom || r.Path != path {
		t.Errorf("own recipe: %+v %v", r, err)
	}

	listed, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 2 || listed[0].Name != "depth" || listed[1].Name != "mine" {
		t.Errorf("list %+v", listed)
	}

	if _, err := s.Get("missing"); err == nil {
		t.Error("a missing recipe loaded")
	}
	if _, err := s.Get("../escape"); err == nil {
		t.Error("a path loaded as a recipe name")
	}
}

func TestReset(t *testing.T) {
	s := testStore(t)
	path, _ := s.Prepare("depth")
	_ = os.WriteFile(path, []byte(depthYAML+"size: 4K\n"), 0o644)
	r, err := s.Reset("depth")
	if err != nil || r == nil || r.Source != BuiltIn {
		t.Fatalf("reset: %+v %v", r, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("reset left the edited file")
	}

	_, _ = s.Prepare("mine")
	if _, err := s.Reset("mine"); err == nil || !strings.Contains(err.Error(), "your own") {
		t.Errorf("reset of an own recipe: %v", err)
	}
	if _, err := s.Reset("missing"); err == nil {
		t.Error("reset of a missing recipe succeeded")
	}
}

// fakeRepo serves a GitHub contents listing and the files it names.
func fakeRepo(t *testing.T, files map[string]string) *Updater {
	t.Helper()
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	mux.HandleFunc("/index", func(w http.ResponseWriter, _ *http.Request) {
		var index []indexEntry
		for name := range files {
			index = append(index, indexEntry{Name: name, Type: "file", DownloadURL: srv.URL + "/raw/" + name})
		}
		index = append(index, indexEntry{Name: "embed.go", Type: "file", DownloadURL: srv.URL + "/raw/embed.go"})
		_ = json.NewEncoder(w).Encode(index)
	})
	mux.HandleFunc("/raw/{name}", func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[r.PathValue("name")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	})
	return &Updater{Client: srv.Client(), IndexURL: srv.URL + "/index"}
}

func outcomes(results []UpdateResult) map[string]Outcome {
	m := map[string]Outcome{}
	for _, r := range results {
		m[r.Name] = r.Outcome
	}
	return m
}

func TestUpdate(t *testing.T) {
	s := testStore(t)
	newDepth := depthYAML + "size: 2K\n"
	u := fakeRepo(t, map[string]string{
		"depth.yaml":   newDepth,
		"normals.yaml": "description: Normals\nprompt: Make normals.\n",
		"future.yaml":  "prompt: x\ninput: a.png\n", // a key this binary refuses
	})

	// First run: everything new is written as official.
	results, err := u.Update(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	got := outcomes(results)
	if got["depth"] != Added || got["normals"] != Added || got["future"] != Invalid {
		t.Fatalf("first update: %v", got)
	}
	if r, _ := s.Get("depth"); r.Source != Official || r.Values["size"] != "2K" {
		t.Errorf("downloaded depth: %+v", r)
	}

	// Second run: nothing changed upstream.
	results, _ = u.Update(context.Background(), s)
	if got := outcomes(results); got["depth"] != Unchanged {
		t.Errorf("second update: %v", got)
	}

	// The user edits depth and writes their own normals: both are kept.
	_ = os.WriteFile(s.Path("depth"), []byte(depthYAML+"size: 4K\n"), 0o644)
	_, _ = s.Reset("normals")
	_ = os.WriteFile(s.Path("normals"), []byte("prompt: my normals\n"), 0o644)
	results, _ = u.Update(context.Background(), s)
	got = outcomes(results)
	if got["depth"] != KeptEdit || got["normals"] != KeptOwn {
		t.Errorf("update over user files: %v", got)
	}
	if r, _ := s.Get("depth"); r.Values["size"] != "4K" {
		t.Error("update overwrote an edited recipe")
	}

	// After a reset, update brings the official version back.
	_, _ = s.Reset("depth")
	results, _ = u.Update(context.Background(), s)
	if got := outcomes(results); got["depth"] != Added {
		t.Errorf("after reset: %v", got)
	}
}

func TestUpdate_ReplacesAnUntouchedOlderCopy(t *testing.T) {
	s := testStore(t)
	if _, err := s.Prepare("depth"); err != nil { // the built-in, copied out unchanged
		t.Fatal(err)
	}
	u := fakeRepo(t, map[string]string{"depth.yaml": depthYAML + "size: 2K\n"})
	results, err := u.Update(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	if got := outcomes(results); got["depth"] != Updated {
		t.Errorf("%v", got)
	}
}
