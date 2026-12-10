package recipes

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// lockName is the file, in the recipes folder, held while one imagine
// changes the folder: concurrent update, edit, reset or copy-out would
// otherwise lose each other's manifest entries, or overwrite a file one
// of them just classified.
const lockName = ".lock"

var (
	lockWait  = 10 * time.Second // how long to wait for another imagine
	lockStale = 2 * time.Minute  // a lock this old was left by a crash
)

// locked runs change with the store's lock held and its manifest freshly
// read, then saves the manifest change made to it. Every change to the
// folder goes through here, so its checks and writes see one state.
func (s *Store) locked(change func(manifest map[string]string) error) error {
	if err := s.mkdir(); err != nil {
		return err
	}
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	manifest, err := s.readManifest()
	if err != nil {
		return err
	}
	if err := change(manifest); err != nil {
		return err
	}
	return s.writeManifest(manifest)
}

// lock creates the lock file, waiting while another imagine holds it. A
// lock older than lockStale is taken over: its holder crashed.
func (s *Store) lock() (unlock func(), err error) {
	path := filepath.Join(s.Dir, lockName)
	deadline := time.Now().Add(lockWait)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) > lockStale {
			_ = os.Remove(path)
			continue
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("another imagine is changing your recipes; try again (if none is running, delete %s)", path)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
