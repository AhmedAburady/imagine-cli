package api

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// fakeUpscaler echoes each input back, recording the size of every call.
type fakeUpscaler struct {
	mu    sync.Mutex
	calls []int
}

func (f *fakeUpscaler) Upscale(_ context.Context, req providers.UpscaleRequest) (*providers.Response, error) {
	f.mu.Lock()
	f.calls = append(f.calls, len(req.Images))
	f.mu.Unlock()
	out := make([]providers.GeneratedImage, len(req.Images))
	for i, ref := range req.Images {
		out[i] = providers.GeneratedImage{Data: ref.Data, MimeType: "image/png"}
	}
	return &providers.Response{Images: out}, nil
}

// 15 inputs over a 14-image limit: two calls, every output under its own
// input's name.
func TestRunUpscale_SplitsCallsAndKeepsOrder(t *testing.T) {
	png := testPNG(t)
	dir := t.TempDir()
	var refs []images.Reference
	var names []string
	for i := range 15 {
		refs = append(refs, images.Reference{MimeType: "image/png", Data: append([]byte(nil), png...)})
		names = append(names, fmt.Sprintf("in%02d_2K.png", i))
	}
	up := &fakeUpscaler{}
	out := RunUpscale(context.Background(), up, refs, UpscaleParams{OutputFolder: dir, Filenames: names, Size: "2K", MaxInputs: 14})
	if len(up.calls) != 2 || up.calls[0]+up.calls[1] != 15 || max(up.calls[0], up.calls[1]) != 14 {
		t.Fatalf("calls %v, want 14 + 1", up.calls)
	}
	if len(out.Results) != 15 {
		t.Fatalf("got %d results, want 15", len(out.Results))
	}
	for _, r := range out.Results {
		if r.Error != nil {
			t.Fatalf("input %d: %v", r.Index, r.Error)
		}
		if r.Filename != names[r.Index] {
			t.Errorf("input %d saved as %s, want %s", r.Index, r.Filename, names[r.Index])
		}
		if _, err := os.Stat(filepath.Join(dir, r.Filename)); err != nil {
			t.Errorf("input %d: %v", r.Index, err)
		}
	}
}

// shortUpscaler returns one image fewer than it was sent.
type shortUpscaler struct{}

func (shortUpscaler) Upscale(_ context.Context, req providers.UpscaleRequest) (*providers.Response, error) {
	return &providers.Response{Images: make([]providers.GeneratedImage, len(req.Images)-1)}, nil
}

// A provider that drops an image fails the call's inputs rather than
// misnaming or losing them.
func TestRunUpscale_CountMismatch(t *testing.T) {
	png := testPNG(t)
	refs := []images.Reference{{MimeType: "image/png", Data: png}, {MimeType: "image/png", Data: png}}
	out := RunUpscale(context.Background(), shortUpscaler{}, refs, UpscaleParams{OutputFolder: t.TempDir(), Filenames: []string{"a.png", "b.png"}, MaxInputs: 14})
	if len(out.Results) != 2 {
		t.Fatalf("got %d results, want 2", len(out.Results))
	}
	for _, r := range out.Results {
		if r.Error == nil {
			t.Errorf("input %d: no error for a short response", r.Index)
		}
	}
}

// One absolute -f names the folder too, as in RunGeneration.
func TestRunUpscale_AbsoluteName(t *testing.T) {
	dir := t.TempDir()
	refs := []images.Reference{{MimeType: "image/png", Data: testPNG(t)}}
	out := RunUpscale(context.Background(), &fakeUpscaler{}, refs, UpscaleParams{OutputFolder: ".", Filenames: []string{filepath.Join(dir, "big.png")}, MaxInputs: 14})
	if out.OutputFolder != dir || out.Results[0].Filename != "big.png" {
		t.Errorf("folder %s, name %s; want %s and big.png", out.OutputFolder, out.Results[0].Filename, dir)
	}
	if _, err := os.Stat(filepath.Join(dir, "big.png")); err != nil {
		t.Error(err)
	}
}
