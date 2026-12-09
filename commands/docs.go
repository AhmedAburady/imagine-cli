package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/AhmedAburady/imagine-cli/internal/webui"
)

// DocsURL is where the docs live, on the site the release deploys.
const DocsURL = "https://imagine-cli.com/docs"

// newDocsCmd opens the docs in the default browser. The address is printed
// either way, so it can still be followed where no browser can open (an SSH
// session, or with IMAGINE_NO_BROWSER set).
func newDocsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "docs",
		Short: "Open the imagine docs in your browser",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			out := cmd.OutOrStdout()
			if err := webui.OpenBrowser(DocsURL); err != nil {
				fmt.Fprintln(out, "  "+paint(uiPale, "Open the docs in a browser:"))
			} else {
				fmt.Fprintln(out, "  "+paint(uiPale, "Opening the docs in your browser:"))
			}
			fmt.Fprintln(out, "  "+paint(uiCyanStyle, "→")+" "+paint(uiPale, DocsURL))
		},
	}
}
