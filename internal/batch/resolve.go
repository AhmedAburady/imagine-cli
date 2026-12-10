package batch

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/AhmedAburady/imagine-cli/api"
	"github.com/AhmedAburady/imagine-cli/cli"
	"github.com/AhmedAburady/imagine-cli/config"
	"github.com/AhmedAburady/imagine-cli/internal/images"
	"github.com/AhmedAburady/imagine-cli/internal/paths"
	"github.com/AhmedAburady/imagine-cli/internal/recipes"
	"github.com/AhmedAburady/imagine-cli/providers"
)

// Resolved is one entry with all inputs resolved against CLI defaults
// and ready for the orchestrator.
type Resolved struct {
	Key         string
	Index       int
	DisplayName string // "hero_shot" or "[2]"

	Provider     providers.Provider
	Bundle       providers.Bundle
	Request      providers.Request
	Params       api.Params
	ProviderOpts any
}

// ResolveContext is everything Resolve needs: the parsed spec, the CLI's
// already-bound common options, the cobra command (so the resolver can
// ask which flags the user *explicitly* set), the loaded config, and
// the resolved global default provider.
type ResolveContext struct {
	Spec            *Spec
	CLIOptions      *cli.Options
	Cmd             *cobra.Command
	Config          *config.Config
	DefaultProvider string
	// Recipes resolves entries' recipe: keys; nil means the user's.
	Recipes *recipes.Store
}

// Resolve walks every entry, fills in defaults from the CLI invocation,
// validates all of them up front, and returns the resolved jobs. It
// fails fast on parse errors at the entry level but collects the rest
// into a single multi-line error so users see every problem at once
// rather than fixing them one at a time.
func Resolve(rc ResolveContext) ([]Resolved, error) {
	explicit := collectExplicitProviderFlags(rc.Cmd)

	resolved := make([]Resolved, 0, len(rc.Spec.Entries))
	var errs []string

	// Cache Provider instances across entries that share a name. Vertex
	// in particular pays for GCP client setup; a 50-entry batch sharing
	// one provider builds the client once instead of fifty times.
	//
	// providerErrCache memoises construction *failures* too. Without it, a
	// broken op:// reference (locked vault, timed-out `op` CLI) would
	// re-spawn `op read` once per entry that targets the same provider —
	// 100 entries × 5s timeout = 500s before all errors surface.
	providerCache := map[string]providers.Provider{}
	providerErrCache := map[string]error{}
	// Entries naming the same recipe share one read of it.
	recipeLoads := newRecipeCache(rc.Recipes)

	for _, entry := range rc.Spec.Entries {
		r, err := resolveOne(entry, rc, explicit, recipeLoads, providerCache, providerErrCache)
		if err != nil {
			errs = append(errs, fmt.Sprintf("entry %s: %v", displayName(entry), err))
			continue
		}
		resolved = append(resolved, r)
	}

	// Cross-entry: a user-set CLI flag must be claimed by at least one
	// entry's provider. Delegated to the shared gate.
	if unclaimed := crossEntryUnclaimed(explicit, resolved); len(unclaimed) > 0 {
		errs = append(errs, unclaimed...)
	}

	if collisions := detectCollisions(resolved); len(collisions) > 0 {
		errs = append(errs, collisions...)
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("batch validation:\n  - %s", strings.Join(errs, "\n  - "))
	}
	return resolved, nil
}

// collectExplicitProviderFlags returns provider-private flags the user
// set on the CLI invocation, mapped to typed values. Common flags
// aren't included — the runner uses cli.Options directly for those.
//
// Typing matters: pflag's Value.String() always renders to a string
// (so a bool flag becomes "true"), but flagspec.Parse treats incoming
// values strictly per kind (bool fields reject string "true" to keep
// YAML/JSON content honest). The CLI-side plumbing converts back to
// bool/int here so the strict rule downstream stays meaningful.
func collectExplicitProviderFlags(cmd *cobra.Command) map[string]any {
	out := map[string]any{}
	if cmd == nil {
		return out
	}
	cmd.Flags().Visit(func(fl *pflag.Flag) {
		if cli.IsCommonFlag(fl.Name) {
			return
		}
		raw := fl.Value.String()
		switch fl.Value.Type() {
		case "bool":
			if b, err := strconv.ParseBool(raw); err == nil {
				out[fl.Name] = b
				return
			}
		case "int":
			if n, err := strconv.Atoi(raw); err == nil {
				out[fl.Name] = n
				return
			}
		}
		out[fl.Name] = raw
	})
	return out
}

