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

// ext is a recipe file's extension.
const ext = ".yaml"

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

// checkName rejects names that are not a plain file stem.
func checkName(name string) error {
	if !nameRE.MatchString(name) {
		return fmt.Errorf("invalid recipe name %q: use lowercase letters, digits, - and _", name)
	}
	return nil
}

// parse reads a recipe file's contents. It checks the recipe's own keys;
// whether the others are flags of its command is for the caller to check
// (see Validator), since only the commands know their flags.
func parse(name string, data []byte) (*Recipe, error) {
	// Recipes are printed (list, show, update) and may come from the
	// network: no escape sequences that would drive the terminal.
	if i := slices.IndexFunc([]rune(string(data)), isControl); i >= 0 {
		return nil, fmt.Errorf("recipe %s: contains a control character (%U); recipes are plain text", name, []rune(string(data))[i])
	}
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("recipe %s: %w", name, err)
	}
	r := &Recipe{Name: name, Command: Imagine, Values: map[string]any{}}
	for k, v := range raw {
		// YAML escapes ("\e") decode to control characters too.
		if text, ok := v.(string); strings.ContainsFunc(k, isControl) || ok && strings.ContainsFunc(text, isControl) {
			return nil, fmt.Errorf("recipe %s: %q contains a control character; recipes are plain text", name, k)
		}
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
		case "help", "version":
			return nil, fmt.Errorf("recipe %s: %s is not a setting", name, k)
		default:
			switch v.(type) {
			case string, bool, int:
				r.Values[k] = v
			default:
				return nil, fmt.Errorf("recipe %s: %q must be text, a whole number, or true or false", name, k)
			}
		}
	}
	switch r.Command {
	case Imagine, Upscale, Describe:
	default:
		return nil, fmt.Errorf("recipe %s: command must be %s, %s or %s, not %q", name, Imagine, Upscale, Describe, r.Command)
	}
	if r.Prompt != "" && r.Command == Upscale {
		return nil, fmt.Errorf("recipe %s: upscale takes no prompt", name)
	}
	return r, nil
}

// Validator checks a parsed recipe against its command's flags.
type Validator func(*Recipe) error

// Store is the user's recipes folder over the official recipes.
type Store struct {
	Dir      string // the user's recipes folder; "" when there is no config folder
	Official fs.FS  // the embedded official recipes
}

// Open is the store in the user's config folder. Without a home folder to
// find it in, only the built-in recipes are read, and writes fail.
func Open() *Store {
	s := &Store{Official: official.FS}
	if dir := config.DefaultConfigDir(); dir != "" {
		s.Dir = filepath.Join(dir, "recipes")
	}
	return s
}

// errNoDir is a write with no user folder to write to.
var errNoDir = errors.New("cannot find your config folder to keep recipes in (set HOME, or AppData on Windows)")

// path is where name's file lives in the user's folder.
func (s *Store) path(name string) string { return filepath.Join(s.Dir, name+ext) }

// Path is where the user's file for name lives, for messages.
func (s *Store) Path(name string) string { return s.path(name) }

// mkdir creates the user's folder, private to the user.
func (s *Store) mkdir() error {
	if s.Dir == "" {
		return errNoDir
	}
	return os.MkdirAll(s.Dir, 0o700)
}

// Get loads the recipe name: the user's file if there is one, else the
// built-in.
func (s *Store) Get(name string) (*Recipe, error) {
	if err := checkName(name); err != nil {
		return nil, err
	}
	manifest, err := s.readManifest()
	if err != nil {
		return nil, err
	}
	return s.get(name, manifest)
}

