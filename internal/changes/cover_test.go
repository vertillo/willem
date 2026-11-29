package changes_test

import (
	"bytes"
	"encoding/base64"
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
	for _, format := range []string{"mp3", "flac", "m4a", "wav"} {
		t.Run(format, func(t *testing.T) { reviewCoverMove(t, format, false, false) })
	}
	t.Run("tampered", func(t *testing.T) { reviewCoverMove(t, "flac", true, false) })
	t.Run("m4a with WebP", func(t *testing.T) { reviewCoverMove(t, "m4a", false, true) })
}

func reviewCoverMove(t *testing.T, format string, tampered, webp bool) {
	t.Helper()
	ctx := t.Context()
	base := t.TempDir()
	roots := library.Roots{Inbox: filepath.Join(base, "inbox"), Library: filepath.Join(base, "library"), Data: filepath.Join(base, "data")}
	for _, path := range []string{roots.Inbox, roots.Library, roots.Data} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	payload, err := os.ReadFile("../audio/testdata/original." + format)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roots.Inbox, "sample."+format), payload, 0o600); err != nil {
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
	data, err := audio.LimitDownloadedArtwork(original.Bytes(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	if webp {
		data, err = base64.StdEncoding.DecodeString("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA")
		if err != nil {
			t.Fatal(err)
		}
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
	if tampered {
		if err := os.WriteFile(filepath.Join(covers.Dir, coverID), original.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	worker := changes.Engine{Roots: roots, Store: db, Covers: covers}
	if err := worker.Apply(ctx, job.ID); err != nil {
		t.Fatal(err)
	}
	if tampered {
		records, err := db.Records(ctx, job.ID, "", 1)
		if err != nil || len(records) != 1 || records[0].ErrorCode != "COVER_UNAVAILABLE" {
			t.Fatalf("invalid cover did not block the move: %+v %v", records, err)
		}
		source, err := os.ReadFile(filepath.Join(roots.Inbox, "sample."+format))
		entries, readErr := os.ReadDir(roots.Library)
		if err != nil || readErr != nil || !bytes.Equal(source, payload) || len(entries) != 0 {
			t.Fatalf("failed artwork changed audio or left a destination: %v %v", err, readErr)
		}
		return
	}
	updated, found, err := db.TrackByID(ctx, track.ID)
	if err != nil || !found || updated.Root != "library" {
		t.Fatalf("library track: %+v %v", updated, err)
	}
	if format == "flac" {
		file := filepath.Join(roots.Library, updated.RelativePath)
		info, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		payload, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		replacement := filepath.Join(roots.Library, "remapped-inode")
		if err := os.WriteFile(replacement, payload, info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(replacement, info.ModTime(), info.ModTime()); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(replacement, file); err != nil {
			t.Fatal(err)
		}
	}
	file, err := library.OpenAudio(ctx, roots, updated)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	art, err := audio.EmbeddedArtwork(file)
	if webp {
		if err != nil || art.MIME != "image/png" || art.Width != 1 || art.Height != 1 {
			t.Fatalf("M4A cover must have native PNG encoding: %+v, %v", art, err)
		}
		want, _, err := image.Decode(bytes.NewReader(data))
		got, _, readErr := image.Decode(bytes.NewReader(art.Data))
		if err != nil || readErr != nil {
			t.Fatalf("could not decode the images: %v, %v", err, readErr)
		}
		rr, rg, rb, ra := want.At(0, 0).RGBA()
		gr, gg, gb, ga := got.At(0, 0).RGBA()
		if rr != gr || rg != gg || rb != gb || ra != ga {
			t.Fatal("lossless format conversion changed the image")
		}
		return
	}
	if err != nil || art.Width != 1000 || !bytes.Equal(art.Data, data) {
		t.Fatalf("embedded cover differs: %v", err)
	}
	if format == "flac" {
		draft, err := db.GetDraft(ctx, updated.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.PatchDraft(ctx, updated.ID, library.DraftPatch{TrackRevision: updated.Revision, Version: draft.Version, Set: library.Tags{"title": {"New draft"}}}); err != nil {
			t.Fatal(err)
		}
		if err := library.Scan(ctx, roots, db, audio.Probe); err != nil {
			t.Fatal(err)
		}
		scanned, found, err := db.TrackByID(ctx, updated.ID)
		if err != nil || !found || scanned.Revision != updated.Revision || scanned.FileDigest != updated.FileDigest || scanned.Stamp.Inode == updated.Stamp.Inode {
			t.Fatalf("scan after inode remap changed the track revision or lost identity: %+v %v", scanned, err)
		}
		draft, err = db.GetDraft(ctx, updated.ID)
		if err != nil || len(draft.Set["title"]) != 1 || draft.Set["title"][0] != "New draft" || draft.TrackRevision != updated.Revision {
			t.Fatalf("scan after inode remap changed the draft: %+v %v", draft, err)
		}
	}
	if updated.CoverID != coverID {
		t.Errorf("preview cover %q was correctly embedded but index used cover ID %q", coverID, updated.CoverID)
	}
}
