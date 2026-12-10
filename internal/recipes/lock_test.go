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
