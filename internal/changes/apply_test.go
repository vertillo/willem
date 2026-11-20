package changes_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"willem/internal/audio"
	"willem/internal/changes"
	"willem/internal/library"
	"willem/internal/store"
)

func confirmed(t *testing.T) (*store.Store, library.Roots, string, string, string) {
	t.Helper()
	return confirmedWithDraft(t, nil)
}

func confirmedWithDraft(t *testing.T, tags library.Tags) (*store.Store, library.Roots, string, string, string) {
	t.Helper()
	base := t.TempDir()
	roots := library.Roots{Inbox: filepath.Join(base, "inbox"), Library: filepath.Join(base, "library"), Data: filepath.Join(base, "data")}
	if parent := os.Getenv("WILLEM_CROSSMOUNT_PARENT"); parent != "" {
		dir, err := os.MkdirTemp(parent, "willem-crossmount-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		roots.Library = dir
	}
	for _, path := range []string{roots.Inbox, roots.Library, roots.Data} {
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	source := filepath.Join(roots.Inbox, "sample.flac")
	payload, err := os.ReadFile("../audio/testdata/original.flac")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(source, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(roots.Data, "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := t.Context()
	if err = library.Scan(ctx, roots, db, audio.Probe); err != nil {
		t.Fatal(err)
	}
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, All: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) > 0 {
		track, found, err := db.TrackByPath(ctx, "inbox", filepath.Base(source))
		if err != nil || !found {
			t.Fatalf("fixture track: %v %v", found, err)
		}
		if _, err = db.PatchDraft(ctx, track.ID, library.DraftPatch{TrackRevision: track.Revision, Set: tags}); err != nil {
			t.Fatal(err)
		}
	}
	occupied := func(string) (bool, error) { return false, nil }
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
	if err != nil || len(preview.Items) != 1 {
		t.Fatalf("bad test preview: %+v %v", preview, err)
	}
	if err = db.ApprovePreview(ctx, preview.ID, preview.Items[0].ID, occupied); err != nil {
		t.Fatal(err)
	}
	preview, err = db.Preview(ctx, preview.ID, 0, 30)
	if err != nil {
		t.Fatal(err)
	}
	job, err := db.ConfirmPreview(ctx, preview.ID, preview.Version)
	if err != nil {
		t.Fatal(err)
	}
	return db, roots, job.ID, source, filepath.Join(roots.Library, preview.Items[0].After.RelativePath)
}

func TestMutationConflicts(t *testing.T) {
	db, roots, id, source, dest := confirmed(t)
	data := []byte("occupant")
	if err := os.WriteFile(dest, data, 0o600); err != nil {
		t.Fatal(err)
	}
	worker := changes.Engine{Roots: roots, Store: db}
	if err := worker.Apply(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	current, err := os.ReadFile(dest)
	if err != nil || string(current) != string(data) {
		t.Fatalf("destination changed: %v", err)
	}
	if _, err = os.Stat(source); err != nil {
		t.Fatalf("source not preserved: %v", err)
	}
}

func TestCrossMountCopy(t *testing.T) {
	db, roots, id, source, dest := confirmed(t)
	worker := changes.Engine{Roots: roots, Store: db}
	if err := worker.Apply(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(source); !os.IsNotExist(err) {
		t.Fatalf("source still exists: %v", err)
	}
	if _, err := os.Stat(dest); err != nil {
		t.Fatalf("destination not verified: %v", err)
	}
	indexed, found, err := db.TrackByPath(t.Context(), "library", filepath.Base(dest))
	if err != nil || !found || indexed.FinalizedAt == nil {
		t.Fatalf("destination missing from index: %+v %v %v", indexed, found, err)
	}
}

func TestCrashRecovery(t *testing.T) {
	for _, phase := range []string{"staged", "after-publish"} {
		t.Run(phase, func(t *testing.T) {
			db, roots, id, source, dest := confirmed(t)
			crash := errors.New("interrupted")
			worker := changes.Engine{Roots: roots, Store: db, AfterStep: func(stage string) error {
				if stage == phase {
					return crash
				}
				return nil
			}}
			if err := worker.Apply(t.Context(), id); !errors.Is(err, crash) {
				t.Fatalf("expected test interruption, got %v", err)
			}
			worker.AfterStep = nil
			if err := worker.Recover(t.Context()); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(source); !os.IsNotExist(err) {
				t.Fatalf("source not removed after recovery: %v", err)
			}
			if _, err := os.Stat(dest); err != nil {
				t.Fatalf("destination not recovered: %v", err)
			}
		})
	}
}

func TestUndoQuotaReservation(t *testing.T) {
	db, roots, id, source, dest := confirmed(t)
	worker := changes.Engine{Roots: roots, Store: db, UndoQuota: 1}
	if err := worker.Apply(t.Context(), id); !errors.Is(err, changes.ErrUndoQuota) {
		t.Fatalf("expected quota rejection: %v", err)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatal("source changed before reservation")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("destination created before reservation")
	}
}

func TestCancelBetweenFiles(t *testing.T) {
	db, roots, id, source, dest := confirmed(t)
	worker := changes.Engine{Roots: roots, Store: db, AfterStep: func(stage string) error {
		if stage == "reserved" {
			return db.CancelJob(context.Background(), id)
		}
		return nil
	}}
	if err := worker.Apply(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatal("cancelled job removed source")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("cancelled job published destination")
	}
}

func TestRecoverAfterProcessKill(t *testing.T) {
	if os.Getenv("WILLEM_CRASH_HELPER") == "1" {
		roots := library.Roots{Inbox: os.Getenv("WILLEM_TEST_INBOX"), Library: os.Getenv("WILLEM_TEST_LIBRARY"), Data: os.Getenv("WILLEM_TEST_DATA")}
		db, err := store.Open(filepath.Join(roots.Data, "willem.db"))
		if err != nil {
			t.Fatal(err)
		}
		engine := changes.Engine{Roots: roots, Store: db, AfterStep: func(stage string) error {
			if stage == "after-publish" {
				if err := os.WriteFile(filepath.Join(roots.Data, "test-stage"), []byte(stage), 0o600); err != nil {
					return err
				}
				for {
					time.Sleep(time.Second)
				}
			}
			return nil
		}}
		if err = engine.Apply(t.Context(), os.Getenv("WILLEM_TEST_JOB")); err != nil {
			t.Fatal(err)
		}
		return
	}
	db, roots, id, source, dest := confirmed(t)
	cmd := exec.Command(os.Args[0], "-test.run", "^TestRecoverAfterProcessKill$")
	cmd.Env = append(os.Environ(), "WILLEM_CRASH_HELPER=1", "WILLEM_TEST_INBOX="+roots.Inbox, "WILLEM_TEST_LIBRARY="+roots.Library, "WILLEM_TEST_DATA="+roots.Data, "WILLEM_TEST_JOB="+id)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	until := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(roots.Data, "test-stage")); err == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("child did not reach the post-publication stage")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	engine := changes.Engine{Roots: roots, Store: db}
	if err := engine.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(source); !os.IsNotExist(err) {
		t.Fatal("source not reconciled")
	}
	if _, err := os.Stat(dest); err != nil {
		t.Fatal("destination disappeared")
	}
}

func TestRecoveryRejectsChangedStagingFile(t *testing.T) {
	db, roots, id, source, dest := confirmed(t)
	engine := changes.Engine{Roots: roots, Store: db}
	interrupted := errors.New("interrupted")
	engine.AfterStep = func(stage string) error {
		if stage == "staged" {
			return interrupted
		}
		return nil
	}
	if err := engine.Apply(t.Context(), id); !errors.Is(err, interrupted) {
		t.Fatal(err)
	}
	records, err := db.Records(t.Context(), id, "", 1)
	if err != nil || len(records) != 1 {
		t.Fatalf("records: %v %v", records, err)
	}
	if err := os.WriteFile(filepath.Join(roots.Library, records[0].TempName), []byte("corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	engine.AfterStep = nil
	if err := engine.Recover(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("the changed staged file was published")
	}
	job, err := db.Job(t.Context(), id)
	if err != nil || job.Status != "failed" {
		t.Fatalf("failed staging left an active job: %+v %v", job, err)
	}
}

func TestPausedCancellationClosesBatchThroughRecovery(t *testing.T) {
	db, roots, id, source, _ := confirmed(t)
	ctx := t.Context()
	if err := db.SetJobStatus(ctx, id, "paused", ""); err != nil {
		t.Fatal(err)
	}
	if err := db.CancelJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	job, err := db.Job(ctx, id)
	if err != nil || job.Status != "paused" || !job.CancelRequested {
		t.Fatalf("job prematurely ended: %+v %v", job, err)
	}
	engine := changes.Engine{Roots: roots, Store: db}
	if err := engine.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	active, err := db.ActiveBatches(ctx)
	if err != nil || len(active) != 0 {
		t.Fatalf("active batches: %+v %v", active, err)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatal(err)
	}
}

func TestConfirmedBatchRejectsConcurrentDraft(t *testing.T) {
	db, _, id, _, _ := confirmed(t)
	ctx := t.Context()
	records, err := db.Records(ctx, id, "", 1)
	if err != nil || len(records) != 1 {
		t.Fatalf("missing confirmed record: %+v %v", records, err)
	}
	before := records[0].Item.Draft
	patch := library.DraftPatch{TrackRevision: before.TrackRevision, Version: before.Version, Set: library.Tags{"title": {"New title"}}}
	if _, err = db.PatchDraft(ctx, before.TrackID, patch); !errors.Is(err, changes.ErrWorkerBusy) {
		t.Fatalf("concurrent edit was not rejected: %v", err)
	}
}

func TestPartialMoveKeepsOtherSelectedTracksAndSkipsMissingFile(t *testing.T) {
	db, roots, firstJob, _, _ := confirmed(t)
	ctx := t.Context()
	for _, name := range []string{"original.mp3", "original.m4a"} {
		data, err := os.ReadFile(filepath.Join("../audio/testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(roots.Inbox, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := library.Scan(ctx, roots, db, audio.Probe); err != nil {
		t.Fatal(err)
	}
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, All: true})
	if err != nil || scope.Selected != 3 {
		t.Fatalf("initial scope: %+v %v", scope, err)
	}
	engine := changes.Engine{Roots: roots, Store: db}
	if err = engine.Apply(ctx, firstJob); err != nil {
		t.Fatal(err)
	}
	if err = db.FinishBatch(ctx, firstJob); err != nil {
		t.Fatal(err)
	}
	remaining, err := db.Scope(ctx, scope.ID)
	if err != nil || remaining.Selected != 2 {
		t.Fatalf("remaining scope: %+v %v", remaining, err)
	}
	occupied := func(string) (bool, error) { return false, nil }
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
	if err != nil || preview.Total != 2 {
		t.Fatalf("next preview: %+v %v", preview, err)
	}
	missing := preview.Items[0]
	if err = db.ApprovePreview(ctx, preview.ID, missing.ID, occupied); err != nil {
		t.Fatal(err)
	}
	preview, err = db.Preview(ctx, preview.ID, 0, 30)
	if err != nil || preview.Ready != 1 || preview.NeedsApproval != 1 {
		t.Fatalf("partial preview: %+v %v", preview, err)
	}
	if err = os.Remove(filepath.Join(roots.Inbox, missing.Before.RelativePath)); err != nil {
		t.Fatal(err)
	}
	job, err := db.ConfirmPreview(ctx, preview.ID, preview.Version)
	if err != nil || job.Total != 1 {
		t.Fatalf("partial job: %+v %v", job, err)
	}
	if err = engine.Apply(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	records, err := db.Records(ctx, job.ID, "", 30)
	if err != nil || len(records) != 1 || records[0].ErrorCode != "FILE_CHANGED" {
		t.Fatalf("missing file result: %+v %v", records, err)
	}
	if _, err = os.Stat(filepath.Join(roots.Library, missing.After.RelativePath)); !os.IsNotExist(err) {
		t.Fatalf("unexpected destination: %v", err)
	}
	if err = library.ScanRoot(ctx, roots, db, audio.Probe, "inbox"); err != nil {
		t.Fatal(err)
	}
	remaining, err = db.Scope(ctx, scope.ID)
	if err != nil || remaining.Selected != 1 {
		t.Fatalf("scope after reconciliation: %+v %v", remaining, err)
	}
}
