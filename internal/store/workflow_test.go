package store

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"willem/internal/library"
)

func workflowStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.UpdateScan(t.Context(), func(scan library.ScanWriter) error {
		for _, track := range []library.Track{
			{ID: "a", Root: "inbox", RelativePath: "one/first.flac", Revision: 1, Format: "FLAC", Writable: true, Tags: library.Tags{"title": {"Track One"}, "artist": {"Björk"}, "comment": {"original"}}},
			{ID: "b", Root: "inbox", RelativePath: "two/second.mp3", Revision: 1, Format: "MP3", Writable: true, Tags: library.Tags{"title": {"Track Two"}}},
			{ID: "c", Root: "library", RelativePath: "final.flac", Revision: 1, Format: "FLAC", Writable: true, Tags: library.Tags{"title": {"Track One"}, "artist": {"BJÖRK"}}},
		} {
			if err := scan.Mark(track); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestScopeCounts(t *testing.T) {
	s := workflowStore(t)
	ctx := t.Context()
	scope, err := s.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox", Format: "FLAC"}, All: true})
	if err != nil {
		t.Fatal(err)
	}
	if scope.Selected != 1 || scope.OutsideFilter != 0 {
		t.Fatalf("initial scope: %+v", scope)
	}
	result, err := s.EditScope(ctx, scope.ID, library.ScopeEdit{Include: []string{"b"}, Filter: &library.Query{View: "inbox", Format: "MP3"}})
	if err != nil || result.Selected != 2 || result.OutsideFilter != 1 {
		t.Fatalf("scope after filter changed: %+v, %v", result, err)
	}
}

func TestFreezeRejectsChangedScope(t *testing.T) {
	s := workflowStore(t)
	ctx := t.Context()
	query := library.Query{View: "inbox"}
	scope, err := s.CreateScope(ctx, library.Selection{Query: query, All: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE library_state SET generation=generation+1"); err != nil {
		t.Fatal(err)
	}
	err = s.FreezeScope(ctx, scope.ID, scope.Generation, func(library.TrackRevision) error {
		t.Error("visited a stale scope")
		return nil
	})
	if !errors.Is(err, library.ErrStale) {
		t.Fatalf("expected stale scope, got %v", err)
	}
}

func TestDraftPatchKeepsUntouchedFields(t *testing.T) {
	s := workflowStore(t)
	ctx := t.Context()
	first, err := s.PatchDraft(ctx, "a", library.DraftPatch{TrackRevision: 1, Set: library.Tags{"artist": {"Custom Artist"}}})
	if err != nil {
		t.Fatal(err)
	}
	scope, err := s.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, All: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.PatchScopeDrafts(ctx, scope.ID, library.DraftPatch{Set: library.Tags{"genre": {"Ambient"}}}); err != nil {
		t.Fatal(err)
	}
	a, err := s.GetDraft(ctx, "a")
	if err != nil || a.Set["artist"][0] != "Custom Artist" || a.Set["genre"][0] != "Ambient" || a.Version != first.Version+1 {
		t.Fatalf("lost override: %+v, %v", a, err)
	}
	b, err := s.GetDraft(ctx, "b")
	if err != nil || len(b.Set) != 1 || b.Set["genre"][0] != "Ambient" {
		t.Fatalf("bulk changed unexpected fields: %+v, %v", b, err)
	}
}

func TestPageLimitAndStableOrder(t *testing.T) {
	s := workflowStore(t)
	if _, err := s.db.Exec(`WITH RECURSIVE seq(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<100000)
		INSERT INTO tracks(id,root,relative_path,revision,format,tags,duration_ms,cover_id,writable,arrived_at,probe_error,size,modified_ns,device,inode)
		SELECT printf('bulk-%06d',n),'library',printf('%d.flac',n),1,'FLAC','{"title":["Same title"]}',0,'',1,'2026-11-18T00:00:00Z','',0,0,0,0 FROM seq`); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListTracks(t.Context(), library.Query{View: "library", Sort: "title"}, 99800, 1000)
	if err != nil || len(page.Items) != 100 || page.Total != 100001 {
		t.Fatalf("bad page, len=%d total=%d err=%v", len(page.Items), page.Total, err)
	}
	for i, item := range page.Items {
		if wanted := fmt.Sprintf("bulk-%06d", 99801+i); item.ID != wanted {
			t.Fatalf("tie order: %s want %s", item.ID, wanted)
		}
	}
}

func TestReviewAcrossRoots(t *testing.T) {
	s := workflowStore(t)
	tracks, err := s.Related(t.Context(), "a", "duplicates", 0, 100)
	if err != nil || len(tracks) != 1 || tracks[0].ID != "c" {
		t.Fatalf("duplicate comparison: %+v, %v", tracks, err)
	}
}

func TestSavedViewsRoundTrip(t *testing.T) {
	s := workflowStore(t)
	ctx := t.Context()
	created, err := s.SaveView(ctx, library.SavedView{Name: "To review", Query: library.Query{View: "inbox", Folder: "one", Sort: "review"}})
	if err != nil {
		t.Fatal(err)
	}
	views, err := s.Views(ctx)
	if err != nil || len(views) != 1 || views[0] != created {
		t.Fatalf("view did not round trip: %+v, %v", views, err)
	}
}
