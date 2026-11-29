package library_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"willem/internal/audio"
	"willem/internal/library"
	"willem/internal/store"
)

func testLibrary(t *testing.T) (library.Roots, *store.Store) {
	t.Helper()
	parent := t.TempDir()
	roots := library.Roots{Inbox: filepath.Join(parent, "inbox"), Library: filepath.Join(parent, "library"), Data: filepath.Join(parent, "data")}
	for _, dir := range []string{roots.Inbox, roots.Library, roots.Data} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	db, err := store.Open(filepath.Join(roots.Data, "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return roots, db
}

func writeWave(t *testing.T, path string, samples uint32) {
	t.Helper()
	var file bytes.Buffer
	put := func(n any) {
		if err := binary.Write(&file, binary.LittleEndian, n); err != nil {
			t.Fatal(err)
		}
	}
	file.WriteString("RIFF")
	put(uint32(36 + 2*samples))
	file.WriteString("WAVEfmt ")
	put(uint32(16))
	put(uint16(1))
	put(uint16(1))
	put(uint32(8000))
	put(uint32(16000))
	put(uint16(2))
	put(uint16(16))
	file.WriteString("data")
	put(uint32(2 * samples))
	file.Write(make([]byte, 2*samples))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, file.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRoots(t *testing.T) {
	roots, _ := testLibrary(t)
	if err := library.ValidateRoots(roots); err != nil {
		t.Fatal(err)
	}
	roots.Library = filepath.Join(roots.Inbox, "library")
	if err := os.Mkdir(roots.Library, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := library.ValidateRoots(roots); err == nil {
		t.Fatal("accepted overlapping roots")
	}
}

func TestScanSkipsSymlinks(t *testing.T) {
	roots, db := testLibrary(t)
	path := filepath.Join(t.TempDir(), "outside.wav")
	writeWave(t, path, 800)
	if err := os.Symlink(path, filepath.Join(roots.Inbox, "outside.wav")); err != nil {
		t.Fatal(err)
	}
	writeWave(t, filepath.Join(roots.Inbox, "album", "inside.wav"), 800)
	writeWave(t, filepath.Join(roots.Library, "archive", "outside-root-level.wav"), 800)
	writeWave(t, filepath.Join(roots.Library, "final.wav"), 800)
	if err := library.Scan(t.Context(), roots, db, audio.Probe); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		root, path string
		exists     bool
	}{
		{"inbox", "outside.wav", false},
		{"inbox", "album/inside.wav", true},
		{"library", "archive/outside-root-level.wav", false},
		{"library", "final.wav", true},
	} {
		track, found, err := db.TrackByPath(t.Context(), item.root, item.path)
		if err != nil || found != item.exists {
			t.Fatalf("%s/%s found=%v err=%v", item.root, item.path, found, err)
		}
		if found && (track.Format != "WAV" || track.DurationMS != 100 || !track.Writable) {
			t.Fatalf("wrong metadata for %s: %+v", item.path, track)
		}
	}
}

func TestScanIsIncremental(t *testing.T) {
	roots, db := testLibrary(t)
	path := filepath.Join(roots.Inbox, "track.wav")
	writeWave(t, path, 800)
	read := 0
	probe := func(ctx context.Context, file *os.File) (audio.Metadata, error) {
		read++
		return audio.Probe(ctx, file)
	}
	for range 2 {
		if err := library.Scan(t.Context(), roots, db, probe); err != nil {
			t.Fatal(err)
		}
	}
	before, found, err := db.TrackByPath(t.Context(), "inbox", "track.wav")
	if err != nil || !found || read != 1 || before.Revision != 1 {
		t.Fatalf("unchanged file indexed again: %+v found=%v reads=%d err=%v", before, found, read, err)
	}
	writeWave(t, path, 1600)
	if err := library.Scan(t.Context(), roots, db, probe); err != nil {
		t.Fatal(err)
	}
	after, found, err := db.TrackByPath(t.Context(), "inbox", "track.wav")
	if err != nil || !found || read != 2 || after.Revision != 2 || after.ID != before.ID || after.DurationMS != 200 {
		t.Fatalf("updated track inconsistent: %+v found=%v reads=%d err=%v", after, found, read, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := library.Scan(t.Context(), roots, db, probe); err != nil {
		t.Fatal(err)
	}
	if _, found, err := db.TrackByPath(t.Context(), "inbox", "track.wav"); err != nil || found {
		t.Fatalf("removed track remains: found=%v err=%v", found, err)
	}
}

func TestScanEnablesWAVWritingWithoutInvalidatingDrafts(t *testing.T) {
	roots, db := testLibrary(t)
	writeWave(t, filepath.Join(roots.Inbox, "existing.wav"), 800)
	legacyProbe := func(ctx context.Context, file *os.File) (audio.Metadata, error) {
		metadata, err := audio.Probe(ctx, file)
		metadata.Writable = false
		return metadata, err
	}
	if err := library.Scan(t.Context(), roots, db, legacyProbe); err != nil {
		t.Fatal(err)
	}
	before, found, err := db.TrackByPath(t.Context(), "inbox", "existing.wav")
	if err != nil || !found || before.Writable {
		t.Fatalf("unexpected pre-upgrade track: %+v %v", before, err)
	}
	if err := library.Scan(t.Context(), roots, db, audio.Probe); err != nil {
		t.Fatal(err)
	}
	after, found, err := db.TrackByPath(t.Context(), "inbox", "existing.wav")
	if err != nil || !found || !after.Writable || after.ID != before.ID || after.Revision != before.Revision {
		t.Fatalf("capability change invalidated the existing track: %+v %v", after, err)
	}
}

func TestInterruptedScanKeepsExistingIndex(t *testing.T) {
	roots, db := testLibrary(t)
	original := filepath.Join(roots.Inbox, "initial.wav")
	writeWave(t, original, 800)
	if err := library.Scan(t.Context(), roots, db, audio.Probe); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(original); err != nil {
		t.Fatal(err)
	}
	writeWave(t, filepath.Join(roots.Inbox, "new.wav"), 800)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	probe := func(ctx context.Context, file *os.File) (audio.Metadata, error) {
		result, err := audio.Probe(ctx, file)
		cancel()
		return result, err
	}
	if err := library.Scan(ctx, roots, db, probe); !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation, got %v", err)
	}
	if _, found, err := db.TrackByPath(t.Context(), "inbox", "initial.wav"); err != nil || !found {
		t.Fatalf("initial index was lost: found=%v err=%v", found, err)
	}
}

func TestScanOneRootRecoversUnknownDuration(t *testing.T) {
	roots, db := testLibrary(t)
	writeWave(t, filepath.Join(roots.Inbox, "test.wav"), 800)
	other := filepath.Join(roots.Library, "untouched.wav")
	writeWave(t, other, 800)
	unknown := func(ctx context.Context, file *os.File) (audio.Metadata, error) {
		value, err := audio.Probe(ctx, file)
		value.DurationMS = 0
		return value, err
	}
	if err := library.Scan(t.Context(), roots, db, unknown); err != nil {
		t.Fatal(err)
	}
	before, _, err := db.TrackByPath(t.Context(), "inbox", "test.wav")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(other); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(roots.Library); err != nil {
		t.Fatal(err)
	}
	if err = library.ScanRoot(t.Context(), roots, db, unknown, "inbox"); err != nil {
		t.Fatal(err)
	}
	if err := library.ScanRoot(t.Context(), roots, db, audio.Probe, "inbox"); err != nil {
		t.Fatal(err)
	}
	track, ok, err := db.TrackByPath(t.Context(), "inbox", "test.wav")
	if err != nil || !ok || track.DurationMS != 100 || track.Revision != before.Revision {
		t.Fatalf("duration was not recovered: %+v %v", track, err)
	}
	if _, ok, err = db.TrackByPath(t.Context(), "library", "untouched.wav"); err != nil || !ok {
		t.Fatalf("other root was changed: %v %v", ok, err)
	}
}

func TestDraftPatchRejectsEmptyCoverReplacement(t *testing.T) {
	empty := ""
	if (library.DraftPatch{CoverID: &empty}).Valid() {
		t.Fatal("explicit removal must be rejected")
	}
}
