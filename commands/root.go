// Package commands contains all imagine CLI commands.
//
// Root is the generate/edit command (bare `imagine -p "..."`). Only truly
// provider-agnostic flags live on the root (`-p`, `-o`, `-f`, `-n`, `-i`,
// `-r`, `--provider`). Everything else — model, size, aspect ratio,
// grounding, quality, … — is declared by each provider's BindFlags and
// interpreted by its ReadFlags. Flag names can overlap between providers;
// the *active* provider defines the semantics for the current invocation.
//
// Code organisation:
//
//	root.go          — command construction (this file)
//	resolve.go       — provider resolution (hint from args, default chain, order)
//	validate.go      — common-flag map + ownership gate
//	help.go          — provider-aware flag visibility + Examples builder
//	run.go           — orchestrator call + reference loading
//	genprogress.go   — the live progress view of a run
//	ui.go            — shared CLI styling
//	mask.go          — the --mask browser editor's rounds
//	upscale.go       — upscale subcommand
//	describe.go      — describe subcommand shim
//	metadata.go      — metadata subcommand (reads embedded PNG details)
//	providers.go     — providers subcommand (list, show, use)
//	providers_add.go — providers add, from each provider's ConfigSchema
//	recipe.go        — recipe subcommand, and --recipe on every command
//	version.go       — version subcommand
package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/AhmedAburady/imagine-cli/api"
	"github.com/AhmedAburady/imagine-cli/cli"
	"github.com/AhmedAburady/imagine-cli/config"
	"github.com/AhmedAburady/imagine-cli/internal/recipes"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// NewRootCmd builds the root cobra command. activeHint is the best-effort
