package api

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
)

const testSVG = `<?xml version="1.0" encoding="UTF-8"?><svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"><g id="bg"/></svg>`

// One output can carry several files: layers or cutouts (all PNG), or a
// layered SVG and its PNG preview.
func TestSaveOne_SeveralFiles(t *testing.T) {
	png := testPNG(t)
	svg := []byte(testSVG)
	layers := providers.GeneratedImage{
		File:  providers.File{Data: png, MimeType: "image/png"},
		Extra: []providers.File{{Data: png, MimeType: "image/png"}, {Data: png, MimeType: "image/png"}},
	}
	svgOut := providers.GeneratedImage{
		File:  providers.File{Data: svg, MimeType: images.MIMESVG},
		Extra: []providers.File{{Data: png, MimeType: "image/png"}},
	}
	cases := []struct {
		name   string
		img    providers.GeneratedImage
		params Params
		want   []string
	}{
		{"layers", layers, Params{OutputFilename: "poster.png", NumImages: 1}, []string{"poster.png", "poster_part2.png", "poster_part3.png"}},
		{"layers -n 2", layers, Params{OutputFilename: "poster.png", NumImages: 2}, []string{"poster_1.png", "poster_1_part2.png", "poster_1_part3.png"}},
		{"svg", svgOut, Params{OutputFilename: "poster.png", NumImages: 1}, []string{"poster.svg", "poster.png"}},
		{"svg as jpg", svgOut, Params{OutputFilename: "poster.jpg", NumImages: 1}, []string{"poster.svg", "poster.jpg"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.params.OutputFolder = t.TempDir()
			res := GenerationResult{Index: 0}
			saveOne(&res, c.img, c.params)
			if res.Error != nil {
				t.Fatalf("saveOne: %v", res.Error)
			}
			got := append([]string{res.Filename}, res.Extra...)
			if !slices.Equal(got, c.want) {
				t.Fatalf("files %v, want %v", got, c.want)
			}
			for _, name := range got {
				data, err := os.ReadFile(filepath.Join(c.params.OutputFolder, name))
				if err != nil {
					t.Fatalf("read %s: %v", name, err)
				}
				if filepath.Ext(name) == ".svg" && string(data) != testSVG {
					t.Errorf("%s: SVG bytes changed", name)
				}
			}
		})
	}
}

// --embed-metadata reaches every PNG; an SVG cannot carry it, so the output
// counts as skipped and the CLI warns.
func TestSaveOne_MetadataAcrossFiles(t *testing.T) {
	png := testPNG(t)
	tags := []images.TextTag{{Key: "prompt", Value: "p"}}
	layers := providers.GeneratedImage{File: providers.File{Data: png}, Extra: []providers.File{{Data: png}}}
	res := GenerationResult{}
	saveOne(&res, layers, Params{OutputFolder: t.TempDir(), OutputFilename: "a.png", NumImages: 1, Metadata: tags})
	if res.Error != nil || !res.metadataEmbedded {
		t.Errorf("two PNG layers: embedded=%v err=%v, want embedded", res.metadataEmbedded, res.Error)
	}
	svgOut := providers.GeneratedImage{File: providers.File{Data: []byte(testSVG), MimeType: images.MIMESVG}, Extra: []providers.File{{Data: png}}}
	res = GenerationResult{}
	saveOne(&res, svgOut, Params{OutputFolder: t.TempDir(), OutputFilename: "a.png", NumImages: 1, Metadata: tags})
	if res.Error != nil || res.metadataEmbedded {
		t.Errorf("svg + preview: embedded=%v err=%v, want skipped", res.metadataEmbedded, res.Error)
	}
}

// Two outputs of one run never overwrite each other, whatever their names.
func TestSaveOne_NeverOverwritesThisRunsFiles(t *testing.T) {
	dir := t.TempDir()
	png := testPNG(t)
	written := NewWritten()
	layers := providers.GeneratedImage{File: providers.File{Data: png}, Extra: []providers.File{{Data: png}}}

	first := GenerationResult{}
	saveOne(&first, layers, Params{OutputFolder: dir, OutputFilename: "hero.png", NumImages: 1, Written: written})
	if first.Error != nil {
		t.Fatalf("hero: %v", first.Error)
	}
	// Another entry named after hero's second file, in the same run, and in
	// another letter case (the macOS default filesystem is case-insensitive).
	for _, name := range []string{"hero_part2.png", "HERO_part2.png"} {
		second := GenerationResult{}
		saveOne(&second, providers.GeneratedImage{Data: png}, Params{OutputFolder: dir, OutputFilename: name, NumImages: 1, Written: written})
		if second.Error == nil || !strings.Contains(second.Error.Error(), "already written by this run") {
			t.Errorf("%s: want an overwrite refusal, got %v", name, second.Error)
		}
	}
	// A later run may overwrite: the registry is per run.
	again := GenerationResult{}
	saveOne(&again, providers.GeneratedImage{Data: png}, Params{OutputFolder: dir, OutputFilename: "hero_part2.png", NumImages: 1, Written: NewWritten()})
	if again.Error != nil {
		t.Errorf("a new run should overwrite: %v", again.Error)
	}
}

// A folder and a symlink to it are one folder to the run's registry.
func TestWritten_SymlinkedFolder(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "latest")
	if err := os.Symlink(out, link); err != nil {
		t.Skip("no symlinks here:", err)
	}
	w := NewWritten()
	if !w.claim(filepath.Join(out, "hero_part2.png")) {
		t.Fatal("first claim refused")
	}
	if w.claim(filepath.Join(link, "hero_part2.png")) {
		t.Error("the same file through a symlink was claimed twice")
	}
}

// When a later file of an output fails to save, the ones on disk are still
// reported.
func TestSaveOne_ReportsFilesSavedBeforeAFailure(t *testing.T) {
	dir := t.TempDir()
	// poster.png can't be written: a folder holds its name.
	if err := os.Mkdir(filepath.Join(dir, "poster.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	img := providers.GeneratedImage{
		File:  providers.File{Data: []byte(testSVG), MimeType: images.MIMESVG},
		Extra: []providers.File{{Data: testPNG(t), MimeType: "image/png"}},
	}
	var res GenerationResult
	saveOne(&res, img, Params{OutputFolder: dir, OutputFilename: "poster.png", NumImages: 1, Written: NewWritten()})
	if res.Error == nil {
		t.Fatal("want an error for the unwritable preview")
	}
	if res.Filename != "poster.svg" || !strings.Contains(res.Error.Error(), "saved: poster.svg") {
		t.Errorf("filename %q, error %v; want poster.svg reported as saved", res.Filename, res.Error)
	}
}
