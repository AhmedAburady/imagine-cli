package commands

import (
	"slices"
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/internal/images"
)

func TestUpscaleNames(t *testing.T) {
	refs := []images.Reference{{Path: "shots/a.jpg"}, {Path: "shots/b.png"}}
	got, err := upscaleNames(refs, "4K", "")
	if err != nil || !slices.Equal(got, []string{"a_4K.png", "b_4K.png"}) {
		t.Fatalf("got %v, %v; want a_4K.png b_4K.png", got, err)
	}
	if got, err := upscaleNames(refs[:1], "2K", "hero.jpg"); err != nil || !slices.Equal(got, []string{"hero.jpg"}) {
		t.Errorf("-f with one input: got %v, %v", got, err)
	}
	if _, err := upscaleNames(refs, "2K", "hero.png"); err == nil || !strings.Contains(err.Error(), "2 inputs") {
		t.Errorf("-f with two inputs: want a refusal, got %v", err)
	}
	// Two inputs with one stem would overwrite each other.
	if _, err := upscaleNames([]images.Reference{{Path: "x/a.png"}, {Path: "y/A.jpg"}}, "2K", ""); err == nil || !strings.Contains(strings.ToLower(err.Error()), "a_2k.png") {
		t.Errorf("shared stem: want a refusal naming the file, got %v", err)
	}
}
