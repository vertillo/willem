package changes_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"willem/internal/audio"
	"willem/internal/changes"
	"willem/internal/library"
)

func TestUndoPreflightBlocksEntireBatch(t *testing.T) {
	db, roots, id, source, destination := confirmed(t)
	engine := changes.Engine{Roots: roots, Store: db}
	if err := engine.Apply(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if err := db.FinishBatch(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("existing path"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := engine.Undo(t.Context(), id); !errors.Is(err, changes.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	if original, err := os.ReadFile(source); err != nil || string(original) != "existing path" {
		t.Fatal("existing path changed")
	}
	if _, err := os.Stat(destination); err != nil {
		t.Fatal("processed file was removed on preflight conflict")
	}
}

func TestUndoRestoresDraftAndOriginalPath(t *testing.T) {
	db, roots, id, source, destination := confirmedWithDraft(t, library.Tags{"genre": {"Review fixture"}})
	original, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	engine := changes.Engine{Roots: roots, Store: db}
	if err = engine.Apply(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if err = db.FinishBatch(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if err = engine.Undo(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	restored, err := os.ReadFile(source)
	if err != nil || !bytes.Equal(restored, original) {
		t.Fatal("original bytes not restored")
	}
	if _, err = os.Stat(destination); !os.IsNotExist(err) {
		t.Fatal("destination survived undo")
	}
	track, ok, err := db.TrackByPath(t.Context(), "inbox", filepath.Base(source))
	if err != nil || !ok {
		t.Fatal("restored track missing from the index")
	}
	draft, err := db.GetDraft(t.Context(), track.ID)
	if err != nil || draft.TrackRevision != track.Revision || draft.ApprovedRevision != 0 || len(draft.Set["genre"]) != 1 || draft.Set["genre"][0] != "Review fixture" {
		t.Fatal("restored draft must require approval")
	}
}

func TestUndoResumeAfterLateConflict(t *testing.T) {
	db, roots, id, source, _ := confirmed(t)
	engine := changes.Engine{Roots: roots, Store: db}
	if err := engine.Apply(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if err := db.FinishBatch(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	engine.AfterStep = func(stage string) error {
		if stage == "undo-staged" {
			return os.WriteFile(source, []byte("late arrival"), 0o600)
		}
		return nil
	}
	if err := engine.Undo(t.Context(), id); !errors.Is(err, changes.ErrConflict) {
		t.Fatalf("wanted conflict, got %v", err)
	}
	if got, err := os.ReadFile(source); err != nil || string(got) != "late arrival" {
		t.Fatal("late arrival was overwritten")
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	engine.AfterStep = nil
	if err := engine.Undo(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := db.TrackByPath(t.Context(), "inbox", filepath.Base(source)); err != nil || !ok {
		t.Fatal("failed to resume undo")
	}
}

func TestHistoryPrunesOldestEligibleBatch(t *testing.T) {
	db, roots, id, _, _ := confirmed(t)
	engine := changes.Engine{Roots: roots, Store: db}
	if err := engine.Apply(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if err := db.FinishBatch(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	records, err := db.Records(t.Context(), id, "", 1)
	if err != nil || len(records) != 1 || records[0].SnapshotBytes == 0 {
		t.Fatal("undo snapshot missing")
	}
	track := records[0].Item.ID
	scope, err := db.CreateScope(t.Context(), library.Selection{Query: library.Query{View: "library"}, IDs: []string{track}})
	if err != nil {
		t.Fatal(err)
	}
	preview, err := db.CreatePreview(t.Context(), changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.LibraryEdit}, func(string) (bool, error) { return false, nil })
	if err != nil {
		t.Fatal(err)
	}
	next, err := db.ConfirmPreview(t.Context(), preview.ID, preview.Version)
	if err != nil {
		t.Fatal(err)
	}
	engine.UndoQuota = records[0].SnapshotBytes + 512
	if err = engine.Apply(t.Context(), next.ID); err != nil {
		t.Fatal(err)
	}
	old, err := db.Records(t.Context(), id, "", 1)
	if err != nil || old[0].SnapshotBytes != 0 {
		t.Fatal("old history was not pruned")
	}
}

func TestRetryIncludesOnlyFailures(t *testing.T) {
	db, roots, id, _, dest := confirmed(t)
	if err := os.WriteFile(dest, []byte("occupied"), 0o600); err != nil {
		t.Fatal(err)
	}
	engine := changes.Engine{Roots: roots, Store: db}
	if err := engine.Apply(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if err := db.FinishBatch(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	scope, operation, err := db.RetryScope(t.Context(), id)
	if err != nil || operation != changes.Move || scope.Selected != 1 {
		t.Fatalf("incorrect retry scope: %+v, %s, %v", scope, operation, err)
	}
}

func TestManualReturnToInboxRequiresReview(t *testing.T) {
	db, roots, job, source, destination := confirmed(t)
	ctx := t.Context()
	original, found, err := db.TrackByPath(ctx, "inbox", filepath.Base(source))
	if err != nil || !found || original.Status != "ready" {
		t.Fatalf("approved fixture: %+v %t %v", original, found, err)
	}
	engine := changes.Engine{Roots: roots, Store: db}
	if err = engine.Apply(ctx, job); err != nil {
		t.Fatal(err)
	}
	if err = db.FinishBatch(ctx, job); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(destination, source); err != nil {
		t.Fatal(err)
	}
	if err = library.Scan(ctx, roots, db, audio.Probe); err != nil {
		t.Fatal(err)
	}
	returned, found, err := db.TrackByPath(ctx, "inbox", filepath.Base(source))
	if err != nil || !found || returned.ID == original.ID || returned.Status != "review" {
		t.Fatalf("the manually returned file must be a new Inbox entry: %+v %t %v", returned, found, err)
	}
}
