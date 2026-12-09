package batch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/api"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// model is ProviderOpts naming a resolved model.
type model string

func (m model) ResolvedModel() string { return string(m) }

// multiBundle has one model that can save several files per output.
var multiBundle = providers.Bundle{Info: providers.Info{Models: []providers.ModelInfo{{ID: "multi", MultiFile: true}, {ID: "single"}}}}

func TestDetectCollisions(t *testing.T) {
	dir := t.TempDir()
	// mk is an entry on a single-file model; mkMulti one that can save
	// an SVG or further images beside its file.
	mk := func(name, filename string, count int) Resolved {
		return Resolved{DisplayName: name, Bundle: multiBundle, ProviderOpts: model("single"), Params: api.Params{OutputFolder: dir, OutputFilename: filename, NumImages: count}}
	}
	mkMulti := func(name, filename string, count int) Resolved {
		r := mk(name, filename, count)
		r.ProviderOpts = model("multi")
		return r
	}
	cases := []struct {
		name    string
		entries []Resolved
		want    string // substring of the one expected collision; "" for none
	}{
		{"same file", []Resolved{mk("a", "hero.png", 1), mk("b", "hero.png", 1)}, "both produce"},
		// hero's second image file would be hero_part2.png (live repro 2026-12-09).
		{"part name of another entry", []Resolved{mkMulti("hero", "hero.png", 1), mk("other", "hero_part2.png", 1)}, "second image file (hero.png, hero_part2.png"},
		{"part name in another format", []Resolved{mkMulti("hero", "hero.png", 1), mk("other", "hero_part3.jpg", 1)}, "second image file"},
		{"part of a numbered name", []Resolved{mkMulti("hero", "hero.png", 2), mk("other", "hero_1_part2.png", 1)}, "second image file (hero_1.png"},
		// A layered SVG adds hero.svg next to either entry's raster file.
		{"same stem, two formats", []Resolved{mkMulti("a", "hero.png", 1), mk("b", "hero.jpg", 1)}, "share a name"},
		{"same stem, two formats, the later can add files", []Resolved{mk("a", "hero.png", 1), mkMulti("b", "hero.jpg", 1)}, "share a name"},
		// Single-file models write only the file they name.
		{"same stem, two formats, single-file models", []Resolved{mk("a", "hero.png", 1), mk("b", "hero.jpg", 1)}, ""},
		{"part name of a single-file entry", []Resolved{mk("hero", "hero.png", 1), mk("other", "hero_part2.png", 1)}, ""},
		{"letter case", []Resolved{mk("a", "Hero.png", 1), mk("b", "hero.png", 1)}, "both produce"},
		{"distinct names", []Resolved{mk("a", "hero.png", 1), mk("b", "villain.png", 1)}, ""},
		{"numbered siblings are not parts", []Resolved{mk("x", "x.png", 3), mk("y", "x_part2.png", 1)}, ""},
		{"a part-looking name alone", []Resolved{mk("a", "hero_part2.png", 1)}, ""},
		{"own numbered names", []Resolved{mk("a", "hero.png", 3)}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := detectCollisions(c.entries)
			if c.want == "" {
				if len(got) != 0 {
					t.Fatalf("want no collision, got %v", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0], c.want) {
				t.Fatalf("want one collision containing %q, got %v", c.want, got)
			}
		})
	}
}

// A folder and a symlink to it are one folder.
func TestDetectCollisions_SymlinkedFolder(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "latest")
	if err := os.Symlink(out, link); err != nil {
		t.Skip("no symlinks here:", err)
	}
	entries := []Resolved{
		{DisplayName: "a", Params: api.Params{OutputFolder: out, OutputFilename: "hero.png", NumImages: 1}},
		{DisplayName: "b", Params: api.Params{OutputFolder: link, OutputFilename: "hero.png", NumImages: 1}},
	}
	if got := detectCollisions(entries); len(got) != 1 || !strings.Contains(got[0], "both produce") {
		t.Fatalf("want one collision through the link, got %v", got)
	}
}
