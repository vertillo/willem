package reset_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"willem/internal/jobs"
	"willem/internal/library"
	"willem/internal/reset"
	"willem/internal/store"
)

func TestResetCleanupRecovery(t *testing.T) {
	root := t.TempDir()
	stateDir, audioDir := filepath.Join(root, "state"), filepath.Join(root, "audio")
	for _, dir := range []string{stateDir, audioDir, filepath.Join(stateDir, "undo")} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	audio := filepath.Join(audioDir, "track.flac")
	sentinel := filepath.Join(stateDir, "keep")
	for _, path := range []string{audio, sentinel, filepath.Join(stateDir, "undo", "snapshot")} {
		if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(audioDir, filepath.Join(stateDir, "covers")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(stateDir, "willem.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var scans atomic.Int32
	makeScanner := func(db *store.Store) *jobs.Manager {
		return jobs.New(t.Context(), db, func(_ context.Context, root string, markRunning func() error) error {
			scans.Add(1)
			if root != "" {
				t.Errorf("reset scanned only %q", root)
			}
			return markRunning()
		})
	}
	first, err := reset.New(t.Context(), db, makeScanner(db), make(chan struct{}, 1), func() error { return errors.New("cleanup blocked") })
	if err != nil {
		t.Fatal(err)
	}
	started, created, err := first.Begin(t.Context(), 0)
	if err != nil || !created {
		t.Fatalf("reset=%+v created=%v err=%v", started, created, err)
	}
	if err := first.Resume(t.Context()); err != nil {
		t.Fatal(err)
	}
	first.Wait()
	current, err := first.State(t.Context())
	if err != nil || current.Phase != library.ResetCleanupFailed || scans.Load() != 0 {
		t.Fatalf("after failure=%+v scans=%d err=%v", current, scans.Load(), err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	scanner := makeScanner(db)
	reopened, err := reset.New(t.Context(), db, scanner, make(chan struct{}, 1), func() error { return reset.CleanArtifacts(stateDir, false) })
	if err != nil {
		t.Fatal(err)
	}
	if handled, err := reopened.Recover(t.Context()); err != nil || !handled {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	reopened.Wait()
	scanner.Wait()
	current, err = reopened.State(t.Context())
	if err != nil || current.Phase != library.ResetComplete || current.Generation != started.Generation || current.ScanJobID != started.ScanJobID || scans.Load() != 1 {
		t.Fatalf("recovered=%+v scans=%d err=%v", current, scans.Load(), err)
	}
	for _, path := range []string{audio, sentinel} {
		if data, err := os.ReadFile(path); err != nil || string(data) != "original" {
			t.Fatalf("preserved path %s: %s %v", path, data, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(stateDir, "covers")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cleanup left cover entry: %v", err)
	}
}
