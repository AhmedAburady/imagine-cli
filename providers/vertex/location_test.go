package vertex

import (
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/providers/gemini"
)

func TestCheckLocation_GlobalOnlyModel(t *testing.T) {
	for _, model := range []string{gemini.ModelNB3, gemini.ModelFlash} {
		if err := checkLocation(model, "global"); err != nil {
			t.Errorf("%s on global should pass: %v", model, err)
		}
		err := checkLocation(model, "us-central1")
		if err == nil || !strings.Contains(err.Error(), "global") {
			t.Errorf("%s on us-central1 should name the global location, got %v", model, err)
		}
	}
	for _, model := range []string{gemini.ModelPro, gemini.ModelFlashLite} {
		if err := checkLocation(model, "us-central1"); err != nil {
			t.Errorf("%s is regional and should pass: %v", model, err)
		}
	}
}
