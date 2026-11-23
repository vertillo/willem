package store

import (
	"errors"
	"path/filepath"
	"testing"

	"willem/internal/library"
)

func TestFullResetTransaction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reset.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()
	_, err = db.db.Exec(`
		INSERT INTO tracks(id,root,relative_path,revision,format,tags,duration_ms,cover_id,writable,arrived_at,probe_error,size,modified_ns,device,inode) VALUES('track','inbox','old.flac',1,'FLAC','{}',1,'cover',1,'','',1,1,0,0);
		INSERT INTO drafts(track_id,base_revision,content) VALUES('track',1,'{}');
		INSERT INTO selections(id,root,filter,modified_at) VALUES('selection','inbox','{}',0);
		INSERT INTO selection_tracks VALUES('selection','track');
		INSERT INTO saved_views VALUES('view','Before','{}');
		INSERT INTO settings VALUES(1,'{"pattern":"old"}');
		INSERT INTO jobs(id,kind,status,created_at) VALUES('search','search','complete',0),('move','changes','complete',0);
		INSERT INTO searches VALUES('search','{}');
		INSERT INTO search_tracks(job_id,track_id,revision) VALUES('search','track',1);
		INSERT INTO previews VALUES('preview','selection','move',1,0,0);
		INSERT INTO preview_items VALUES('preview','track','old.flac','ready',0,'{}');
		INSERT INTO batches(job_id,preview_id,operation,completed_at,undo_bytes) VALUES('move','preview','move',1,12);
		INSERT INTO batch_items(job_id,track_id,content) VALUES('move','track','{}');
		INSERT INTO notifications VALUES(1,'move',1);
		UPDATE notification_reads SET through=1;`)
	if err != nil {
		t.Fatal(err)
	}
	reset, err := db.BeginReset(t.Context(), 0)
	if err != nil || reset.Generation != 1 || reset.Phase != library.ResetCleaning || reset.ScanJobID == "" {
		t.Fatalf("reset=%+v err=%v", reset, err)
	}
	for _, table := range []string{"tracks", "drafts", "selections", "selection_tracks", "saved_views", "settings", "searches", "search_tracks", "previews", "preview_items", "batches", "batch_items", "notifications"} {
		var count int
		if err := db.db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("table %s count=%d err=%v", table, count, err)
		}
	}
	var through, violations int
	if err := db.db.QueryRow("SELECT through FROM notification_reads WHERE id=1").Scan(&through); err != nil || through != 0 {
		t.Fatalf("notification cursor=%d err=%v", through, err)
	}
	if err := db.db.QueryRow("SELECT count(*) FROM pragma_foreign_key_check").Scan(&violations); err != nil || violations != 0 {
		t.Fatalf("foreign key violations=%d err=%v", violations, err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := db.BeginReset(t.Context(), 0)
	if err != nil || retry != reset {
		t.Fatalf("retry=%+v err=%v", retry, err)
	}
	active, err := db.ActiveJobs(t.Context())
	if err != nil || len(active) != 1 || active[0].ID != reset.ScanJobID || active[0].ScanRoot != "" {
		t.Fatalf("active=%+v err=%v", active, err)
	}
	if err := db.SetResetPhase(t.Context(), reset.Generation, library.ResetComplete); err != nil {
		t.Fatal(err)
	}
	retry, err = db.BeginReset(t.Context(), 0)
	if err != nil || retry.Generation != reset.Generation || retry.ScanJobID != reset.ScanJobID {
		t.Fatalf("completed replay=%+v err=%v", retry, err)
	}
	if _, err := db.BeginReset(t.Context(), 1); !errors.Is(err, library.ErrResetBusy) {
		t.Fatalf("active scan should block a distinct reset: %v", err)
	}
}

func TestPartialUndoBlocksResetAndScan(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "partial.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.db.Exec(`
		INSERT INTO jobs(id,kind,status,created_at) VALUES('move','changes','complete',0);
		INSERT INTO batches(job_id,preview_id,operation,completed_at,undo_status) VALUES('move','preview','move',1,'partial');
		INSERT INTO batch_items(job_id,track_id,content,stage) VALUES('move','one','{}','undone'),('move','two','{}','applied');`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.BeginReset(t.Context(), 0); !errors.Is(err, library.ErrResetBusy) {
		t.Fatalf("partially undone journal must block reset: %v", err)
	}
	pending, err := db.PendingFileOperation(t.Context())
	if err != nil || !pending {
		t.Fatalf("partially undone journal must block scan: %v, %v", pending, err)
	}
}
