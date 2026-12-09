package commands

import (
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/api"
)

// Every file an output saved is listed, one per line, in the IMAGE cell.
func TestResultsTable_ListsEveryFile(t *testing.T) {
	out := resultsTable("gemini-nano-banana-3", []api.GenerationResult{
		{Index: 0, Filename: "poster.svg", Extra: []string{"poster.png"}},
		{Index: 1, Filename: "layers.png", Extra: []string{"layers_part2.png", "layers_part3.png"}},
	}, "/tmp/out")
	for _, name := range []string{"poster.svg", "poster.png", "layers.png", "layers_part2.png", "layers_part3.png"} {
		if !strings.Contains(out, name) {
			t.Errorf("table is missing %s:\n%s", name, out)
		}
	}
	var widths []int
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "│") || strings.HasPrefix(line, "╭") || strings.HasPrefix(line, "╰") {
			widths = append(widths, len([]rune(line)))
		}
	}
	for _, w := range widths {
		if w != widths[0] {
			t.Fatalf("table rows differ in width (%v):\n%s", widths, out)
		}
	}
}
