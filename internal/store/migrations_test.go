package store

import (
	"path/filepath"
	"testing"

	"willem/internal/library"
)

func TestMigrationsPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "willem.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	err = first.UpdateScan(t.Context(), func(idx library.ScanWriter) error {
		return idx.Mark(library.Track{ID: "track-1", Root: "inbox", RelativePath: "track.flac", Revision: 1, Format: "FLAC", Tags: library.Tags{"artist": {"Björk", "Another Artist"}}})
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	track, found, err := second.TrackByPath(t.Context(), "inbox", "track.flac")
	if err != nil || !found || track.ID != "track-1" || len(track.Tags["artist"]) != 2 || track.Tags["artist"][0] != "Björk" {
		t.Fatalf("migrated database failed to keep the track, got %+v, %v", track, err)
	}
}
