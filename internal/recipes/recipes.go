// Package recipes resolves imagine's recipes. A recipe is a saved set of the
// flags a command takes: a prompt, model, size, thinking level, provider,
// output folder, anything but the input it is applied to. --recipe starts a
// run from one, on imagine, upscale or describe, and so does a batch entry's
// recipe: key.
//
// Recipes come from two places: the official ones embedded in the binary
// (the repository's recipes/ folder), and the files in the user's recipes
// folder (~/.config/imagine/recipes), which win by name. That folder holds
// three kinds of file: official recipes that `update` downloaded or `edit`
// copied out unchanged, those same files once the user changed them, and
// the user's own. A manifest of the content hash each official file was
// written with tells them apart, so `update` refreshes only the files the
// user has not touched.
package recipes

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/AhmedAburady/imagine-cli/config"
	official "github.com/AhmedAburady/imagine-cli/recipes"
)

// Ext is a recipe file's extension.
const Ext = ".yaml"

// manifestName is the file, in the recipes folder, recording the hash each
// official recipe was written with.
const manifestName = ".official.json"

// The commands a recipe can be for. Imagine (generate and edit) is the
// default.
const (
	Imagine  = "imagine"
	Upscale  = "upscale"
	Describe = "describe"
)

// Commands lists them.
var Commands = []string{Imagine, Upscale, Describe}

// Source says where the recipe in use comes from.
type Source string

const (
	BuiltIn  Source = "built-in" // embedded in the binary; no file
	Official Source = "official" // a file as update or edit wrote it
	Edited   Source = "edited"   // an official file the user changed
	Custom   Source = "custom"   // the user's own recipe
)

// Recipe is one parsed recipe.
type Recipe struct {
	Name          string
	Description   string
	Command       string // Imagine, Upscale or Describe
	RequiresInput bool
	// Prompt is the recipe's prompt, if any. On imagine it goes before the
	// -p parts; on describe it is the --prompt instruction.
	Prompt string
	// Values are the recipe's other keys: flag long name to scalar value,
	// as a batch entry gives them.
	Values map[string]any

	Source Source
	Path   string // the file in use; "" for a built-in
	Raw    []byte // the YAML as written
}

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// CheckName rejects names that are not a plain file stem.
func CheckName(name string) error {
	if !nameRE.MatchString(name) {
		return fmt.Errorf("invalid recipe name %q: use lowercase letters, digits, - and _", name)
	}
	return nil
}

// Parse reads a recipe file's contents.
func Parse(name string, data []byte) (*Recipe, error) {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("recipe %s: %w", name, err)
	}
	r := &Recipe{Name: name, Command: Imagine, Values: map[string]any{}}
	for k, v := range raw {
		switch k {
		case "description", "command", "prompt":
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("recipe %s: %s must be text", name, k)
			}
			s = strings.TrimSpace(s)
			switch k {
			case "description":
				r.Description = s
			case "command":
				r.Command = s
			case "prompt":
				r.Prompt = s
			}
		case "requires-input":
			b, ok := v.(bool)
			if !ok {
				return nil, fmt.Errorf("recipe %s: requires-input must be true or false", name)
			}
			r.RequiresInput = b
		case "input":
			return nil, fmt.Errorf("recipe %s: input cannot be set in a recipe; pass -i when you run it", name)
		case "recipe":
			return nil, fmt.Errorf("recipe %s: a recipe cannot start from another recipe", name)
		default:
			switch v.(type) {
			case string, bool, int, float64:
				r.Values[k] = v
			default:
				return nil, fmt.Errorf("recipe %s: %s must be a single value", name, k)
			}
		}
	}
	if !slices.Contains(Commands, r.Command) {
		return nil, fmt.Errorf("recipe %s: command must be one of %s, not %q", name, strings.Join(Commands, ", "), r.Command)
	}
	if r.Prompt != "" && r.Command == Upscale {
		return nil, fmt.Errorf("recipe %s: upscale takes no prompt", name)
	}
	return r, nil
}

// Store is the user's recipes folder over the official recipes.
type Store struct {
	Dir      string // the user's recipes folder
	Official fs.FS  // the embedded official recipes
}

// Open is the store in the user's config folder.
func Open() *Store {
	return &Store{Dir: filepath.Join(config.DefaultConfigDir(), "recipes"), Official: official.FS}
}

// Path is where name's file lives in the user's folder.
func (s *Store) Path(name string) string { return filepath.Join(s.Dir, name+Ext) }

// Get loads the recipe name: the user's file if there is one, else the
// built-in.
func (s *Store) Get(name string) (*Recipe, error) {
	if err := CheckName(name); err != nil {
		return nil, err
	}
	manifest, err := s.readManifest()
	if err != nil {
		return nil, err
	}
	return s.get(name, manifest)
}

