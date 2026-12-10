package recipes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"
)

// The repository's recipes folder on its main branch: the API lists it, and
// each file downloads from the raw host. Download URLs are built from the
// listed names, never taken from the listing.
const (
	indexURL = "https://api.github.com/repos/AhmedAburady/imagine-cli/contents/recipes?ref=main"
	rawBase  = "https://raw.githubusercontent.com/AhmedAburady/imagine-cli/main/recipes/"
)

// downloadOnly are keys a downloaded recipe may not set: where a run reads
// and writes, which provider (and account) it bills, and the browser
// editor. A recipe of the user's own may set them; an official one only
// shapes the image.
var downloadOnly = []string{"output", "filename", "replace", "provider", "mask", "mask-file"}

// maxRecipeSize caps a downloaded recipe; real ones are a few KB.
const maxRecipeSize = 256 << 10

var errNotFound = errors.New("not found")

// Outcome is what update did with one official recipe.
type Outcome string

const (
	Added     Outcome = "added"
	Updated   Outcome = "updated"
	Unchanged Outcome = "unchanged"
	KeptEdit  Outcome = "kept your edits"
	KeptOwn   Outcome = "kept your own recipe of this name"
	Invalid   Outcome = "skipped"
)

// UpdateResult is one recipe's outcome.
type UpdateResult struct {
	Name    string
	Outcome Outcome
	Err     error // why an Invalid recipe was skipped
}

// Updater downloads the official recipes.
type Updater struct {
	Client   *http.Client
	IndexURL string
	RawBase  string // each recipe downloads from RawBase + name.yaml
	// Validate checks a downloaded recipe against its command's flags; a
	// recipe it rejects is skipped. nil checks only the recipe's format.
	Validate Validator
}

// NewUpdater is an Updater for the repository's main branch.
func NewUpdater(validate Validator) *Updater {
	return &Updater{
		Client:   &http.Client{Timeout: 30 * time.Second, CheckRedirect: sameOrigin},
		IndexURL: indexURL,
		RawBase:  rawBase,
		Validate: validate,
	}
}

// sameOrigin refuses redirects to another host or from https to http.
func sameOrigin(req *http.Request, via []*http.Request) error {
	first := via[0].URL
	if req.URL.Host != first.Host || (first.Scheme == "https" && req.URL.Scheme != "https") {
		return fmt.Errorf("refusing a redirect from %s to %s", first.Host, req.URL.Redacted())
	}
	if len(via) >= 10 {
		return errors.New("too many redirects")
	}
	return nil
}

type indexEntry struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Update downloads every official recipe into s's folder, leaving alone
// the files the user edited or wrote. A recipe this binary cannot run (one
// using a flag from a newer imagine, say) is skipped, not written.
func (u *Updater) Update(ctx context.Context, s *Store) ([]UpdateResult, error) {
	if s.Dir == "" {
		return nil, errNoDir
	}
	var index []indexEntry
	if err := u.getJSON(ctx, u.IndexURL, &index); errors.Is(err, errNotFound) {
		return nil, errors.New("the repository has no official recipes to download yet")
	} else if err != nil {
		return nil, fmt.Errorf("list the official recipes: %w", err)
	}
	manifest, err := s.readManifest()
	if err != nil {
		return nil, err
	}
	var results []UpdateResult
	for _, e := range index {
		name, ok := strings.CutSuffix(e.Name, ext)
		if e.Type != "file" || !ok || checkName(name) != nil {
			continue
		}
		data, err := u.get(ctx, u.RawBase+name+ext)
		if err != nil {
			return results, fmt.Errorf("download %s: %w", e.Name, err)
		}
		if err := u.check(name, data); err != nil {
			results = append(results, UpdateResult{Name: name, Outcome: Invalid, Err: err})
			continue
		}
		outcome, err := s.update(name, data, manifest[name])
		if err != nil {
			return results, err
		}
		results = append(results, UpdateResult{Name: name, Outcome: outcome})
	}
	return results, nil
}

// check refuses a downloaded recipe this binary can't run, or one that sets
// a key only the user's own recipes may.
func (u *Updater) check(name string, data []byte) error {
	r, err := parse(name, data)
	if err != nil {
		return err
	}
	for _, k := range downloadOnly {
		if _, ok := r.Values[k]; ok {
			return fmt.Errorf("recipe %s: an official recipe cannot set %s", name, k)
		}
	}
	if u.Validate != nil {
		return u.Validate(r)
	}
	return nil
}

// update writes an official recipe unless the user's file would be lost.
func (s *Store) update(name string, data []byte, recorded string) (Outcome, error) {
	current, err := os.ReadFile(s.path(name))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Added, s.writeOfficial(name, data)
	case err != nil:
		return "", err
	}
	switch classify(current, recorded) {
	case Custom:
		return KeptOwn, nil
	case Edited:
		return KeptEdit, nil
	}
	if string(current) == string(data) {
		return Unchanged, nil
	}
	return Updated, s.writeOfficial(name, data)
}

func (u *Updater) getJSON(ctx context.Context, url string, v any) error {
	data, err := u.get(ctx, url)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func (u *Updater) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "imagine-cli")
	res, err := u.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%s: %w", url, errNotFound)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxRecipeSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxRecipeSize {
		return nil, fmt.Errorf("%s: larger than %d KB", url, maxRecipeSize>>10)
	}
	return data, nil
}
