package commands

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AhmedAburady/imagine-cli/api"
	"github.com/AhmedAburady/imagine-cli/cli"
	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/internal/maskeditor"
	"github.com/AhmedAburady/imagine-cli/internal/webui"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// runMaskEditor is `imagine -i image.png --mask`: it opens the browser
// editor on the first -i image, waits for the painted regions and their
// prompts, runs the edit, and shows the results in the page as well as in
// the terminal. The page can then start another round, on a result or on
// the original; each round saves its own files, until the page closes the
// session or goes away.
func runMaskEditor(ctx context.Context, provider providers.Provider, bundle providers.Bundle, req providers.Request, params api.Params, opts *cli.Options, providerOpts any) error {
	if bundle.Mask == nil {
		return fmt.Errorf("provider %q cannot edit with a mask", bundle.Info.Name)
	}
	base, refs, err := providers.SplitMaskBase("--mask", opts.RefInputs, req.References)
	if err != nil {
		return err
	}

	sess, err := maskeditor.Start(maskeditor.Config{
		Image:    base,
		Prompt:   req.Prompt,
		Spec:     bundle.Mask,
		Provider: bundle.Info.Name,
	})
	if err != nil {
		return err
	}
	defer func() { _ = sess.Close() }()

	url := sess.URL()
	fmt.Println()
	fmt.Println(" " + paint(uiHeader, "Mask editor") + "  " + paint(uiPale, "paint what to change in "+filepath.Base(base.Path)+", then Generate"))
	if err := webui.OpenBrowser(url); err != nil {
		fmt.Println("  " + paint(uiPale, "Open this page in a browser on this machine:"))
	}
	fmt.Println("  " + paint(uiCyanStyle, "→") + " " + paint(uiPale, url))
	fmt.Println()

	// One registry for every round, so a round can never write over another.
	params.Written = api.NewWritten()
	var last error
	for {
		edit, err := sess.Wait(ctx)
		switch {
		case errors.Is(err, maskeditor.ErrCancelled) && sess.Round() == 1:
			fmt.Println(" " + paint(uiPale, "Cancelled in the browser; nothing was sent."))
			return nil
		case errors.Is(err, maskeditor.ErrCancelled), errors.Is(err, maskeditor.ErrClosed), errors.Is(err, maskeditor.ErrGone):
			return last
		case err != nil:
			return err
		}

		round := params
		if n := sess.Round(); n > 1 {
			round = nextRoundNames(params, base, n)
			fmt.Println(" " + paint(uiHeader, fmt.Sprintf("Edit %d", n)) + "  " + paint(uiPale, roundSource[sess.Source()]))
		}
		req.Masked, req.References, req.Prompt = edit, refs, edit.Regions[0].Prompt
		// A tab closed mid-edit stops the run, and the CLI with it (an
		// aborted run's report exits, so the notice comes first).
		runCtx, stop := sess.WhileOpen(ctx)
		last = runGenerationThen(runCtx, provider, req, round, opts, providerOpts, func(out api.GenerationOutput) {
			sess.Finish(savedPaths(out), runError(out))
			if errors.Is(context.Cause(runCtx), maskeditor.ErrGone) {
				fmt.Println(" " + paint(uiPale, "The editor page went away, so the edit was stopped."))
			}
		})
		left := context.Cause(runCtx)
		stop()
		if errors.Is(left, maskeditor.ErrGone) {
			return last
		}
		fmt.Println("  " + paint(uiPale, "Start another round in the browser, on a result or the original, or press Done there to finish."))
	}
}

// roundSource says what a later round edits.
var roundSource = map[maskeditor.Source]string{
	maskeditor.SourceResult:   "on the result of the last edit",
	maskeditor.SourceOriginal: "on the original image",
	maskeditor.SourceSame:     "again on the same image",
}

// nextRoundNames names round n's files after the first round's: -f
// edited.png gives edited_v2.png, and -r photo.png gives photo_v2.png, so no
// round replaces another. Timestamped default names are already unique.
func nextRoundNames(p api.Params, base images.Reference, n int) api.Params {
	suffix := fmt.Sprintf("_v%d", n)
	switch {
	case p.OutputFilename != "":
		ext := filepath.Ext(p.OutputFilename)
		p.OutputFilename = strings.TrimSuffix(p.OutputFilename, ext) + suffix + ext
	case p.PreserveFilename:
		name := filepath.Base(base.Path)
		p.OutputFilename = strings.TrimSuffix(name, filepath.Ext(name)) + suffix + ".png"
		p.PreserveFilename = false
	}
	return p
}

// savedPaths lists every file the run saved, as absolute paths, in output
// order.
func savedPaths(out api.GenerationOutput) []string {
	var paths []string
	for _, r := range out.Results {
		if r.Error != nil {
			continue
		}
		for _, name := range append([]string{r.Filename}, r.Extra...) {
			p := images.OutputPath(out.OutputFolder, name)
			if abs, err := filepath.Abs(p); err == nil {
				p = abs
			}
			paths = append(paths, p)
		}
	}
	return paths
}

// runError is the run's failures joined, or nil when every output saved.
func runError(out api.GenerationOutput) error {
	var errs []error
	for _, r := range out.Results {
		if r.Error != nil {
			errs = append(errs, r.Error)
		}
	}
	return errors.Join(errs...)
}

// maskEditorRequested reports whether --mask is on: the one provider flag
// that changes what the root command needs, since the editor asks for the
// prompt in the browser instead of -p. Its value counts, not its presence,
// so --mask=false still needs -p.
func maskEditorRequested(cmd *cobra.Command) bool {
	f := cmd.Flags().Lookup("mask")
	return f != nil && f.Value.String() == "true"
}