func resolveOne(entry Entry, rc ResolveContext, explicit map[string]any, recipeLoads *recipeCache, providerCache map[string]providers.Provider, providerErrCache map[string]error) (Resolved, error) {
	raw, recipe, err := withRecipe(entry.Raw, recipeLoads, typedOnCLI(rc.Cmd))
	if err != nil {
		return Resolved{}, err
	}
	common, providerKeys, err := splitEntryRaw(raw)
	if err != nil {
		return Resolved{}, err
	}

	// A prompt naming a file becomes its contents, resolved against the batch
	// file's directory; a .yaml/.json path is read literally, never nested.
	effSeparator := rc.CLIOptions.Separator
	if common.separator != nil {
		effSeparator = *common.separator
	}
	promptText, err := cli.ResolvePromptParts(common.prompt, effSeparator, filepath.Dir(rc.Spec.Path))
	if err != nil {
		return Resolved{}, err
	}
	if recipe != nil {
		if promptText, err = cli.JoinPrompts([]string{recipe.Prompt, promptText}, effSeparator); err != nil {
			return Resolved{}, err
		}
	}
	if promptText == "" {
		return Resolved{}, fmt.Errorf("prompt is required")
	}

	// Effective provider: entry override → CLI --provider/config default.
	provName := common.provider
	if provName == "" {
		provName = rc.DefaultProvider
	}
	if provName == "" {
		return Resolved{}, fmt.Errorf("no provider resolved (set provider: in entry or --provider on CLI)")
	}
	bundle, ok := providers.Get(provName)
	if !ok {
		return Resolved{}, fmt.Errorf("unknown provider %q (available: %v)", provName, providers.List())
	}
	if bundle.ParseOptions == nil {
		return Resolved{}, fmt.Errorf("provider %q does not support batch invocation", provName)
	}

	// Common-flag values: CLI defaults overlaid with entry overrides.
	effOutput := rc.CLIOptions.Output
	if common.output != nil {
		effOutput = *common.output
	}
	effOutput = paths.ExpandTilde(effOutput)

	effFilename := rc.CLIOptions.OutputFilename
	if common.filename != nil {
		effFilename = *common.filename
	}
	if effFilename == "" && entry.Key != "" {
		effFilename = sanitizeStem(entry.Key)
	}

	effCount := rc.CLIOptions.NumImages
	if common.count != nil {
		effCount = *common.count
	}
	if effCount < 1 || effCount > 20 {
		return Resolved{}, fmt.Errorf("count must be between 1 and 20 (got %d)", effCount)
	}

	var effInputs []string
	if common.input != nil {
		effInputs = common.input
	} else {
		effInputs = append([]string(nil), rc.CLIOptions.RefInputs...)
	}
	for i, ref := range effInputs {
		effInputs[i] = paths.ExpandTilde(ref)
	}
	if recipe != nil && recipe.RequiresInput && len(effInputs) == 0 {
		return Resolved{}, fmt.Errorf("recipe %s edits an image: add an input key to the entry", recipe.Name)
	}
	for _, ref := range effInputs {
		info, err := os.Stat(ref)
		if os.IsNotExist(err) {
			return Resolved{}, fmt.Errorf("reference path does not exist: %s", ref)
		}
		if err != nil {
			return Resolved{}, fmt.Errorf("cannot access reference %s: %v", ref, err)
		}
		if info.IsDir() {
			count, _ := images.CountInDir(ref)
			if count == 0 {
				return Resolved{}, fmt.Errorf("no images found in reference directory: %s", ref)
			}
		} else if !images.IsSupported(ref) {
			return Resolved{}, fmt.Errorf("unsupported image format: %s", ref)
		}
	}

	effReplace := false
	if common.replace != nil {
		effReplace = *common.replace
	}
	if common.filename != nil && *common.filename != "" && effReplace {
		return Resolved{}, fmt.Errorf("filename and replace are mutually exclusive")
	}
	if effReplace {
		if len(effInputs) == 0 {
			return Resolved{}, fmt.Errorf("replace: true requires input")
		}
		if len(effInputs) > 1 {
			return Resolved{}, fmt.Errorf("replace: true only works with a single input file")
		}
		info, _ := os.Stat(effInputs[0])
		if info != nil && info.IsDir() {
			return Resolved{}, fmt.Errorf("replace: true only works with a single file, not a folder")
		}
	}

	// Provider-private values: explicit CLI flags filtered by this
	// provider's supported set (so --thinking high silently skips
	// openai entries), layered with entry overrides.
	supportedSet := make(map[string]bool, len(bundle.SupportedFlags))
	for _, f := range bundle.SupportedFlags {
		supportedSet[f] = true
	}
	pvtMap := map[string]any{}
	for name, val := range explicit {
		if supportedSet[name] {
			pvtMap[name] = val
		}
	}
	maps.Copy(pvtMap, providerKeys)

	if err := checkEntryKeys(providerKeys, bundle); err != nil {
		return Resolved{}, err
	}

	providerOpts, err := bundle.ParseOptions(pvtMap, providers.Common{Filename: effFilename})
	if err != nil {
		return Resolved{}, err
	}

	// Model-level gate via the shared providers.CheckModel helper. The
	// "set" names are pvtMap's keys — explicit CLI + entry overrides —
	// which is the per-entry equivalent of cmd.Flags().Visit.
	if errs := providers.CheckModel(mapKeys(pvtMap), bundle, providerOpts); len(errs) > 0 {
		return Resolved{}, errs[0]
	}

	// Auth + Provider construction. Cached by provider name — entries
	// sharing a provider reuse one instance. Missing credentials still
	// surface here on the first miss, and the failure is memoised so
	// subsequent entries don't re-trigger expensive secret lookups.
	providerInst, ok := providerCache[provName]
	if !ok {
		if cachedErr, failed := providerErrCache[provName]; failed {
			return Resolved{}, cachedErr
		}
		var auth providers.Auth
		if rc.Config != nil {
			var ctx context.Context
			if rc.Cmd != nil {
				ctx = rc.Cmd.Context()
			} else {
				ctx = context.Background()
			}
			skip := providers.UnusedSecretKeys(provName, rc.Config.Providers[provName])
			resolved, rerr := rc.Config.ResolveProvider(ctx, provName, skip...)
			if rerr != nil {
				providerErrCache[provName] = rerr
				return Resolved{}, rerr
			}
			auth = providers.Auth(resolved)
		}
		providerInst, err = bundle.Factory(auth)
		if err != nil {
			providerErrCache[provName] = err
			return Resolved{}, err
		}
		providerCache[provName] = providerInst
	}
	// Checked on the built provider: WebP support can depend on the auth method.
	if err := providers.CheckOutputFormat(effFilename, providerInst.Info()); err != nil {
		return Resolved{}, err
	}

	refs, err := loadReferences(effInputs)
	if err != nil {
		return Resolved{}, err
	}

	req := providers.Request{
		Prompt:     promptText,
		References: refs,
		Options:    providerOpts,
	}
	if ms, ok := providerOpts.(providers.MaskSource); ok {
		if editor, _ := ms.MaskSource(); editor {
			return Resolved{}, errors.New("mask: true opens an interactive editor, which a batch run cannot; paint the mask once with --mask and use mask-file: here")
		}
	}
	if err := providers.ApplyMaskFile(&req, bundle, effInputs); err != nil {
		return Resolved{}, err
	}
	refInputPath := ""
	if len(effInputs) == 1 {
		refInputPath = effInputs[0]
	}
	params := api.Params{
		OutputFolder:     effOutput,
		OutputFilename:   effFilename,
		NumImages:        effCount,
		PreserveFilename: effReplace,
		RefInputPath:     refInputPath,
	}

	// Effective embed: CLI --embed-metadata, overridable per entry. EmbedPNGText
	// no-ops for non-PNG output, so this is safe to set regardless of format.
	effEmbed := rc.CLIOptions.EmbedMetadata
	if common.embedMetadata != nil {
		effEmbed = *common.embedMetadata
	}
	if effEmbed {
		model := requestLabel(providerOpts)
		if model == "" {
			model = providerInst.Info().DefaultModel
		}
		params.Metadata = images.MetadataTags(promptText, model, providerInst.Info().Name, effInputs)
	}

	return Resolved{
		Key:          entry.Key,
		Index:        entry.Index,
		DisplayName:  displayName(entry),
		Provider:     providerInst,
		Bundle:       bundle,
		Request:      req,
		Params:       params,
		ProviderOpts: providerOpts,
	}, nil
}

