package jobs_test

import (
	"context"
	"io/fs"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"willem/internal/jobs"
	"willem/internal/store"
)

func TestJobSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "willem.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	job, err := db.CreateJob(t.Context(), "scan", "inbox", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetJobStatus(t.Context(), job.ID, "running", ""); err != nil {
		t.Fatal(err)
	}
	db.Close()
	reopened, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	active, err := reopened.ActiveJobs(t.Context())
	if err != nil || len(active) != 1 || active[0].ID != job.ID || active[0].Status != "running" || active[0].ScanRoot != "inbox" {
		t.Fatalf("lost pending job after restart: %+v, %v", active, err)
	}
	roots := make(chan string, 1)
	manager := jobs.New(t.Context(), reopened, func(_ context.Context, root string, markRunning func() error) error {
		roots <- root
		return markRunning()
	})
	resumed, err := manager.StartScan(t.Context(), "")
	if err != nil || resumed.ID != job.ID {
		t.Fatalf("did not resume existing scan: %+v %v", resumed, err)
	}
	manager.Wait()
	select {
	case root := <-roots:
		if root != "inbox" {
			t.Fatalf("resumed wrong root %q", root)
		}
	default:
		t.Fatal("scan callback did not run")
	}
}

func TestCancelHasPersistentState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "willem.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	job, err := db.CreateJob(t.Context(), "scan", "", false)
	if err != nil {
		t.Fatal(err)
	}
	manager := jobs.New(t.Context(), db, func(ctx context.Context, root string, _ func() error) error {
		<-ctx.Done()
		return ctx.Err()
	})
	if err := manager.Cancel(t.Context(), job.ID); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	state, err := db.Job(t.Context(), job.ID)
	if err != nil || state.Status != "cancelled" || !state.CancelRequested {
		t.Fatalf("cancellation did not persist: %+v, %v", state, err)
	}
}

func TestStartupScanWaitsForFileRecovery(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var blocked atomic.Bool
	blocked.Store(true)
	manager := jobs.New(t.Context(), db, func(ctx context.Context, root string, markRunning func() error) error {
		if blocked.Load() {
			return jobs.ErrScanWaiting
		}
		return markRunning()
	})
	job, err := manager.StartInitialScan(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, db, job.ID, "paused")
	inbox, err := db.Notifications(t.Context(), 0, 10)
	if err != nil || len(inbox.Items) != 0 {
		t.Fatalf("premature completion: %+v %v", inbox, err)
	}
	blocked.Store(false)
	waitStatus(t, db, job.ID, "complete")
	manager.Wait()
	inbox, err = db.Notifications(t.Context(), 0, 10)
	if err != nil || len(inbox.Items) != 0 {
		t.Fatalf("automatic success left a notification: %+v %v", inbox, err)
	}
}

func waitStatus(t *testing.T, db *store.Store, id, expected string) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		job, err := db.Job(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		if job.Status == expected {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	job, _ := db.Job(t.Context(), id)
	t.Fatalf("job %s status %s, want %s", id, job.Status, expected)
}

func TestStartupScanFinishesPreviousScopeAndScansBothRoots(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	scoped, err := db.CreateJob(t.Context(), "scan", "inbox", false)
	if err != nil {
		t.Fatal(err)
	}
	var scanned []string
	manager := jobs.New(t.Context(), db, func(_ context.Context, root string, markRunning func() error) error {
		scanned = append(scanned, root)
		return markRunning()
	})
	full, err := manager.StartInitialScan(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	manager.Wait()
	if !reflect.DeepEqual(scanned, []string{"inbox", ""}) || full.ID == scoped.ID {
		t.Fatalf("scan roots=%q job=%+v", scanned, full)
	}
	waitStatus(t, db, full.ID, "complete")
	inbox, err := db.Notifications(t.Context(), 0, 10)
	if err != nil || len(inbox.Items) != 1 || inbox.Items[0].JobID != scoped.ID {
		t.Fatalf("want only the resumed manual success: %+v, %v", inbox, err)
	}
}

func TestScanWaitingCancellationAndReadError(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	waiting := jobs.New(t.Context(), db, func(context.Context, string, func() error) error { return jobs.ErrScanWaiting })
	job, err := waiting.StartInitialScan(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, db, job.ID, "paused")
	if err := waiting.Cancel(t.Context(), job.ID); err != nil {
		t.Fatal(err)
	}
	waiting.Wait()
	waitStatus(t, db, job.ID, "cancelled")
	failed := jobs.New(t.Context(), db, func(_ context.Context, _ string, markRunning func() error) error {
		if err := markRunning(); err != nil {
			return err
		}
		return fs.ErrPermission
	})
	job, err = failed.StartInitialScan(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	failed.Wait()
	waitStatus(t, db, job.ID, "failed")
	inbox, err := db.Notifications(t.Context(), 0, 10)
	if err != nil || len(inbox.Items) != 2 || inbox.Items[0].JobID != job.ID || inbox.Items[0].Status != "failed" {
		t.Fatalf("automatic failure was lost: %+v, %v", inbox, err)
	}
}
