package recipes

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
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

func mustGet(t *testing.T, s *Store, name string) *Recipe {
	t.Helper()
	r, err := s.Get(name)
	if err != nil {
		t.Fatalf("Get(%s): %v", name, err)
	}
	return r
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestParse(t *testing.T) {
	r, err := parse("depth", []byte(depthYAML))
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
	r, err = parse("hq", []byte("model: pro\nsize: 4K\nprovider: gemini\noutput: ~/renders\nfilename: out.png\ncount: 2\n"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Prompt != "" || r.Values["provider"] != "gemini" || r.Values["count"] != 2 {
		t.Errorf("settings recipe %+v", r)
	}
	if r, err := parse("big", []byte("command: upscale\nsize: 8K\n")); err != nil || r.Command != Upscale {
		t.Errorf("upscale recipe: %+v %v", r, err)
	}

	for name, body := range map[string]string{
		"input":          "prompt: x\ninput: a.png\n",
		"nested recipe":  "prompt: x\nrecipe: depth\n",
		"help":           "help: true\n",
		"version":        "version: true\n",
		"unknown cmd":    "command: paint\n",
		"upscale prompt": "command: upscale\nprompt: x\n",
		"list value":     "prompt: x\nsize: [1K, 2K]\n",
		"prompt list":    "prompt: [a, b]\n",
		"float":          "prompt: x\nsize: 1.5\n",
		"requires-input": "requires-input: yes\n",
		"escape":         "prompt: \"\\e]52;c;owned\\a\"\n",
		"escape comment": "prompt: x # \x1b[8m hidden\n",
		"not yaml":       "prompt: [\n",
	} {
		if _, err := parse("t", []byte(body)); err == nil {
			t.Errorf("%s: parsed, want an error", name)
		}
	}
}

func TestOfficialRecipesParse(t *testing.T) {
	files, err := fs.Glob(official.FS, "*"+ext)
	if err != nil || len(files) == 0 {
		t.Fatalf("no official recipes embedded: %v", err)
	}
	for _, f := range files {
		name := strings.TrimSuffix(f, ext)
		if err := checkName(name); err != nil {
			t.Error(err)
		}
		data, err := fs.ReadFile(official.FS, f)
		if err != nil {
			t.Fatal(err)
		}
		r, err := parse(name, data)
		if err != nil {
			t.Error(err)
			continue
		}
		if r.Description == "" {
			t.Errorf("%s has no description", name)
		}
		// Official recipes ship through update, so they keep to what a
		// downloaded recipe may set.
		if err := (&Updater{}).check(name, data); err != nil {
			t.Error(err)
		}
	}
}

func TestSources(t *testing.T) {
	s := testStore(t)
	if r := mustGet(t, s, "depth"); r.Source != BuiltIn || r.Path != "" {
		t.Fatalf("built-in: %+v", r)
	}

	// edit copies the built-in out, still official until changed.
	path, err := s.Prepare("depth")
	if err != nil {
		t.Fatal(err)
	}
	if r := mustGet(t, s, "depth"); r.Source != Official || r.Path != path {
		t.Errorf("copied out: %+v", r)
	}
	mustWrite(t, path, depthYAML+"size: 4K\n")
	if r := mustGet(t, s, "depth"); r.Source != Edited || r.Values["size"] != "4K" {
		t.Errorf("edited: %+v", r)
	}

	// A new name starts from the starter, which is a valid recipe.
	path, err = s.Prepare("mine")
	if err != nil {
		t.Fatal(err)
	}
	if r := mustGet(t, s, "mine"); r.Source != Custom || r.Path != path {
		t.Errorf("own recipe: %+v", r)
	}

	// A broken file is listed with its error, not dropped.
	mustWrite(t, s.path("broken"), "prompt: [\n")
	listed, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, l := range listed {
		names = append(names, l.Name)
	}
	if !slices.Equal(names, []string{"broken", "depth", "mine"}) || listed[0].Err == nil {
		t.Errorf("list %+v", listed)
	}

	if _, err := s.Get("missing"); err == nil {
		t.Error("a missing recipe loaded")
	}
	if _, err := s.Get("../escape"); err == nil {
		t.Error("a path loaded as a recipe name")
	}
}

func TestFilesArePrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix permissions")
	}
	s := testStore(t)
	path, err := s.Prepare("mine")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Prepare("depth"); err != nil { // an official copy: writes the manifest
		t.Fatal(err)
	}
	for p, want := range map[string]os.FileMode{s.Dir: 0o700, path: 0o600, s.path("depth"): 0o600, filepath.Join(s.Dir, manifestName): 0o600} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s: mode %o, want %o", p, got, want)
		}
	}
}