// recipeCache loads each recipe a batch names once.
type recipeCache struct {
	store  *recipes.Store
	loaded map[string]*recipes.Recipe
	failed map[string]error
}

func newRecipeCache(store *recipes.Store) *recipeCache {
	if store == nil {
		store = recipes.Open()
	}
	return &recipeCache{store: store, loaded: map[string]*recipes.Recipe{}, failed: map[string]error{}}
}

func (c *recipeCache) get(name string) (*recipes.Recipe, error) {
	if r, ok := c.loaded[name]; ok {
		return r, nil
	}
	if err, ok := c.failed[name]; ok {
		return nil, err
	}
	r, err := c.store.Get(name)
	if err != nil {
		c.failed[name] = err
		return nil, err
	}
	c.loaded[name] = r
	return r, nil
}

// typedOnCLI reports the flags the user typed on the batch command.
func typedOnCLI(cmd *cobra.Command) func(string) bool {
	return func(name string) bool {
		if cmd == nil || name == "" {
			return false
		}
		fl := cmd.Flags().Lookup(name)
		return fl != nil && fl.Changed
	}
}

// withRecipe resolves an entry's recipe: key. As on a single run, a recipe
// only fills what nobody set: a flag typed on the command line wins over the
// recipe's value, and the entry's own keys win over both. Setting a key (or
// typing its flag) also drops the recipe's value for the key it excludes
// (filename and replace, mask and mask-file). The recipe's prompt is
// returned for the caller to put before the entry's.
func withRecipe(raw map[string]any, cache *recipeCache, typed func(string) bool) (map[string]any, *recipes.Recipe, error) {
	v, ok := raw["recipe"]
	if !ok {
		return raw, nil, nil
	}
	name, err := asString(v)
	if err != nil {
		return nil, nil, fmt.Errorf("recipe: %w", err)
	}
	recipe, err := cache.get(name)
	if err != nil {
		return nil, nil, err
	}
	if recipe.Command != recipes.Imagine {
		return nil, nil, fmt.Errorf("recipe %s is for imagine %s, which batch files don't run", name, recipe.Command)
	}
	merged := maps.Clone(recipe.Values)
	// --max-parallel caps the whole batch, so it comes from the command,
	// never from one entry's recipe.
	delete(merged, "max-parallel")
	for k := range merged {
		if typed(k) || typed(cli.Excludes(k)) {
			delete(merged, k)
		}
	}
	for k, v := range raw {
		if k == "recipe" {
			continue
		}
		merged[k] = v
		if other := cli.Excludes(k); other != "" {
			if _, own := raw[other]; !own {
				delete(merged, other)
			}
		}
	}
	return merged, recipe, nil
}

