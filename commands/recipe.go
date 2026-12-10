package commands

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/AhmedAburady/imagine-cli/cli"
	"github.com/AhmedAburady/imagine-cli/internal/recipes"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// applyRecipe loads the recipe name for command and sets each of its values
// on the flag of that name, unless the user set that flag or one it
// excludes: what the user types always wins. On describe the recipe's prompt
// is the --prompt instruction; on imagine the caller puts it before the -p
// parts.
func applyRecipe(cmd *cobra.Command, name, command string) (*appliedRecipe, error) {
	if name == "" {
		return nil, nil
	}
	r, err := recipes.Open().Get(name)
	if err != nil {
		return nil, err
	}
	if r.Command != command {
		return nil, fmt.Errorf("recipe %s is for %s: run it as %s --recipe %s", r.Name, commandLine(r.Command), commandLine(r.Command), r.Name)
	}
	flags, err := recipeFlags(cmd.Flags(), r)
	if err != nil {
		return nil, err
	}
	// What the user typed, before the recipe sets anything.
	typed := map[string]bool{}
	cmd.Flags().Visit(func(fl *pflag.Flag) { typed[fl.Name] = true })
	applied := &appliedRecipe{Recipe: r}
	for _, f := range flags {
		if typed[f.name] || typed[cli.Excludes(f.name)] {
			continue
		}
		if err := cmd.Flags().Set(f.name, f.value); err != nil {
			return nil, fmt.Errorf("recipe %s: %s: %w", r.Name, f.name, err)
		}
		applied.set = append(applied.set, f.name)
	}
	return applied, nil
}

// appliedRecipe is a recipe as applied to a run: the flags it set, the
// ones the user didn't type.
type appliedRecipe struct {
	*recipes.Recipe
	set []string
}

// checkProvider explains a recipe the active provider can't run: one that
// sets a flag the provider doesn't take, or a model it doesn't serve. The
// error names the recipe and the providers that can run it, rather than a
// flag the user never typed.
func (a *appliedRecipe) checkProvider(cmd *cobra.Command, active providers.Bundle) error {
	var misfits []string
	for _, name := range a.set {
		switch {
		case cli.IsCommonFlag(name):
		case !slices.Contains(active.SupportedFlags, name):
			misfits = append(misfits, "--"+name)
		case name == "model":
			if _, err := active.Info.ResolveModel(cmd.Flags().Lookup(name).Value.String()); err != nil {
				misfits = append(misfits, "--model "+cmd.Flags().Lookup(name).Value.String())
			}
		}
	}
	if len(misfits) == 0 {
		return nil
	}
	var fit []string
	for _, name := range providers.List() {
		b, _ := providers.Get(name)
		if a.runsOn(cmd, b) {
			fit = append(fit, name)
		}
	}
	msg := fmt.Sprintf("recipe %s sets %s, which %s doesn't take", a.Name, strings.Join(misfits, " and "), active.Info.Name)
	if len(fit) > 0 {
		msg += fmt.Sprintf(": run it with --provider %s", strings.Join(fit, " or --provider "))
	}
	return errors.New(msg)
}

// runsOn reports whether every provider flag the recipe set, and its
// model, suit bundle b.
func (a *appliedRecipe) runsOn(cmd *cobra.Command, b providers.Bundle) bool {
	for _, name := range a.set {
		if cli.IsCommonFlag(name) {
			continue
		}
		if !slices.Contains(b.SupportedFlags, name) {
			return false
		}
		if name == "model" {
			if _, err := b.Info.ResolveModel(cmd.Flags().Lookup(name).Value.String()); err != nil {
				return false
			}
		}
	}
	return true
}

// recipeFlag is one flag a recipe sets, with its value as text.
type recipeFlag struct{ name, value string }

// recipeFlags checks a recipe against its command's flags and returns what
// it sets, in name order: every key must be a flag, every value of the
// flag's type, and no two keys may exclude each other. Running a recipe and
// validating one share it.
func recipeFlags(flags *pflag.FlagSet, r *recipes.Recipe) ([]recipeFlag, error) {
	values := maps.Clone(r.Values)
	if r.Prompt != "" && r.Command == recipes.Describe {
		values["prompt"] = r.Prompt // describe's prompt is its --prompt instruction
	}
	out := make([]recipeFlag, 0, len(values))
	for _, key := range slices.Sorted(maps.Keys(values)) {
		fl := flags.Lookup(key)
		if fl == nil {
			return nil, fmt.Errorf("recipe %s: %s has no --%s flag", r.Name, commandLine(r.Command), key)
		}
		if other := cli.Excludes(key); other != "" && key < other {
			if _, both := values[other]; both {
				return nil, fmt.Errorf("recipe %s: sets both %s and %s, which exclude each other", r.Name, key, other)
			}
		}
		value, err := flagValue(fl, values[key])
		if err != nil {
			return nil, fmt.Errorf("recipe %s: %w", r.Name, err)
		}
		out = append(out, recipeFlag{key, value})
	}
	return out, nil
}

