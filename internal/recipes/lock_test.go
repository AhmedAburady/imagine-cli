package recipes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Concurrent changes each see the last one's manifest: none is lost.
func TestLocked_ConcurrentUpdatesKeepEveryEntry(t *testing.T) {
	s := testStore(t)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if _, err := s.update(fmt.Sprintf("r%d", i), []byte("prompt: x\n")); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	manifest, err := s.readManifest()
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest) != 20 {
		t.Errorf("manifest has %d entries, want 20", len(manifest))
	}
	if _, err := os.Stat(filepath.Join(s.Dir, lockName)); !os.IsNotExist(err) {
		t.Error("the lock was left behind")
	}
}

func TestLock_HeldAndStale(t *testing.T) {
	s := testStore(t)
	if err := s.mkdir(); err != nil {
		t.Fatal(err)
	}
	wait := lockWait
	lockWait = 100 * time.Millisecond
	t.Cleanup(func() { lockWait = wait })

	path := filepath.Join(s.Dir, lockName)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Prepare("depth"); err == nil || !strings.Contains(err.Error(), "another imagine") {
		t.Errorf("held lock: %v", err)
	}

	old := time.Now().Add(-2 * lockStale)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Prepare("depth"); err != nil {
		t.Errorf("a stale lock should be taken over: %v", err)
	}
}

// An update that lands while the editor is open can't erase the save: the
// editor writes a draft, and Save puts it in place under the lock.
func TestDraft_UpdateWhileEditing(t *testing.T) {
	s := testStore(t)
	draft, original, err := s.Draft("depth")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(draft), ".depth-edit-") || string(original) != depthYAML {
		t.Fatalf("draft %s, original %q", draft, original)
	}
	if listed, err := s.List(); err != nil || len(listed) != 1 {
		t.Errorf("the draft shows in the list: %+v %v", listed, err)
	}

	// update replaces the untouched copy while the user is editing.
	if outcome, err := s.update("depth", []byte(depthYAML+"size: 2K\n")); err != nil || outcome != Updated {
		t.Fatalf("update: %s %v", outcome, err)
	}
	// The user saves; the draft goes in place.
	mustWrite(t, draft, depthYAML+"size: 4K\n")
	edited, err := os.ReadFile(draft)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save("depth", edited); err != nil {
		t.Fatal(err)
	}
	if r := mustGet(t, s, "depth"); r.Values["size"] != "4K" || r.Source != Edited {
		t.Errorf("after save: %+v", r)
	}
}