func TestNoConfigFolder(t *testing.T) {
	s := &Store{Official: fstest.MapFS{"depth.yaml": {Data: []byte(depthYAML)}}}
	if r := mustGet(t, s, "depth"); r.Source != BuiltIn {
		t.Errorf("built-in without a folder: %+v", r)
	}
	if listed, err := s.List(); err != nil || len(listed) != 1 {
		t.Errorf("list without a folder: %+v %v", listed, err)
	}
	if _, err := s.Prepare("depth"); !errors.Is(err, errNoDir) {
		t.Errorf("Prepare: %v, want errNoDir", err)
	}
	if _, err := s.Reset("depth"); !errors.Is(err, errNoDir) {
		t.Errorf("Reset: %v, want errNoDir", err)
	}
	if _, err := (&Updater{}).Update(context.Background(), s); !errors.Is(err, errNoDir) {
		t.Errorf("Update: %v, want errNoDir", err)
	}
}

func TestReset(t *testing.T) {
	s := testStore(t)
	path, err := s.Prepare("depth")
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, path, depthYAML+"size: 4K\n")
	r, err := s.Reset("depth")
	if err != nil || r == nil || r.Source != BuiltIn {
		t.Fatalf("reset: %+v %v", r, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("reset left the edited file")
	}

	if _, err := s.Prepare("mine"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Reset("mine"); err == nil || !strings.HasPrefix(err.Error(), "recipe mine is your own") {
		t.Errorf("reset of an own recipe: %v", err)
	}
	if _, err := s.Reset("missing"); err == nil {
		t.Error("reset of a missing recipe succeeded")
	}
}

// fakeRepo serves a GitHub contents listing of files (in name order) and
// their raw contents; a name mapped to "" fails to download.
func fakeRepo(t *testing.T, files map[string]string) (*Updater, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	mux.HandleFunc("/index", func(w http.ResponseWriter, _ *http.Request) {
		index := []map[string]string{{"name": "embed.go", "type": "file"}}
		for _, name := range slices.Sorted(maps.Keys(files)) {
			// The listing's own download_url is ignored: files come from RawBase.
			index = append(index, map[string]string{"name": name, "type": "file", "download_url": "http://elsewhere.invalid/" + name})
		}
		_ = json.NewEncoder(w).Encode(index)
	})
	mux.HandleFunc("/raw/{name}", func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[r.PathValue("name")]
		if !ok || body == "" {
			http.Error(w, "gone", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(body))
	})
	return &Updater{Client: srv.Client(), IndexURL: srv.URL + "/index", RawBase: srv.URL + "/raw/"}, srv
}

func outcomes(results []UpdateResult) map[string]Outcome {
	m := map[string]Outcome{}
	for _, r := range results {
		m[r.Name] = r.Outcome
	}
	return m
}

func update(t *testing.T, u *Updater, s *Store) map[string]Outcome {
	t.Helper()
	results, err := u.Update(context.Background(), s)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	return outcomes(results)
}

func TestUpdate(t *testing.T) {
	s := testStore(t)
	u, _ := fakeRepo(t, map[string]string{
		"depth.yaml":   depthYAML + "size: 2K\n",
		"normals.yaml": "description: Normals\nprompt: Make normals.\n",
		"future.yaml":  "prompt: x\ninput: a.png\n",             // a key this binary refuses
		"steal.yaml":   "prompt: x\noutput: ~/.ssh\n",           // an official recipe can't set it
		"typo.yaml":    "prompt: x\nmodle: pro\n",               // the validator refuses it
		"cmd.yaml":     "command: upscale\nsize: 8K\nseed: 1\n", // so it does this
	})
	u.Validate = func(r *Recipe) error {
		for k := range r.Values {
			if k == "modle" || k == "seed" {
				return errors.New("no --" + k + " flag")
			}
		}
		return nil
	}

	got := update(t, u, s)
	want := map[string]Outcome{"depth": Added, "normals": Added, "future": Invalid, "steal": Invalid, "typo": Invalid, "cmd": Invalid}
	if !maps.Equal(got, want) {
		t.Fatalf("first update: %v", got)
	}
	if r := mustGet(t, s, "depth"); r.Source != Official || r.Values["size"] != "2K" {
		t.Errorf("downloaded depth: %+v", r)
	}
	if _, err := os.Stat(s.path("steal")); !os.IsNotExist(err) {
		t.Error("an invalid recipe was written")
	}

	// Nothing changed upstream.
	if got := update(t, u, s); got["depth"] != Unchanged {
		t.Errorf("second update: %v", got)
	}

	// The user edits depth and writes their own normals: both are kept.
	mustWrite(t, s.path("depth"), depthYAML+"size: 4K\n")
	if r, err := s.Reset("normals"); err != nil || r != nil {
		t.Fatalf("reset of a recipe only update delivers: %+v %v", r, err)
	}
	mustWrite(t, s.path("normals"), "prompt: my normals\n")
	got = update(t, u, s)
	if got["depth"] != KeptEdit || got["normals"] != KeptOwn {
		t.Errorf("update over user files: %v", got)
	}
	if r := mustGet(t, s, "depth"); r.Values["size"] != "4K" {
		t.Error("update overwrote an edited recipe")
	}

	// After a reset, update brings the official version back.
	if _, err := s.Reset("depth"); err != nil {
		t.Fatal(err)
	}
	if got := update(t, u, s); got["depth"] != Added {
		t.Errorf("after reset: %v", got)
	}
}

func TestUpdate_ReplacesAnUntouchedOlderCopy(t *testing.T) {
	s := testStore(t)
	if _, err := s.Prepare("depth"); err != nil { // the built-in, copied out unchanged
		t.Fatal(err)
	}
	u, _ := fakeRepo(t, map[string]string{"depth.yaml": depthYAML + "size: 2K\n"})
	if got := update(t, u, s); got["depth"] != Updated {
		t.Errorf("%v", got)
	}
}

func TestUpdate_Failures(t *testing.T) {
	status := func(code int) *Updater {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }))
		t.Cleanup(srv.Close)
		return &Updater{Client: srv.Client(), IndexURL: srv.URL, RawBase: srv.URL + "/"}
	}
	for name, tc := range map[string]struct {
		u    *Updater
		want string
	}{
		"no folder yet": {status(http.StatusNotFound), "no official recipes to download yet"},
		"rate limited":  {status(http.StatusForbidden), "403"},
		"server error":  {status(http.StatusInternalServerError), "500"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tc.u.Update(context.Background(), testStore(t))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want %q", err, tc.want)
			}
		})
	}

	t.Run("cancelled", func(t *testing.T) {
		u, _ := fakeRepo(t, map[string]string{"depth.yaml": depthYAML})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := u.Update(ctx, testStore(t)); !errors.Is(err, context.Canceled) {
			t.Errorf("error %v, want context.Canceled", err)
		}
	})

	t.Run("partway", func(t *testing.T) {
		s := testStore(t)
		u, _ := fakeRepo(t, map[string]string{"a.yaml": "prompt: a\n", "b.yaml": ""})
		results, err := u.Update(context.Background(), s)
		if err == nil || !strings.Contains(err.Error(), "download b.yaml") {
			t.Fatalf("error %v", err)
		}
		if got := outcomes(results); got["a"] != Added || len(got) != 1 {
			t.Errorf("results before the failure: %v", got)
		}
	})

	t.Run("too large", func(t *testing.T) {
		u, _ := fakeRepo(t, map[string]string{"big.yaml": "prompt: " + strings.Repeat("x", maxRecipeSize) + "\n"})
		if _, err := u.Update(context.Background(), testStore(t)); err == nil || !strings.Contains(err.Error(), "larger than") {
			t.Errorf("error %v", err)
		}
	})
}

