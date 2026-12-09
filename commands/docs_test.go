package commands

import (
	"bytes"
	"strings"
	"testing"

	"github.com/AhmedAburady/imagine-cli/internal/webui"
)

// With no browser to open, imagine docs still prints where the docs are.
func TestDocsPrintsTheAddressWithoutABrowser(t *testing.T) {
	t.Setenv(webui.EnvNoBrowser, "1")
	cmd := newDocsCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs(nil)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), DocsURL) {
		t.Fatalf("output %q does not name %s", out.String(), DocsURL)
	}
}

func TestDocsTakesNoArguments(t *testing.T) {
	cmd := newDocsCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"extra"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("imagine docs accepted an argument")
	}
}