func (s *Store) get(name string, manifest map[string]string) (*Recipe, error) {
	path := s.Path(name)
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		r, err := Parse(name, data)
		if err != nil {
			return nil, fmt.Errorf("%w (in %s)", err, path)
		}
		r.Path, r.Raw = path, data
		r.Source = classify(data, manifest[name])
		return r, nil
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	data, err = fs.ReadFile(s.Official, name+Ext)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no recipe %q (see imagine recipe list)", name)
	}
	if err != nil {
		return nil, err
	}
	r, err := Parse(name, data)
	if err != nil {
		return nil, err
	}
	r.Source, r.Raw = BuiltIn, data
	return r, nil
}

// classify tells an official file from one the user changed or wrote.
func classify(data []byte, recorded string) Source {
	switch {
	case recorded == "":
		return Custom
	case recorded == hash(data):
		return Official
	default:
		return Edited
	}
}

// Listed is one row of List: a recipe, or the error reading it.
type Listed struct {
	Name   string
	Recipe *Recipe // nil when Err is set
	Err    error
}

// List is every recipe, built-in and in the user's folder, by name.
func (s *Store) List() ([]Listed, error) {
	manifest, err := s.readManifest()
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	builtIn, err := fs.Glob(s.Official, "*"+Ext)
	if err != nil {
		return nil, err
	}
	for _, f := range builtIn {
		names[strings.TrimSuffix(f, Ext)] = true
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), Ext)
		if ok && !e.IsDir() && CheckName(name) == nil {
			names[name] = true
		}
	}
	out := make([]Listed, 0, len(names))
	for _, name := range slices.Sorted(maps.Keys(names)) {
		r, err := s.get(name, manifest)
		out = append(out, Listed{Name: name, Recipe: r, Err: err})
	}
	return out, nil
}

// Names lists the recipes for command ("" for all), for shell completion.
func (s *Store) Names(command string) []string {
	listed, err := s.List()
	if err != nil {
		return nil
	}
	var names []string
	for _, l := range listed {
		if l.Err == nil && (command == "" || l.Recipe.Command == command) {
			names = append(names, l.Name)
		}
	}
	return names
}

// starter is a new recipe's first draft.
const starter = `description: What this recipe makes
# command: imagine        # or upscale, describe
# requires-input: true   # uncomment when the recipe edits an -i image
# model: nb3
# size: 2K
# thinking: high
prompt: |
  Describe the image to make.
`

// Prepare makes sure name has a file to edit and returns its path: the
// built-in copied out (recorded as official, so an unchanged copy still
// takes updates), or a starter for a new name.
func (s *Store) Prepare(name string) (string, error) {
	if err := CheckName(name); err != nil {
		return "", err
	}
	path := s.Path(name)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return "", err
	}
	data, err := fs.ReadFile(s.Official, name+Ext)
	switch {
	case err == nil:
		if err := s.writeOfficial(name, data); err != nil {
			return "", err
		}
	case errors.Is(err, fs.ErrNotExist):
		if err := os.WriteFile(path, []byte(starter), 0o644); err != nil {
			return "", err
		}
	default:
		return "", err
	}
	return path, nil
}

// Reset removes the user's copy of an official recipe and returns the
// built-in now in use, or nil for a recipe only update delivers, which the
// next update brings back. It refuses the user's own recipes.
func (s *Store) Reset(name string) (*Recipe, error) {
	if err := CheckName(name); err != nil {
		return nil, err
	}
	manifest, err := s.readManifest()
	if err != nil {
		return nil, err
	}
	_, statErr := fs.Stat(s.Official, name+Ext)
	builtIn := statErr == nil
	_, recorded := manifest[name]
	if !builtIn && !recorded {
		if _, err := os.Stat(s.Path(name)); err == nil {
			return nil, fmt.Errorf("%s is your own recipe, not an official one; delete %s to remove it", name, s.Path(name))
		}
		return nil, fmt.Errorf("no recipe %q (see imagine recipe list)", name)
	}
	if err := os.Remove(s.Path(name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	delete(manifest, name)
	if err := s.writeManifest(manifest); err != nil {
		return nil, err
	}
	if !builtIn {
		return nil, nil // only update delivers it: the next update brings it back
	}
	return s.get(name, manifest)
}

// writeOfficial writes an official recipe's file and records its hash.
func (s *Store) writeOfficial(name string, data []byte) error {
	if err := writeFile(s.Path(name), data); err != nil {
		return err
	}
	manifest, err := s.readManifest()
	if err != nil {
		return err
	}
	manifest[name] = hash(data)
	return s.writeManifest(manifest)
}

func (s *Store) readManifest() (map[string]string, error) {
	m := map[string]string{}
	data, err := os.ReadFile(filepath.Join(s.Dir, manifestName))
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Join(s.Dir, manifestName), err)
	}
	return m, nil
}

func (s *Store) writeManifest(m map[string]string) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil { // map keys encode sorted
		return err
	}
	return writeFile(filepath.Join(s.Dir, manifestName), b.Bytes())
}

// writeFile replaces path through a temporary file beside it.
func writeFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
