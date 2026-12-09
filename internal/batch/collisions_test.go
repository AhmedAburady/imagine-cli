package batch

import (
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/api"
)

func TestDetectCollisions(t *testing.T) {
	dir := t.TempDir()
	mk := func(name, filename string, count int) Resolved {
		return Resolved{DisplayName: name, Params: api.Params{OutputFolder: dir, OutputFilename: filename, NumImages: count}}
	}
	cases := []struct {
		name    string
		entries []Resolved
		want    string // substring of the one expected collision; "" for none
	}{
		{"same file", []Resolved{mk("a", "hero.png", 1), mk("b", "hero.png", 1)}, "both produce"},
		// hero's second image file would be hero_part2.png (live repro 2026-12-09).
		{"part name of another entry", []Resolved{mk("hero", "hero.png", 1), mk("other", "hero_part2.png", 1)}, "second image file (hero.png, hero_part2.png"},
		{"part name in another format", []Resolved{mk("hero", "hero.png", 1), mk("other", "hero_part3.jpg", 1)}, "second image file"},
		{"part of a numbered name", []Resolved{mk("hero", "hero.png", 2), mk("other", "hero_1_part2.png", 1)}, "second image file (hero_1.png"},
		// A layered SVG adds hero.svg next to either entry's raster file.
		{"same stem, two formats", []Resolved{mk("a", "hero.png", 1), mk("b", "hero.jpg", 1)}, "share a name"},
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
