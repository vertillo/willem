package store

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"strconv"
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

func TestUpgradeFromPreviousSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "previous.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	files, err := fs.ReadDir(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files[:len(files)-1] {
		script, err := migrations.ReadFile("migrations/" + file.Name())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(script)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("PRAGMA user_version = " + strconv.Itoa(len(files)-1)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE library_state SET generation=83"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	current, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer current.Close()
	var version int
	if err := current.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != len(files) {
		t.Fatalf("migration version = %d, err = %v", version, err)
	}
	var got int
	if err := current.db.QueryRow("SELECT generation FROM library_state WHERE slot=1").Scan(&got); err != nil || got != 83 {
		t.Fatalf("generation = %d, err = %v", got, err)
	}
}