// provider name to use for help-output flag visibility; pre-parsed from argv
// + config in main() because fang renders help before PreRunE fires.
func NewRootCmd(version, activeHint, describeHint string) *cobra.Command {
	opts := &cli.Options{}
	var providerName string
	// providerOptions is populated in PreRunE from the active provider's
	// ReadFlags call and consumed by RunE. Opaque at this layer — only the
	// provider's Generate type-asserts it.
	var providerOptions any

	longDesc := `imagine is a CLI for generating and editing images through multiple AI providers.

Run bare with -p "<prompt>" to generate. Add -i <reference> to switch to edit mode.
Configuration lives in ~/.config/imagine/config.yaml (see README for the schema).`

	root := &cobra.Command{
		Use:           "imagine",
		Short:         "Generate and edit images via Gemini, Vertex, or OpenAI",
		Long:          longDesc,
		Example:       buildExamples(activeHint),
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			// Positional args carry shell-glob residuals for -i *.png.
			opts.RefInputs = append(opts.RefInputs, args...)

			// Bare invocation → defer to RunE, which prints help and
			// exits 0. Short-circuit here to skip provider resolution
			// and flag reads that would otherwise populate nil options.
			// --mask asks for the prompt in the browser instead.
			opts.PromptFromEditor = maskEditorRequested(cmd)
			if len(opts.Prompts) == 0 && !opts.PromptFromEditor && opts.Recipe == "" {
				return nil
			}

			// A recipe fills the flags the user left unset, so every check
			// below sees its values as if they were typed: --mask included.
			recipe, err := applyRecipe(cmd, opts.Recipe, recipes.Imagine)
			if err != nil {
				return err
			}
			if recipe != nil {
				opts.RecipePrompt = recipe.Prompt
				opts.PromptFromEditor = maskEditorRequested(cmd)
			}

			// Validate first so batch detection can short-circuit the
			// active-provider gate (per-entry filtering replaces it).
			if err := opts.Validate(); err != nil {
				return err
			}

			if opts.IsBatch {
				return nil
			}
			if recipe != nil && recipe.RequiresInput && len(opts.RefInputs) == 0 {
				return fmt.Errorf("recipe %s edits an image: add -i <image>", recipe.Name)
			}

			active, err := resolveProvider(providerName)
			if err != nil {
				return err
			}
			bundle, _ := providers.Get(active)

			if recipe != nil {
				if err := recipe.checkProvider(cmd, bundle); err != nil {
					return err
				}
			}
			if err := enforceFlagSupport(cmd, bundle); err != nil {
				return err
			}

			providerOptions, err = bundle.ReadFlags(cmd)
			if err != nil {
				return err
			}

			return enforceModelSupport(cmd, bundle, providerOptions)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			// Bare invocation (no -p) → print help and exit cleanly.
			if len(opts.Prompts) == 0 && !opts.PromptFromEditor && opts.Recipe == "" {
				return cmd.Help()
			}

			if opts.IsBatch {
				return runBatch(cmd, opts, providerName)
			}

			active, _ := resolveProvider(providerName)
			bundle, _ := providers.Get(active)

			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}
			// Flat auth: every field under providers.<active> in the config
			// is surfaced to the factory. Providers read via auth.Get(key).
			auth, err := resolveAuth(cmd.Context(), cfg, active)
			if err != nil {
				return err
			}

			provider, err := bundle.Factory(auth)
			if err != nil {
				return err
			}
			// Checked on the built provider: WebP support can depend on the auth method.
			if err := providers.CheckOutputFormat(opts.OutputFilename, provider.Info()); err != nil {
				return err
			}

			refs, err := loadReferences(opts.RefInputs)
			if err != nil {
				return err
			}

			req := providers.Request{
				Prompt:     opts.Prompt,
				References: refs,
				Options:    providerOptions,
			}
			if err := providers.ApplyMaskFile(&req, bundle, opts.RefInputs); err != nil {
				return err
			}

			params := api.Params{
				OutputFolder:     opts.Output,
				OutputFilename:   opts.OutputFilename,
				NumImages:        opts.NumImages,
				PreserveFilename: opts.PreserveFilename,
				RefInputPath:     refInputPathFor(opts),
				MaxParallel:      opts.MaxParallel,
			}

			if ms, ok := providerOptions.(providers.MaskSource); ok {
				if editor, _ := ms.MaskSource(); editor {
					return runMaskEditor(cmd.Context(), provider, bundle, req, params, opts, providerOptions)
				}
			}
			return runGeneration(cmd.Context(), provider, req, params, opts, providerOptions)
		},
	}
	root.SetVersionTemplate("imagine {{.Version}}\n")

	f := root.Flags()
	f.StringArrayVarP(&opts.Prompts, "prompt", "p", nil, "Prompt text or path to prompt file; repeatable, parts are concatenated in order")
	f.StringVar(&opts.Separator, "separator", cli.SeparatorFlagDefault, "Text joining repeated -p parts (\\n, \\t escapes interpreted)")
	f.StringVarP(&opts.Output, "output", "o", ".", "Output folder")
	f.StringVarP(&opts.OutputFilename, "filename", "f", "", "Output filename (e.g. image.png); with -n >1 suffixes as image_1.png, image_2.png, ...")
	f.IntVarP(&opts.NumImages, "count", "n", 1, "Number of images to generate (1-20)")
	f.StringSliceVarP(&opts.RefInputs, "input", "i", nil, "Reference image/folder, repeatable (enables edit mode)")
	f.BoolVarP(&opts.PreserveFilename, "replace", "r", false, "Replace: use input filename for output (single file only)")
	f.StringVar(&providerName, "provider", "", "Override the active provider (else: config default, else: first under providers:)")
	f.IntVar(&opts.MaxParallel, "max-parallel", 0, "Cap concurrent provider HTTP requests (0 = unlimited)")
	f.BoolVar(&opts.EmbedMetadata, "embed-metadata", false, "Embed prompt/model/provider into PNG output (PNG only)")
	addRecipeFlag(root, &opts.Recipe, recipes.Imagine)

	// Attach each registered provider's private flags. BindFlags is idempotent,
	// so whichever provider registers a shared flag name (-m, -s) first wins
	// the help description — register the active provider first so its help
	// text surfaces when the user inspects --help.
	for _, name := range providerOrder(activeHint) {
		if b, ok := providers.Get(name); ok && b.BindFlags != nil {
			b.BindFlags(root)
		}
	}

	root.MarkFlagsMutuallyExclusive("filename", "replace")

	// Hide the other providers' flags so --help focuses on the active one.
	applyProviderFlagVisibility(root, activeHint)

	root.AddCommand(
		newDescribeCmd(describeHint),
		newUpscaleCmd(),
		newVersionCmd(version),
		newProvidersCmd(),
		newMetadataCmd(),
		newDocsCmd(),
		newRecipeCmd(),
	)

	return root
}
