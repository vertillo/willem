package jobs_test

import (
	"context"
	"path/filepath"
	"testing"

	"willem/internal/jobs"
	"willem/internal/store"
)

func TestJobSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "willem.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	job, err := db.CreateJob(t.Context(), "scan", "inbox")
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
	manager := jobs.New(t.Context(), reopened, func(_ context.Context, root string) error {
		roots <- root
		return nil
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
	job, err := db.CreateJob(t.Context(), "scan", "")
	if err != nil {
		t.Fatal(err)
	}
	manager := jobs.New(t.Context(), db, func(ctx context.Context, root string) error {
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
