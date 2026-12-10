package commands

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/AhmedAburady/imagine-cli/api"
	"github.com/AhmedAburady/imagine-cli/config"
	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/internal/paths"
	"github.com/AhmedAburady/imagine-cli/internal/recipes"
	"github.com/AhmedAburady/imagine-cli/providers"
)

const upscaleExamples = `  imagine upscale -i photo.png -s 4K
  imagine upscale -i ./shots/ -o ./big
  imagine upscale -i photo.png -s 8K -f poster.png
  imagine upscale -i photo.png --provider vertex`

func newUpscaleCmd() *cobra.Command {
	var (
		inputs        []string
		size          string
		output        string
		filename      string
		providerName  string
		embedMetadata bool
		maxParallel   int
		recipe        string
	)
	cmd := &cobra.Command{
		Use:   "upscale -i <image-or-folder> [flags]",
		Short: "Upscale images without changing them",
		Long: `Upscale existing images, keeping their composition and aspect ratio.
There is no prompt: the model adds detail on its own.

photo.png upscaled to 4K is saved as photo_4K.png in -o; -f picks the name when there
is one input. A folder upscales every image in it. Each provider checks its own sizes
and inputs before any call.`,
		Example:       upscaleExamples,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			inputs = append(inputs, args...) // shell-glob residuals of -i *.png
			if len(inputs) == 0 && recipe == "" {
				return cmd.Help()
			}
			if _, err := applyRecipe(cmd, recipe, recipes.Upscale); err != nil {
				return err
			}
			if len(inputs) == 0 {
				return fmt.Errorf("recipe %s upscales an image: add -i <image>", recipe)
			}
			output = paths.ExpandTilde(output) // a recipe's ~ reaches here unexpanded

			active, err := resolveProvider(providerName)
			if err != nil {
				return err
			}
			bundle, _ := providers.Get(active)
			spec := bundle.Upscale
			if spec == nil {
				return fmt.Errorf("provider %q cannot upscale (use --provider %s)", active, strings.Join(providers.ProvidersSupportingUpscale(), " or --provider "))
			}
			if size, err = spec.NormalizeSize(size); err != nil {
				return err
			}

			refs, err := loadReferences(inputs)
			if err != nil {
				return err
			}
			if len(refs) == 0 {
				return errors.New("no readable images at the provided input path")
			}
			names, err := upscaleNames(refs, size, filename)
			if err != nil {
				return err
			}
			if err := checkUpscaleInputs(refs, size, spec); err != nil {
				return err
			}

			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}
			auth, err := resolveAuth(cmd.Context(), cfg, active)
			if err != nil {
				return err
			}
			p, err := bundle.Factory(auth)
			if err != nil {
				return err
			}
			if err := providers.CheckOutputFormat(filename, p.Info()); err != nil {
				return err
			}
			up, ok := p.(providers.Upscaler)
			if !ok {
				return fmt.Errorf("provider %q cannot upscale", active)
			}

			params := api.UpscaleParams{
				OutputFolder: output,
				Filenames:    names,
				Size:         size,
				OutputMIME:   images.OutputMIME(filename),
				MaxInputs:    spec.MaxInputs,
				MaxParallel:  maxParallel,
			}
			if embedMetadata {
				params.Metadata = images.MetadataTags("upscale to "+size, spec.Model, active, nil)
			}

			header := fmt.Sprintf("Upscaling to %s (%s)", size, active)
			out, aborted := runWithProgress(cmd.Context(), header, len(refs), func(ctx context.Context, progress chan<- api.GenerationResult) api.GenerationOutput {
				params.Progress = progress
				return api.RunUpscale(ctx, up, refs, params)
			})
			return reportRun(spec.Model, len(refs), out, aborted)
		},
	}

	f := cmd.Flags()
	f.StringSliceVarP(&inputs, "input", "i", nil, "Image file or folder, repeatable (required)")
	f.StringVarP(&size, "size", "s", "", "Target size ("+upscaleSizesHelp()+"; the first is the default)")
	f.StringVarP(&output, "output", "o", ".", "Output folder")
	f.StringVarP(&filename, "filename", "f", "", "Output filename, one input only (.jpg gives JPEG; default <name>_<size>.png)")
	f.StringVar(&providerName, "provider", "", fmt.Sprintf("Override the active provider (%s)", strings.Join(providers.ProvidersSupportingUpscale(), " or ")))
	f.BoolVar(&embedMetadata, "embed-metadata", false, "Store the model and provider in the PNG")
	f.IntVar(&maxParallel, "max-parallel", 0, "Cap concurrent provider calls (0 = unlimited)")
	addRecipeFlag(cmd, &recipe, recipes.Upscale)
	return cmd
}

// upscaleSizesHelp lists each upscaling provider's sizes, providers with the
// same sizes together: "gemini, vertex: 2K, 4K, 8K".
func upscaleSizesHelp() string {
	var groups []string
	bySizes := map[string][]string{}
	for _, name := range providers.ProvidersSupportingUpscale() {
		b, _ := providers.Get(name)
		key := strings.Join(b.Upscale.Sizes, ", ")
		if _, ok := bySizes[key]; !ok {
			groups = append(groups, key)
		}
		bySizes[key] = append(bySizes[key], name)
	}
	parts := make([]string, len(groups))
	for i, sizes := range groups {
		parts[i] = strings.Join(bySizes[sizes], ", ") + ": " + sizes
	}
	return strings.Join(parts, "; ")
}

// upscaleNames names each input's output: the -f name for a single input,
// else <stem>_<size>.png. Two inputs that would share a name are refused
// before any call.
func upscaleNames(refs []images.Reference, size, filename string) ([]string, error) {
	if filename != "" {
		if len(refs) > 1 {
			return nil, fmt.Errorf("-f names one output, but there are %d inputs; drop -f to get <name>_%s.png for each", len(refs), size)
		}
		return []string{filename}, nil
	}
	names := make([]string, len(refs))
	from := map[string]string{}
	for i, ref := range refs {
		base := filepath.Base(ref.Path)
		names[i] = strings.TrimSuffix(base, filepath.Ext(base)) + "_" + size + ".png"
		key := strings.ToLower(names[i])
		if prev, ok := from[key]; ok {
			return nil, fmt.Errorf("%s and %s would both be saved as %s; upscale them in separate runs or with -f", prev, ref.Path, names[i])
		}
		from[key] = ref.Path
	}
	return names, nil
}

// checkUpscaleInputs reports every input the API would refuse, before any
// call.
func checkUpscaleInputs(refs []images.Reference, size string, spec *providers.Upscale) error {
	var problems []string
	for _, ref := range refs {
		w, h, err := images.Dimensions(ref)
		if err == nil {
			err = spec.CheckInput(w, h, size)
		}
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", ref.Path, err))
		}
	}
	switch len(problems) {
	case 0:
		return nil
	case 1:
		return errors.New(problems[0])
	}
	return fmt.Errorf("cannot upscale:\n  - %s", strings.Join(problems, "\n  - "))
}