func (s *Store) get(name string, manifest map[string]string) (*Recipe, error) {
	var path string
	var data []byte
	err := fs.ErrNotExist // no user folder: only the built-ins
	if s.Dir != "" {
		path = s.path(name)
		data, err = os.ReadFile(path)
	}
	switch {
	case err == nil:
		r, err := parse(name, data)
		if err != nil {
			return nil, fmt.Errorf("%w (in %s)", err, path)
		}
		r.Path, r.Raw = path, data
		r.Source = classify(data, manifest[name])
		return r, nil
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	data, err = fs.ReadFile(s.Official, name+ext)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no recipe %q (see imagine recipe list)", name)
	}
	if err != nil {
		return nil, err
	}
	r, err := parse(name, data)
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
	builtIn, err := fs.Glob(s.Official, "*"+ext)
	if err != nil {
		return nil, err
	}
	for _, f := range builtIn {
		names[strings.TrimSuffix(f, ext)] = true
	}
	var entries []os.DirEntry
	if s.Dir != "" {
		entries, err = os.ReadDir(s.Dir)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ext)
		if ok && !e.IsDir() && checkName(name) == nil {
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
	if err := checkName(name); err != nil {
		return "", err
	}
	path := s.path(name)
	err := s.locked(func(manifest map[string]string) error {
		if _, err := os.Stat(path); err == nil {
			return nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		data, err := fs.ReadFile(s.Official, name+ext)
		switch {
		case err == nil:
			return s.writeOfficial(name, data, manifest)
		case errors.Is(err, fs.ErrNotExist):
			return writeFile(path, []byte(starter))
		default:
			return err
		}
	})
	if err != nil {
		return "", err
	}
	return path, nil
}

// Draft prepares name for editing (see Prepare) and copies it to a draft
// file beside it, for the editor: the recipe itself is only written by
// Save, under the store's lock, so an update running while the editor is
// open can't overwrite what the user saves. It returns the draft's path
// and the recipe's contents as they were.
func (s *Store) Draft(name string) (draft string, original []byte, err error) {
	path, err := s.Prepare(name)
	if err != nil {
		return "", nil, err
	}
	original, err = os.ReadFile(path)
	if err != nil {
		return "", nil, err
	}
	// A leading dot keeps it out of List; .yaml keeps the editor's syntax.
	f, err := os.CreateTemp(s.Dir, "."+name+"-edit-*"+ext)
	if err != nil {
		return "", nil, err
	}
	if _, err := f.Write(original); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", nil, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(f.Name())
		return "", nil, err
	}
	return f.Name(), original, nil
}

// Save writes data as the recipe name, under the store's lock. Its source
// follows from its contents: official while it matches what update or
// edit last wrote, edited once it doesn't.
func (s *Store) Save(name string, data []byte) error {
	if err := checkName(name); err != nil {
		return err
	}
	return s.locked(func(map[string]string) error {
		return writeFile(s.path(name), data)
	})
}

// DropIfBuiltIn removes the user's copy of name while it is still exactly
// the built-in, as edit leaves it when nothing was changed, so the built-in
// of a later imagine isn't hidden behind it. It reports whether it did.
func (s *Store) DropIfBuiltIn(name string) (bool, error) {
	if s.Dir == "" || checkName(name) != nil {
		return false, nil
	}
	builtIn, err := fs.ReadFile(s.Official, name+ext)
	if err != nil {
		return false, nil // not a built-in
	}
	dropped := false
	err = s.locked(func(manifest map[string]string) error {
		data, err := os.ReadFile(s.path(name))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || !bytes.Equal(data, builtIn) {
			return err
		}
		if err := os.Remove(s.path(name)); err != nil {
			return err
		}
		delete(manifest, name)
		dropped = true
		return nil
	})
	return dropped, err
}

// Reset removes the user's copy of an official recipe and returns the
// built-in now in use, or nil for a recipe only update delivers, which the
// next update brings back. It refuses the user's own recipes.
func (s *Store) Reset(name string) (*Recipe, error) {
	if err := checkName(name); err != nil {
		return nil, err
	}
	if s.Dir == "" {
		return nil, errNoDir
	}
	_, statErr := fs.Stat(s.Official, name+ext)
	builtIn := statErr == nil
	err := s.locked(func(manifest map[string]string) error {
		if _, recorded := manifest[name]; !builtIn && !recorded {
			if _, err := os.Stat(s.path(name)); err == nil {
				return fmt.Errorf("recipe %s is your own, not an official one; delete %s to remove it", name, s.path(name))
			}
			return fmt.Errorf("no recipe %q (see imagine recipe list)", name)
		}
		if err := os.Remove(s.path(name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		delete(manifest, name)
		return nil
	})
	if err != nil || !builtIn {
		return nil, err // only update delivers it: the next update brings it back
	}
	return s.Get(name)
}

// writeOfficial writes an official recipe's file and records its hash in
// manifest. Call it inside locked, which saves the manifest.
func (s *Store) writeOfficial(name string, data []byte, manifest map[string]string) error {
	if err := writeFile(s.path(name), data); err != nil {
		return err
	}
	manifest[name] = hash(data)
	return nil
}

func (s *Store) readManifest() (map[string]string, error) {
	m := map[string]string{}
	if s.Dir == "" {
		return m, nil
	}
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
	if m == nil { // the file held null
		m = map[string]string{}
	}
	return m, nil
}

func (s *Store) writeManifest(m map[string]string) error {
	if err := s.mkdir(); err != nil {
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

// writeFile replaces path through a temporary file beside it, readable by
// the user alone: recipes can hold private prompts.
func writeFile(path string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if err = tmp.Chmod(0o600); err != nil {
		return err
	}
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// isControl reports characters that would drive a terminal: C0 and C1
// controls and DEL, except tab and line breaks.
func isControl(r rune) bool {
	switch r {
	case '\t', '\n', '\r':
		return false
	}
	return r < 0x20 || (r >= 0x7f && r <= 0x9f)
}

func hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
