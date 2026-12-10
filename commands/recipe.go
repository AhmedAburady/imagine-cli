package commands

import (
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
)

// applyRecipe loads the recipe name for command and sets each of its values
// on the flag of that name, unless the user set that flag or one it
// excludes: what the user types always wins. On describe the recipe's prompt
// is the --prompt instruction; on imagine the caller puts it before the -p
// parts.
func applyRecipe(cmd *cobra.Command, name, command string) (*recipes.Recipe, error) {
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
	for _, f := range flags {
		if typed[f.name] || typed[cli.Excludes(f.name)] {
			continue
		}
		if err := cmd.Flags().Set(f.name, f.value); err != nil {
			return nil, fmt.Errorf("recipe %s: %s: %w", r.Name, f.name, err)
		}
	}
	return r, nil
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
		_, err := recipeFlags(flags, r)
		return err
	}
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
	store := recipes.Open()
	path, err := store.Prepare(args[0])
	if err != nil {
		return err
	}
	editor := editorCommand(path)
	editor.Stdin, editor.Stdout, editor.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := editor.Run(); err != nil {
		return fmt.Errorf("the editor exited with an error (%w); the recipe is at %s", err, path)
	}
	r, err := store.Get(args[0])
	if err == nil {
		err = newRecipeValidator()(r)
	}
	if err != nil {
		return fmt.Errorf("%w\nFix it with: imagine recipe edit %s", err, args[0])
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
		fields := strings.Fields(editor)
		return exec.Command(fields[0], append(fields[1:], path)...)
	}
	if editor == "" {
		editor = "vi"
	}
	return exec.Command("sh", "-c", editor+` "$@"`, "imagine-editor", path)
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