// flagValue renders a recipe value for fl as a batch file does: true or
// false for a switch, a whole number for a count, and for text, any value
// written as text.
func flagValue(fl *pflag.Flag, v any) (string, error) {
	switch fl.Value.Type() {
	case "bool":
		if b, ok := v.(bool); ok {
			return strconv.FormatBool(b), nil
		}
		return "", fmt.Errorf("%s takes true or false, not %q", fl.Name, fmt.Sprint(v))
	case "int":
		if n, ok := v.(int); ok {
			return strconv.Itoa(n), nil
		}
		return "", fmt.Errorf("%s takes a whole number, not %q", fl.Name, fmt.Sprint(v))
	default:
		return fmt.Sprint(v), nil
	}
}

// recipeCommand is a fresh copy of the command a recipe runs on.
func recipeCommand(command string) (*cobra.Command, error) {
	switch command {
	case recipes.Imagine:
		return NewRootCmd("", "", ""), nil
	case recipes.Upscale:
		return newUpscaleCmd(), nil
	case recipes.Describe:
		return newDescribeCmd(""), nil
	}
	return nil, fmt.Errorf("no command %q", command)
}

// newRecipeValidator checks recipes against their command's flags, so
// recipe edit and recipe update catch a typo, or a flag from a newer
// imagine, before a run does. It builds each command once.
func newRecipeValidator() recipes.Validator {
	sets := map[string]*pflag.FlagSet{}
	return func(r *recipes.Recipe) error {
		flags, ok := sets[r.Command]
		if !ok {
			cmd, err := recipeCommand(r.Command)
			if err != nil {
				return fmt.Errorf("recipe %s: %w", r.Name, err)
			}
			flags = cmd.Flags()
			sets[r.Command] = flags
		}
		if _, err := recipeFlags(flags, r); err != nil {
			return err
		}
		return checkRecipeValues(r)
	}
}

