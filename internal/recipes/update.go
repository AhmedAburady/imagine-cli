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

// IndexURL lists the repository's recipes folder on its main branch.
const IndexURL = "https://api.github.com/repos/AhmedAburady/imagine-cli/contents/recipes?ref=main"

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
}

// NewUpdater is an Updater for the repository's main branch.
func NewUpdater() *Updater {
	return &Updater{Client: &http.Client{Timeout: 30 * time.Second}, IndexURL: IndexURL}
}

type indexEntry struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	DownloadURL string `json:"download_url"`
}

// Update downloads every official recipe into s's folder, leaving alone
// the files the user edited or wrote. A recipe this binary cannot read
// (one using a key from a newer imagine, say) is skipped, not written.
func (u *Updater) Update(ctx context.Context, s *Store) ([]UpdateResult, error) {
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
		name, ok := strings.CutSuffix(e.Name, Ext)
		if e.Type != "file" || !ok || CheckName(name) != nil || e.DownloadURL == "" {
			continue
		}
		data, err := u.get(ctx, e.DownloadURL)
		if err != nil {
			return results, fmt.Errorf("download %s: %w", e.Name, err)
		}
		if _, err := Parse(name, data); err != nil {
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

// update writes an official recipe unless the user's file would be lost.
func (s *Store) update(name string, data []byte, recorded string) (Outcome, error) {
	current, err := os.ReadFile(s.Path(name))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if err := os.MkdirAll(s.Dir, 0o755); err != nil {
			return "", err
		}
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