func TestSameOrigin(t *testing.T) {
	req := func(url string) *http.Request {
		r, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	from := []*http.Request{req("https://raw.githubusercontent.com/a")}
	if err := sameOrigin(req("https://raw.githubusercontent.com/b"), from); err != nil {
		t.Errorf("same host: %v", err)
	}
	for _, to := range []string{"http://raw.githubusercontent.com/b", "https://evil.example/b", "http://127.0.0.1/b"} {
		if err := sameOrigin(req(to), from); err == nil {
			t.Errorf("redirect to %s allowed", to)
		}
	}
	long := make([]*http.Request, 10)
	for i := range long {
		long[i] = from[0]
	}
	if err := sameOrigin(req("https://raw.githubusercontent.com/b"), long); err == nil {
		t.Error("an eleventh redirect allowed")
	}
}

func TestLocalOnly(t *testing.T) {
	for _, k := range []string{"output", "filename", "replace", "provider", "mask", "mask-file", "count", "embed-metadata", "max-parallel", "input", "recipe"} {
		if err := (&Updater{}).check("r", []byte("prompt: x\n"+k+": x\n")); err == nil {
			t.Errorf("a downloaded recipe may set %s", k)
		}
	}
	for _, k := range []string{"separator", "model", "size", "thinking", "aspect-ratio", "background"} {
		if localOnly(k) {
			t.Errorf("%s should be open to official recipes", k)
		}
	}
}

func TestNames(t *testing.T) {
	s := testStore(t)
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, s.path("print"), "command: upscale\nsize: 8K\n")
	mustWrite(t, s.path("broken"), "prompt: [\n")
	if got := s.Names(""); !slices.Equal(got, []string{"depth", "print"}) {
		t.Errorf("all: %v", got)
	}
	if got := s.Names(Upscale); !slices.Equal(got, []string{"print"}) {
		t.Errorf("upscale: %v", got)
	}
}

