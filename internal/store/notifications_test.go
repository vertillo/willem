package store

import (
	"path/filepath"
	"testing"

	"willem/internal/library"
)

func TestNotificationTerminalTransitions(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "willem.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.db.ExecContext(ctx, "DROP TRIGGER IF EXISTS notify_terminal_job; DROP TABLE IF EXISTS notifications; DROP TABLE IF EXISTS notification_reads; DROP TABLE IF EXISTS workspace_reset; ALTER TABLE jobs DROP COLUMN automatic; PRAGMA user_version=12"); err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO jobs(id,kind,status,created_at) VALUES('old','scan','complete',0)")
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()
	page, err := db.Notifications(ctx, 0, 20)
	if err != nil || page.Latest != 0 || len(page.Items) != 0 {
		t.Fatalf("upgrade backfilled notifications: %+v, %v", page, err)
	}

	addJob := func(id, kind string, total int) {
		exec("INSERT INTO jobs(id,kind,status,total,created_at) VALUES(?,?,'running',?,0)", id, kind, total)
	}
	for _, row := range []struct {
		id, kind, status string
		total            int
	}{
		{"scan", "scan", "complete", 0},
		{"scan-stop", "scan", "cancelled", 0},
		{"multi", "search", "cancelled", 2},
		{"single", "search", "complete", 1},
	} {
		addJob(row.id, row.kind, row.total)
		if row.status == "cancelled" {
			err = db.CancelJob(ctx, row.id)
		} else {
			err = db.SetJobStatus(ctx, row.id, row.status, "finished")
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, operation := range []string{"library-edit", "move"} {
		addJob(operation, "changes", 2)
		exec("INSERT INTO batches(job_id,preview_id,operation) VALUES(?,'preview',?)", operation, operation)
		exec("INSERT INTO batch_items(job_id,track_id,content,stage) VALUES(?,'one','{}','applied'),(?,'two','{}','skipped')", operation, operation)
		if err := db.FinishBatch(ctx, operation); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.FinishBatch(ctx, "move"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	page, err = db.Notifications(ctx, 0, 20)
	if err != nil || page.Unread != 4 || len(page.Items) != 4 || page.Latest != 4 {
		t.Fatalf("unexpected notifications after restart: %+v, %v", page, err)
	}
	for i, id := range []string{"move", "multi", "scan-stop", "scan"} {
		if page.Items[i].JobID != id || page.Items[i].CompletedAt.IsZero() {
			t.Fatalf("notification %d: %+v", i, page.Items[i])
		}
	}
	if move := page.Items[0]; move.Kind != "move" || move.Status != "cancelled" || move.Completed != 1 || move.Total != 2 {
		t.Fatalf("move lost partial progress: %+v", move)
	}
}

func TestNotificationReadThrough(t *testing.T) {
	ctx := t.Context()
	db, err := Open(filepath.Join(t.TempDir(), "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	finish := func() {
		t.Helper()
		job, err := db.CreateJob(ctx, "scan", "inbox", false)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.SetJobStatus(ctx, job.ID, "complete", "finished"); err != nil {
			t.Fatal(err)
		}
	}
	finish()
	finish()
	first, err := db.Notifications(ctx, 0, 1)
	if err != nil || first.Latest != 2 || first.NextBefore != 2 || len(first.Items) != 1 {
		t.Fatalf("first page: %+v, %v", first, err)
	}
	finish()
	for _, through := range []int64{first.Latest, 1} {
		if unread, err := db.ReadNotifications(ctx, through); err != nil || unread != 1 {
			t.Fatalf("read through %d: unread=%d, %v", through, unread, err)
		}
	}
	for _, through := range []int64{-1, 4} {
		if _, err := db.ReadNotifications(ctx, through); err != library.ErrInvalid {
			t.Fatalf("read through %d: %v", through, err)
		}
	}
	older, err := db.Notifications(ctx, first.NextBefore, 1)
	if err != nil || older.Unread != 1 || older.NextBefore != 0 || len(older.Items) != 1 ||
		older.Items[0].Sequence != 1 {
		t.Fatalf("older page: %+v, %v", older, err)
	}
}