// checkRecipeValues runs a recipe's values through the checks a run makes
// (sizes, models, enums, model gates), on each provider that could run it:
// the one it names, or else any registered one. It passes when one accepts
// it, so update skips a recipe with a value this imagine doesn't know, an
// upscale size: 16K say, rather than install it.
func checkRecipeValues(r *recipes.Recipe) error {
	candidates := providers.List()
	if name, ok := r.Values["provider"]; ok {
		candidates = []string{fmt.Sprint(name)}
	}
	if n, ok := r.Values["count"].(int); ok && (n < 1 || n > 20) {
		return fmt.Errorf("recipe %s: count must be between 1 and 20, not %d", r.Name, n)
	}
	var firstErr error
	for _, name := range candidates {
		b, ok := providers.Get(name)
		if !ok {
			return fmt.Errorf("recipe %s: no provider %q (available: %v)", r.Name, name, providers.List())
		}
		err := recipeRunsOn(r, b)
		if err == nil {
			return nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return fmt.Errorf("recipe %s: %w", r.Name, firstErr)
}

// recipeRunsOn checks a recipe's values against one provider.
func recipeRunsOn(r *recipes.Recipe, b providers.Bundle) error {
	switch r.Command {
	case recipes.Upscale:
		if b.Upscale == nil {
			return fmt.Errorf("%s cannot upscale", b.Info.Name)
		}
		if size, ok := r.Values["size"]; ok {
			_, err := b.Upscale.NormalizeSize(fmt.Sprint(size))
			return err
		}
		return nil
	case recipes.Describe:
		if b.Vision == nil {
			return fmt.Errorf("%s cannot describe images", b.Info.Name)
		}
		if effort, ok := r.Values["effort"]; ok {
			model, _ := r.Values["model"].(string)
			_, err := b.Vision.NormalizeEffortForModel(fmt.Sprint(effort), model)
			return err
		}
		return nil
	}
	values := map[string]any{}
	var keys []string
	for k, v := range r.Values {
		if cli.IsCommonFlag(k) {
			continue
		}
		if !slices.Contains(b.SupportedFlags, k) {
			return fmt.Errorf("%s doesn't take --%s", b.Info.Name, k)
		}
		values[k] = v
		keys = append(keys, k)
	}
	if b.ParseOptions == nil {
		return nil
	}
	filename, _ := r.Values["filename"].(string)
	opts, err := b.ParseOptions(values, providers.Common{Filename: filename})
	if err != nil {
		return err
	}
	if errs := providers.CheckModel(keys, b, opts); len(errs) > 0 {
		return errs[0]
	}
	return nil
}

// commandLine is how a recipe's command is typed.
func commandLine(command string) string {
	if command == recipes.Imagine {
		return "imagine"
	}
	return "imagine " + command
}

// addRecipeFlag binds --recipe on a command that runs recipes for command.
func addRecipeFlag(cmd *cobra.Command, target *string, command string) {
	usage := "Start from a recipe: saved flags and prompt (imagine recipe list); flags you set win"
	if command == recipes.Upscale {
		usage = "Start from a recipe: saved flags (imagine recipe list); flags you set win"
	}
	cmd.Flags().StringVar(target, "recipe", "", usage)
	_ = cmd.RegisterFlagCompletionFunc("recipe", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		return recipes.Open().Names(command), cobra.ShellCompDirectiveNoFileComp
	})
}

func newRecipeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipe",
		Short: "List, edit and update recipes: saved flags and prompts for --recipe",
		Long: `A recipe is a saved set of flags, with or without a prompt: the model,
size, thinking level, provider, output folder, anything but the input.
Start a run from one with --recipe, on imagine, upscale or describe:

  imagine -i room.png --recipe depth -f room_depth.png

Flags you pass win over the recipe's, and on imagine -p adds to its prompt.
The official recipes are built in, and imagine recipe update downloads the
newest. Your own and edited ones live in ~/.config/imagine/recipes.`,
		RunE: runRecipeList,
	}
	names := func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return recipes.Open().Names(""), cobra.ShellCompDirectiveNoFileComp
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "list",
			Short: "List every recipe, its command and where it comes from",
			Args:  cobra.NoArgs,
			RunE:  runRecipeList,
		},
		&cobra.Command{
			Use:               "show <name>",
			Short:             "Print a recipe",
			Args:              cobra.ExactArgs(1),
			ValidArgsFunction: names,
			RunE:              runRecipeShow,
		},
		&cobra.Command{
			Use:   "edit <name>",
			Short: "Open a recipe in $VISUAL or $EDITOR; a new name starts a new recipe",
			Long: `Opens the recipe in $VISUAL, else $EDITOR, else vi (Notepad on Windows).
An official recipe is copied into your recipes folder first; once you change
it, imagine recipe update leaves it alone. A new name starts a recipe of your
own.`,
			Args:              cobra.ExactArgs(1),
			ValidArgsFunction: names,
			RunE:              runRecipeEdit,
		},
		&cobra.Command{
			Use:               "reset <name>",
			Short:             "Discard your changes to an official recipe",
			Args:              cobra.ExactArgs(1),
			ValidArgsFunction: names,
			RunE:              runRecipeReset,
		},
		&cobra.Command{
			Use:   "update",
			Short: "Download the newest official recipes, keeping the ones you edited",
			Args:  cobra.NoArgs,
			RunE:  runRecipeUpdate,
		},
	)
	return cmd
}

var sourceStyles = map[recipes.Source]lipgloss.Style{
	recipes.BuiltIn:  dimStyle,
	recipes.Official: dimStyle,
	recipes.Edited:   uiAmber,
	recipes.Custom:   uiCyanStyle,
}

func runRecipeList(cmd *cobra.Command, _ []string) error {
	store := recipes.Open()
	listed, err := store.List()
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	lipgloss.Fprintln(out)
	lipgloss.Fprintln(out, titleStyle.Render("RECIPES"))
	lipgloss.Fprintln(out)

	maxName := 0
	for _, l := range listed {
		maxName = max(maxName, len(l.Name))
	}
	nameStyle := boldStyle.Width(maxName)
	commandWidth := len(recipes.Describe)
	sourceWidth := len(recipes.BuiltIn)
	for _, l := range listed {
		if l.Err != nil {
			lipgloss.Fprintf(out, "  %s  %s  %s\n", uiAmber.Render("!"), nameStyle.Render(l.Name), uiAmber.Render(l.Err.Error()))
			continue
		}
		r := l.Recipe
		command := dimStyle.Width(commandWidth).Render(r.Command)
		source := sourceStyles[r.Source].Width(sourceWidth).Render(string(r.Source))
		lipgloss.Fprintf(out, "  %s  %s  %s  %s   %s\n", bulletDim, nameStyle.Render(r.Name), command, source, r.Description)
	}
	lipgloss.Fprintln(out)
	footer := fmt.Sprintf("%d recipes", len(listed))
	if store.Dir != "" {
		footer += "  ·  " + store.Dir
	}
	lipgloss.Fprintf(out, "  %s\n", dimStyle.Render(footer))
	lipgloss.Fprintf(out, "  %s\n\n", dimStyle.Render("Use one: imagine -i photo.png --recipe <name>"))
	return nil
}

