package changes_test

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"willem/internal/audio"
	"willem/internal/changes"
	"willem/internal/library"
	"willem/internal/store"
)

func TestReviewCoverIDMatchesAfterMove(t *testing.T) {
	ctx := t.Context()
	base := t.TempDir()
	roots := library.Roots{Inbox: filepath.Join(base, "inbox"), Library: filepath.Join(base, "library"), Data: filepath.Join(base, "data")}
	for _, path := range []string{roots.Inbox, roots.Library, roots.Data} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	payload, err := os.ReadFile("../audio/testdata/original.flac")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roots.Inbox, "sample.flac"), payload, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(roots.Data, "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := library.Scan(ctx, roots, db, audio.Probe); err != nil {
		t.Fatal(err)
	}
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, All: true})
	if err != nil {
		t.Fatal(err)
	}
	page, err := db.ScopeTracks(ctx, scope.ID, 0, 1)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("scope: %+v %v", page, err)
	}
	track := page.Items[0]
	var original bytes.Buffer
	if err := png.Encode(&original, image.NewRGBA(image.Rect(0, 0, 1600, 1600))); err != nil {
		t.Fatal(err)
	}
	data, err := audio.LimitDownloadedArtwork(original.Bytes(), 1000, 256*1024)
	if err != nil {
		t.Fatal(err)
	}
	covers := audio.CoverStore{Dir: filepath.Join(roots.Data, "covers")}
	coverID, err := covers.Save(data)
	if err != nil {
		t.Fatal(err)
	}
	draft, err := db.GetDraft(ctx, track.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.PatchDraft(ctx, track.ID, library.DraftPatch{CoverID: &coverID, TrackRevision: track.Revision, Version: draft.Version}); err != nil {
		t.Fatal(err)
	}
	occupied := func(string) (bool, error) { return false, nil }
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
	if err != nil || len(preview.Items) != 1 || preview.Items[0].After.CoverID != coverID {
		t.Fatalf("preview: %+v %v", preview, err)
	}
	if err := db.ApprovePreview(ctx, preview.ID, track.ID, occupied); err != nil {
		t.Fatal(err)
	}
	preview, err = db.Preview(ctx, preview.ID, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	job, err := db.ConfirmPreview(ctx, preview.ID, preview.Version)
	if err != nil {
		t.Fatal(err)
	}
	worker := changes.Engine{Roots: roots, Store: db, Covers: covers}
	if err := worker.Apply(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	updated, found, err := db.TrackByID(ctx, track.ID)
	if err != nil || !found || updated.Root != "library" {
		t.Fatalf("library track: %+v %v", updated, err)
	}
	file, err := library.OpenAudio(roots, updated)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	art, err := audio.EmbeddedArtwork(file)
	if err != nil || art.Width != 1000 || !bytes.Equal(art.Data, data) {
		t.Fatalf("embedded cover differs: %v", err)
	}
	if updated.CoverID != coverID {
		t.Errorf("preview cover %q was correctly embedded but index used cover ID %q", coverID, updated.CoverID)
	}
}