// commonOverrides holds entry overrides for common flags. Pointers
// distinguish "key absent" from "key present, value zero".
type commonOverrides struct {
	prompt        []string // one value, or several to concatenate
	separator     *string
	provider      string
	output        *string
	filename      *string
	count         *int
	input         []string
	replace       *bool
	embedMetadata *bool
}

// commonKeys are the entry keys every provider accepts.
var commonKeys = []string{"prompt", "recipe", "separator", "provider", "output", "filename", "count", "input", "replace", "embed-metadata"}

// checkEntryKeys rejects keys neither common nor claimed by the entry's
// provider, listing both sets. "name" gets its own hint: the entry key is
// already the name and the filename stem.
func checkEntryKeys(providerKeys map[string]any, bundle providers.Bundle) error {
	var unknown []string
	for k := range providerKeys {
		if !slices.Contains(bundle.SupportedFlags, k) {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	sort.Strings(unknown)
	if slices.Contains(unknown, "name") {
		return fmt.Errorf("unknown key \"name\": the entry key is the name and the filename stem (image1: -> image1.png); use filename: to pick another file name")
	}
	own := slices.Clone(bundle.SupportedFlags)
	sort.Strings(own)
	return fmt.Errorf("unknown key(s) %v (common: %v; %s: %v)", unknown, commonKeys, bundle.Info.Name, own)
}

// splitEntryRaw walks raw and partitions common-flag keys into c.
// Remaining keys are returned for the provider's ParseOptions.
func splitEntryRaw(raw map[string]any) (c commonOverrides, providerKeys map[string]any, err error) {
	providerKeys = map[string]any{}
	for k, v := range raw {
		switch k {
		case "prompt":
			parts, e := asStringSlice(v)
			if e != nil {
				return c, nil, fmt.Errorf("prompt: %v", e)
			}
			c.prompt = parts
		case "separator":
			s, e := asString(v)
			if e != nil {
				return c, nil, fmt.Errorf("separator: %v", e)
			}
			c.separator = &s
		case "provider":
			s, e := asString(v)
			if e != nil {
				return c, nil, fmt.Errorf("provider: %v", e)
			}
			c.provider = s
		case "output":
			s, e := asString(v)
			if e != nil {
				return c, nil, fmt.Errorf("output: %v", e)
			}
			c.output = &s
		case "filename":
			s, e := asString(v)
			if e != nil {
				return c, nil, fmt.Errorf("filename: %v", e)
			}
			c.filename = &s
		case "count":
			n, e := asInt(v)
			if e != nil {
				return c, nil, fmt.Errorf("count: %v", e)
			}
			c.count = &n
		case "input":
			inputs, e := asStringSlice(v)
			if e != nil {
				return c, nil, fmt.Errorf("input: %v", e)
			}
			c.input = inputs
		case "replace":
			b, e := asBool(v)
			if e != nil {
				return c, nil, fmt.Errorf("replace: %v", e)
			}
			c.replace = &b
		case "embed-metadata":
			b, e := asBool(v)
			if e != nil {
				return c, nil, fmt.Errorf("embed-metadata: %v", e)
			}
			c.embedMetadata = &b
		default:
			providerKeys[k] = v
		}
	}
	return c, providerKeys, nil
}

// crossEntryUnclaimed adapts providers.CheckClaimedSomewhere to the
// batch's per-entry-resolved bundle list. Returns string-formatted
// errors so the caller can append them to its multi-line aggregate.
func crossEntryUnclaimed(explicit map[string]any, resolved []Resolved) []string {
	if len(resolved) == 0 {
		return nil
	}
	bundles := make([]providers.Bundle, 0, len(resolved))
	for _, r := range resolved {
		bundles = append(bundles, r.Bundle)
	}
	errs := providers.CheckClaimedSomewhere(mapKeys(explicit), bundles)
	out := make([]string, 0, len(errs))
	for _, e := range errs {
		out = append(out, e.Error())
	}
	return out
}

// mapKeys returns the keys of a map[string]any in arbitrary order.
// Used as input to providers.Check* helpers, which sort their output
// for stable error messages — so the input order doesn't matter.
func mapKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// detectCollisions simulates ResolveFilename for every (entry, image)
// pair and reports names two entries would both write, before any call.
// Auto-named entries (timestamp-based) are excluded: every image gets a
// unique name. Mirrors the rules in internal/images/naming.go and
// api.saveFiles:
//
//   - Two entries never write the same file. Paths are compared as real
//     paths (a symlinked folder is the folder it points to), ignoring
//     letter case, as the macOS and Windows default filesystems do.
//   - An entry whose model can save several files per output (MultiFile)
//     also owns its stem in every format and its <stem>_part<k> names:
//     a layered SVG writes hero.svg next to hero.png, and further images
//     take hero_part2, ... Other entries only own the file they name.
func detectCollisions(resolved []Resolved) []string {
	type produced struct {
		entry, path string
		multi       bool
	}
	byPath := map[string]produced{} // lower-cased real path -> its entry
	byStem := map[string]produced{} // stem -> an entry that writes it
	var all []produced
	var collisions []string
	clash := func(a, b produced, why string) {
		collisions = append(collisions, fmt.Sprintf("filename collision: entry %s (%s) and entry %s (%s) %s", a.entry, filepath.Base(a.path), b.entry, filepath.Base(b.path), why))
	}
	for _, r := range resolved {
		if r.Params.OutputFilename == "" && !r.Params.PreserveFilename {
			continue // timestamped — every image has a unique name
		}
		multi := multiFile(r)
		for i := 0; i < r.Params.NumImages; i++ {
			name := images.ResolveFilename(images.FilenameParams{
				Custom:       r.Params.OutputFilename,
				Preserve:     r.Params.PreserveFilename,
				RefInputPath: r.Params.RefInputPath,
				Index:        i,
				Total:        r.Params.NumImages,
			})
			p := produced{r.DisplayName, images.RealPath(images.OutputPath(r.Params.OutputFolder, name)), multi}
			if prev, ok := byPath[strings.ToLower(p.path)]; ok {
				collisions = append(collisions, fmt.Sprintf("filename collision: entry %s and entry %s both produce %s", prev.entry, p.entry, p.path))
				continue
			}
			key := stemKey(p.path)
			if prev, ok := byStem[key]; ok && prev.entry != p.entry && (prev.multi || p.multi) {
				clash(prev, p, "share a name; an SVG or extra image from either would overwrite the other")
				continue
			}
			byPath[strings.ToLower(p.path)] = p
			if _, ok := byStem[key]; !ok || multi {
				byStem[key] = p
			}
			all = append(all, p)
		}
	}
	for _, p := range all {
		base, ok := partOf(stemKey(p.path))
		if !ok {
			continue
		}
		if prev, ok := byStem[base]; ok && prev.multi && prev.entry != p.entry {
			collisions = append(collisions, fmt.Sprintf("filename collision: entry %s produces %s, the name entry %s gives its second image file (%s, %s, ...)", p.entry, p.path, prev.entry, filepath.Base(prev.path), filepath.Base(images.PartName(prev.path, 2))))
		}
	}
	sort.Strings(collisions)
	return collisions
}

// multiFile reports whether r's model can save several files per output.
func multiFile(r Resolved) bool {
	m, ok := r.ProviderOpts.(providers.ResolvedModeler)
	if !ok {
		return false
	}
	id := m.ResolvedModel()
	for _, mi := range r.Bundle.Info.Models {
		if mi.ID == id {
			return mi.MultiFile
		}
	}
	return false
}

// stemKey is a path without its extension, lower-cased.
func stemKey(path string) string {
	return strings.ToLower(strings.TrimSuffix(path, filepath.Ext(path)))
}

var partSuffix = regexp.MustCompile(`^(.+)_part[0-9]+$`)

// partOf returns the stem a _part<k> stem belongs to: hero_part2 -> hero.
func partOf(stem string) (string, bool) {
	m := partSuffix.FindStringSubmatch(stem)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// displayName is the entry's identifier in error messages and the
// summary table. Map-form entries use their key; list-form entries have
// no name, so we render the 1-based index. Error messages prepend "entry"
// already, so this returns just the index ("entry 1: ..." not "entry [0]: ...").
func displayName(e Entry) string {
	if e.Key != "" {
		return e.Key
	}
	return fmt.Sprintf("%d", e.Index+1)
}

func loadReferences(inputs []string) ([]images.Reference, error) {
	var refs []images.Reference
	for _, in := range inputs {
		loaded, err := images.Load(in)
		if err != nil {
			return nil, fmt.Errorf("failed to load references: %w", err)
		}
		refs = append(refs, loaded...)
	}
	return refs, nil
}

// --- coercion helpers (entry-level common-flag values) ----------------------

func asString(v any) (string, error) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case string:
		return x, nil
	default:
		return "", fmt.Errorf("must be a string (got %T)", v)
	}
}

func asInt(v any) (int, error) {
	switch x := v.(type) {
	case int:
		return x, nil
	case int64:
		return int(x), nil
	case float64:
		if x != float64(int64(x)) {
			return 0, fmt.Errorf("must be an integer (got %v)", x)
		}
		return int(x), nil
	default:
		return 0, fmt.Errorf("must be an integer (got %T)", v)
	}
}

func asBool(v any) (bool, error) {
	if b, ok := v.(bool); ok {
		return b, nil
	}
	return false, fmt.Errorf("must be true or false (got %T)", v)
}

func asStringSlice(v any) ([]string, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case string:
		return []string{x}, nil
	case []any:
		out := make([]string, len(x))
		for i, item := range x {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("must be a string or a list of strings, item %d is %T", i, item)
			}
			out[i] = s
		}
		return out, nil
	default:
		return nil, fmt.Errorf("must be a string or a list of strings (got %T)", v)
	}
}