func runRecipeShow(cmd *cobra.Command, args []string) error {
	r, err := recipes.Open().Get(args[0])
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	where := "built into imagine"
	if r.Path != "" {
		where = r.Path
	}
	fmt.Fprintf(out, "# %s · %s · %s\n", r.Name, r.Source, where)
	_, _ = out.Write(r.Raw)
	if len(r.Raw) > 0 && r.Raw[len(r.Raw)-1] != '\n' {
		fmt.Fprintln(out)
	}
	return nil
}

func runRecipeEdit(cmd *cobra.Command, args []string) error {
	name := args[0]
	store := recipes.Open()
	// The editor works on a draft; the recipe is written once, under the
	// store's lock, when the editor closes.
	draft, original, err := store.Draft(name)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(draft) }()
	editor := editorCommand(draft)
	editor.Stdin, editor.Stdout, editor.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := editor.Run(); err != nil {
		return fmt.Errorf("the editor exited with an error (%w); %s is unchanged", err, store.Path(name))
	}
	edited, err := os.ReadFile(draft)
	if err != nil {
		return err
	}
	if !bytes.Equal(edited, original) {
		if err := store.Save(name, edited); err != nil {
			return err
		}
	}
	r, err := store.Get(name)
	if err == nil {
		err = newRecipeValidator()(r)
	}
	if err != nil {
		return fmt.Errorf("%w\nFix it with: imagine recipe edit %s", err, name)
	}
	if dropped, err := store.DropIfBuiltIn(name); err != nil {
		return err
	} else if dropped {
		fmt.Fprintf(cmd.OutOrStdout(), "  %s %s %s\n", paint(uiCyanStyle, "✓"), r.Name, paint(uiPale, "unchanged: the built-in version stays in use"))
		return nil
	}
	fmt.Fprintf(cmd.OutOrStdout(), "  %s %s %s\n", paint(uiCyanStyle, "✓"), r.Name, paint(uiPale, "("+string(r.Source)+") "+r.Path))
	return nil
}

// editorCommand opens path in $VISUAL, then $EDITOR, then the platform's
// plain editor. On Unix the variable runs through the shell, as git runs it,
// so it may carry arguments ("code --wait") and quoted paths.
func editorCommand(path string) *exec.Cmd {
	editor := strings.TrimSpace(os.Getenv("VISUAL"))
	if editor == "" {
		editor = strings.TrimSpace(os.Getenv("EDITOR"))
	}
	if runtime.GOOS == "windows" {
		if editor == "" {
			return exec.Command("notepad", path)
		}
		fields := splitCommandLine(editor)
		return exec.Command(fields[0], append(fields[1:], path)...)
	}
	if editor == "" {
		editor = "vi"
	}
	return exec.Command("sh", "-c", editor+` "$@"`, "imagine-editor", path)
}

// splitCommandLine splits a Windows command line into words: spaces
// separate them except inside double quotes, which are removed, so
// "C:\Program Files\Notepad++\notepad++.exe" -multiInst is two words.
func splitCommandLine(line string) []string {
	var words []string
	var word strings.Builder
	inWord, quoted := false, false
	for _, r := range line {
		switch {
		case r == '"':
			quoted = !quoted
			inWord = true
		case (r == ' ' || r == '\t') && !quoted:
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		words = append(words, word.String())
	}
	return words
}

func runRecipeReset(cmd *cobra.Command, args []string) error {
	r, err := recipes.Open().Reset(args[0])
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if r == nil {
		fmt.Fprintf(out, "  %s %s removed. Run imagine recipe update to download it again.\n", paint(uiCyanStyle, "✓"), args[0])
		return nil
	}
	fmt.Fprintf(out, "  %s %s is back to the built-in version.\n", paint(uiCyanStyle, "✓"), r.Name)
	return nil
}

func runRecipeUpdate(cmd *cobra.Command, _ []string) error {
	store := recipes.Open()
	results, err := recipes.NewUpdater(newRecipeValidator()).Update(cmd.Context(), store)
	printUpdate(cmd.OutOrStdout(), results)
	if err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "  %s\n\n", paint(uiPale, store.Dir))
	return nil
}

func printUpdate(out io.Writer, results []recipes.UpdateResult) {
	if len(results) == 0 {
		return
	}
	fmt.Fprintln(out)
	for _, r := range results {
		mark, style := "✓", uiCyanStyle
		switch r.Outcome {
		case recipes.Unchanged:
			mark, style = "·", uiPale
		case recipes.KeptEdit, recipes.KeptOwn:
			mark, style = "•", uiAmber
		case recipes.Invalid:
			mark, style = "!", uiAmber
		}
		line := fmt.Sprintf("  %s %s  %s", paint(style, mark), r.Name, paint(uiPale, string(r.Outcome)))
		if r.Err != nil {
			line += paint(uiPale, ": "+r.Err.Error())
		}
		fmt.Fprintln(out, line)
	}
	fmt.Fprintln(out)
}
