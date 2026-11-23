package store

import (
	"database/sql"
	"errors"
	"fmt"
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

func TestUpgradeKeepsEmbeddedCover(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cover.db")
	ctx := t.Context()
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for version := 1; version <= 13; version++ {
		files, err := fs.Glob(migrations, "migrations/"+fmt.Sprintf("%03d", version)+"_*.sql")
		if err != nil || len(files) != 1 {
			t.Fatalf("missing migration %d: %v", version, err)
		}
		script, err := migrations.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err = old.Exec(string(script)); err != nil {
			t.Fatal(err)
		}
	}
	_, err = old.Exec(`PRAGMA user_version=13;
		INSERT INTO drafts(track_id,base_revision,status,content) VALUES
			('track',1,'ready','{"coverId":"","version":4,"approvedRevision":1,"catalogCover":{"id":"candidate"}}'),
			('other',1,'','{"coverId":"replacement","version":8}');
		INSERT INTO previews(id,scope_id,operation,version,generation,created_at)
			VALUES('legacy','scope','move',1,0,0),('safe','scope','move',1,0,0),('started','scope','move',1,0,0);
		INSERT INTO preview_items(preview_id,track_id,destination,status,bulk_approvable,content)
			VALUES('legacy','track','x','ready',0,'{"edit":{"coverId":""}}'),
			      ('safe','other','y','ready',0,'{"edit":{"coverId":"replacement"}}'),
			      ('started','track','z','ready',0,'{"edit":{"coverId":""}}');
		INSERT INTO jobs(id,kind,status,created_at) VALUES('job','changes','paused',0);
		INSERT INTO batches(job_id,preview_id,operation) VALUES('job','started','move');
		INSERT INTO batch_items(job_id,track_id,content) VALUES('job','track','{"edit":{"coverId":""}}');`)
	if err != nil {
		t.Fatal(err)
	}
	if err = old.Close(); err != nil {
		t.Fatal(err)
	}
	current, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer current.Close()
	var keep bool
	var version int
	var replacement, journal string
	if err = current.db.QueryRow("SELECT json_extract(content,'$.keepOriginalCover'),json_extract(content,'$.version') FROM drafts WHERE track_id='track'").Scan(&keep, &version); err != nil || !keep || version != 5 {
		t.Fatalf("legacy draft keep=%v version=%d error=%v", keep, version, err)
	}
	if err = current.db.QueryRow("SELECT json_extract(content,'$.coverId') FROM drafts WHERE track_id='other'").Scan(&replacement); err != nil || replacement != "replacement" {
		t.Fatalf("replacement=%q error=%v", replacement, err)
	}
	if _, err = current.ConfirmPreview(ctx, "legacy", 1); !errors.Is(err, library.ErrStale) {
		t.Fatalf("legacy preview confirmation: %v", err)
	}
	if err = current.db.QueryRow("SELECT json_extract(content,'$.edit.coverId') FROM batch_items WHERE job_id='job'").Scan(&journal); err != nil || journal != "" {
		t.Fatalf("journal=%q error=%v", journal, err)
	}
}