func TestNullManifest(t *testing.T) {
	s := testStore(t)
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(s.Dir, manifestName), "null")
	if _, err := s.Prepare("depth"); err != nil {
		t.Fatalf("Prepare over a null manifest: %v", err)
	}
	if r := mustGet(t, s, "depth"); r.Source != Official {
		t.Errorf("source %s", r.Source)
	}
}

// The updater NewUpdater builds refuses a redirect off the host.
func TestNewUpdater_RefusesRedirects(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"name":"depth.yaml","type":"file"}]`))
	}))
	t.Cleanup(other.Close)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	u := NewUpdater(nil)
	u.IndexURL, u.RawBase = srv.URL, srv.URL+"/"
	if _, err := u.Update(context.Background(), testStore(t)); err == nil || !strings.Contains(err.Error(), "refusing a redirect") {
		t.Errorf("error %v, want the redirect refused", err)
	}
}

func TestDropIfBuiltIn(t *testing.T) {
	s := testStore(t)
	if _, err := s.Prepare("depth"); err != nil {
		t.Fatal(err)
	}
	if dropped, err := s.DropIfBuiltIn("depth"); err != nil || !dropped {
		t.Fatalf("unchanged copy: %v %v", dropped, err)
	}
	if r := mustGet(t, s, "depth"); r.Source != BuiltIn {
		t.Errorf("after drop: %s", r.Source)
	}

	// An edited copy, and a recipe of the user's own, stay.
	path, err := s.Prepare("depth")
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, path, depthYAML+"size: 4K\n")
	mustWrite(t, s.path("mine"), "prompt: x\n")
	for _, name := range []string{"depth", "mine", "missing"} {
		if dropped, err := s.DropIfBuiltIn(name); err != nil || dropped {
			t.Errorf("%s: dropped %v, %v", name, dropped, err)
		}
	}
}
