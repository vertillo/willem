package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"willem/internal/audio"
	"willem/internal/changes"
	"willem/internal/library"
)

func TestIncrementalIndexAfterFullScan(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	inbox := t.TempDir()
	db, err := Open(filepath.Join(t.TempDir(), "willem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	payload, err := os.ReadFile("../audio/testdata/original.flac")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(inbox, "existing.flac"), payload, 0o600); err != nil {
		t.Fatal(err)
	}
	gate := make(chan struct{}, 1)
	gate <- struct{}{}
	source, writer := io.Pipe()
	defer source.Close()
	defer writer.Close()
	result := make(chan error, 1)
	go func() {
		_, err := library.UploadInbox(ctx, inbox, "uploaded.flac", source, db, gate)
		result <- err
	}()
	if _, err := io.Copy(writer, bytes.NewReader(payload)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	roots := library.Roots{Inbox: inbox, Library: t.TempDir(), Data: t.TempDir()}
	if err := library.ScanRoot(ctx, roots, db, audio.Probe, "inbox"); err != nil {
		t.Fatal(err)
	}
	<-gate
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	page, err := db.ListTracks(ctx, library.Query{View: "inbox"}, 0, 10)
	if err != nil || page.Total != 2 || page.Items[0].RelativePath != "uploaded.flac" || page.Items[1].RelativePath != "existing.flac" {
		t.Fatalf("scan and upload did not retain both tracks: %+v %v", page, err)
	}
}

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

func TestPreviewScopeIsolation(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, IDs: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	occupied := func(string) (bool, error) { return false, nil }
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
	if err != nil || preview.Total != 1 || preview.NeedsApproval != 1 || preview.Items[0].ID != "a" {
		t.Fatalf("preview escaped its scope: %+v %v", preview, err)
	}
	if err = db.ApprovePreview(ctx, preview.ID, "a", occupied); err != nil {
		t.Fatal(err)
	}
	current, err := db.Preview(ctx, preview.ID, 0, 30)
	if err != nil || current.Ready != 1 {
		t.Fatalf("could not approve without moving: %+v %v", current, err)
	}
	if _, err = db.ConfirmPreview(ctx, preview.ID, preview.Version); !errors.Is(err, library.ErrStale) {
		t.Fatalf("obsolete version accepted: %v", err)
	}
	job, err := db.ConfirmPreview(ctx, preview.ID, current.Version)
	if err != nil || job.Total != 1 {
		t.Fatalf("confirmation did not freeze scope: %+v %v", job, err)
	}
}

func TestInboxExplicitApprovalSurvivesReopen(t *testing.T) {
	ctx := t.Context()
	db := workflowStore(t)
	patch := library.DraftPatch{TrackRevision: 1, Set: library.Tags{"comment": {"draft"}}}
	if _, err := db.PatchDraft(ctx, "a", patch); err != nil {
		t.Fatal(err)
	}
	query := library.Query{View: "inbox"}
	checkStatus := func(index *Store, expected string) {
		t.Helper()
		result, err := index.ListTracks(ctx, query, 0, 100)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range result.Items {
			if item.ID == "a" {
				if item.Status != expected {
					t.Fatalf("status %q, want %q", item.Status, expected)
				}
				return
			}
		}
		t.Fatal("track missing")
	}
	checkStatus(db, "review")
	scope, err := db.CreateScope(ctx, library.Selection{Query: query, IDs: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	occupied := func(string) (bool, error) { return false, nil }
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.ApprovePreview(ctx, preview.ID, "a", occupied); err != nil {
		t.Fatal(err)
	}
	var file, name string
	var sequence int
	if err = db.db.QueryRow("PRAGMA database_list").Scan(&sequence, &name, &file); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	checkStatus(reopened, "ready")
	draft, err := reopened.GetDraft(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	patch.Version = draft.Version
	patch.Set["comment"] = []string{"revised"}
	if _, err = reopened.PatchDraft(ctx, "a", patch); err != nil {
		t.Fatal(err)
	}
	checkStatus(reopened, "review")
	preview, err = reopened.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
	if err != nil {
		t.Fatal(err)
	}
	if err = reopened.ApprovePreview(ctx, preview.ID, "a", occupied); err != nil {
		t.Fatal(err)
	}
	checkStatus(reopened, "ready")
	if _, err = reopened.db.ExecContext(ctx, "UPDATE tracks SET revision=revision+1 WHERE id='a'"); err != nil {
		t.Fatal(err)
	}
	checkStatus(reopened, "review")
}

func TestGroupScopeIncludesAllFolderTracks(t *testing.T) {
	s := workflowStore(t)
	ctx := t.Context()
	if err := s.UpdateScan(ctx, func(scan library.ScanWriter) error {
		for i := range 120 {
			id := fmt.Sprintf("track-%03d", i)
			if err := scan.Mark(library.Track{ID: id, Root: "inbox", RelativePath: "album/" + id + ".flac",
				Revision: 1, Format: "FLAC", Writable: true, Tags: library.Tags{"title": {id}}}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	group, err := s.CreateGroupScope(ctx, "track-000", "folder")
	if err != nil || group.Selected != 120 {
		t.Fatalf("folder scope truncated: %+v %v", group, err)
	}
}

func TestScopeDropsTracksMovedToAnotherRoot(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, All: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.db.ExecContext(ctx, "UPDATE tracks SET root='library' WHERE id='a'"); err != nil {
		t.Fatal(err)
	}
	page, err := db.ScopeTracks(ctx, scope.ID, 0, 30)
	if err != nil || page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != "b" {
		t.Fatalf("scope after move: %+v, %v", page, err)
	}
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, func(string) (bool, error) { return false, nil })
	if err != nil || preview.Total != 1 || preview.Items[0].ID != "b" {
		t.Fatalf("preview after move: %+v, %v", preview, err)
	}
}

func TestNextPreviewApprovalReturnsAbsolutePosition(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	if err := db.UpdateScan(ctx, func(scan library.ScanWriter) error {
		for i := range 32 {
			id := fmt.Sprintf("track-%03d", i)
			if err := scan.Mark(library.Track{ID: id, Root: "inbox", RelativePath: id + ".flac", Revision: 1, Format: "FLAC", Writable: true, Tags: library.Tags{"title": {id}, "artist": {"Test artist"}}}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, All: true})
	if err != nil {
		t.Fatal(err)
	}
	occupied := func(string) (bool, error) { return false, nil }
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.ApprovePreview(ctx, preview.ID, "track-029", occupied); err != nil {
		t.Fatal(err)
	}
	id, index, err := db.NextPreviewApproval(ctx, preview.ID, "track-029")
	if err != nil || id != "track-030" || index != 30 {
		t.Fatalf("next approval: %q at %d, %v", id, index, err)
	}
	id, index, err = db.NextPreviewApproval(ctx, preview.ID, "track-031")
	if err != nil || id != "track-000" || index != 0 {
		t.Fatalf("wrapped approval: %q at %d, %v", id, index, err)
	}
}

func TestCoverSettingsIgnoreLegacyByteLimit(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	defaults, err := db.Settings(ctx)
	if err != nil || defaults.DownloadedCoverMaxPixels != 600 {
		t.Fatalf("fresh settings: %+v %v", defaults, err)
	}
	if _, err := db.db.ExecContext(ctx, `INSERT INTO settings(slot,content) VALUES(1,'{"pattern":"{title}","providers":["Deezer"],"downloadedCoverMaxBytes":1024}')`); err != nil {
		t.Fatal(err)
	}
	settings, err := db.Settings(ctx)
	if err != nil || settings.Pattern != "{title}" || settings.DownloadedCoverMaxPixels != 600 {
		t.Fatalf("legacy settings: %+v %v", settings, err)
	}
	settings.DownloadedCoverMaxPixels = 1000
	if err = db.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	current, err := db.Settings(ctx)
	if err != nil || current.DownloadedCoverMaxPixels != 1000 {
		t.Fatalf("changed settings: %+v %v", current, err)
	}
	var hasLegacy int
	if err = db.db.QueryRowContext(ctx, "SELECT json_type(content,'$.downloadedCoverMaxBytes') IS NOT NULL FROM settings WHERE slot=1").Scan(&hasLegacy); err != nil || hasLegacy != 0 {
		t.Fatalf("obsolete byte limit persisted: %d %v", hasLegacy, err)
	}

}

func TestBulkEditScopeKeepsItsOriginalMembership(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	query := library.Query{View: "inbox"}
	original, err := db.CreateScope(ctx, library.Selection{Query: query, IDs: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	edit, err := db.CreateScope(ctx, library.Selection{Query: query, FromScope: original.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.EditScope(ctx, original.ID, library.ScopeEdit{Include: []string{"b"}}); err != nil {
		t.Fatal(err)
	}
	changed, err := db.PatchScopeDrafts(ctx, edit.ID, library.DraftPatch{Set: library.Tags{"genre": {"Ambient"}}})
	if err != nil || changed != 1 {
		t.Fatalf("edit reached %d tracks: %v", changed, err)
	}
	draft, err := db.GetDraft(ctx, "b")
	if err != nil || len(draft.Set) != 0 {
		t.Fatalf("newly added track was edited: %+v %v", draft, err)
	}
}

func TestChangingPatternInvalidatesOutstandingPreview(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, IDs: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	occupied := func(string) (bool, error) { return false, nil }
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.ApprovePreview(ctx, preview.ID, "a", occupied); err != nil {
		t.Fatal(err)
	}
	preview, err = db.Preview(ctx, preview.ID, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	settings := library.DefaultSettings
	settings.Pattern = "{album} - {title}"
	if err := db.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ConfirmPreview(ctx, preview.ID, preview.Version); !errors.Is(err, library.ErrStale) {
		t.Fatalf("outdated destination still confirmed: %v", err)
	}
}

func TestInboxStatusTracksMoveIssuesAndFilterMembership(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	query := library.Query{View: "inbox"}
	scope, err := db.CreateScope(ctx, library.Selection{Query: query, IDs: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	occupied := func(string) (bool, error) { return false, nil }
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.ApprovePreview(ctx, preview.ID, "a", occupied); err != nil {
		t.Fatal(err)
	}
	readyQuery := library.Query{View: "inbox", Status: "ready"}
	got, err := db.ListTracks(ctx, readyQuery, 0, 1)
	if err != nil || len(got.Items) != 1 || got.Items[0].ID != "a" {
		t.Fatalf("approved row: %+v, %v", got, err)
	}
	got, err = db.ListTracks(ctx, library.Query{View: "inbox", MoveIssues: true}, 0, 1)
	if err != nil || len(got.Items) != 1 || got.Items[0].ID != "b" {
		t.Fatalf("the missing artist should be a move issue: %+v, %v", got, err)
	}
}

func TestInboxStatusRespondsToAnExternalCollision(t *testing.T) {
	root := t.TempDir()
	db, err := OpenWithRoots(filepath.Join(t.TempDir(), "willem.db"), library.Roots{Library: root})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	track := library.Track{ID: "a", Root: "inbox", RelativePath: "first.flac", Revision: 1, Format: "FLAC", Writable: true,
		Tags: library.Tags{"title": {"Track One"}, "artist": {"Björk"}}}
	if err = db.UpdateScan(ctx, func(scan library.ScanWriter) error { return scan.Mark(track) }); err != nil {
		t.Fatal(err)
	}
	query := library.Query{View: "inbox", Status: "ready"}
	page, err := db.ListTracks(ctx, query, 0, 1)
	if err != nil || page.Total != 0 {
		t.Fatalf("unapproved list: %+v %v", page, err)
	}
	scope, err := db.CreateScope(ctx, library.Selection{Query: query, IDs: []string{"a"}})
	if err != nil || scope.OutsideFilter != 1 {
		t.Fatalf("unapproved scope: %+v %v", scope, err)
	}
	preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, func(string) (bool, error) { return false, nil })
	if err != nil {
		t.Fatal(err)
	}
	if err = db.ApprovePreview(ctx, preview.ID, "a", func(string) (bool, error) { return false, nil }); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(root, "Björk - Track One.flac")
	if err = os.WriteFile(destination, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	blocked, err := db.ListTracks(ctx, library.Query{View: "inbox", Status: "blocked"}, 0, 1)
	if err != nil || blocked.Total != 1 || blocked.Items[0].StatusReason == "" {
		t.Fatalf("external collision was not shown: %+v, %v", blocked, err)
	}
	if changed, err := db.Scope(ctx, scope.ID); err != nil || changed.OutsideFilter != 1 {
		t.Fatalf("collision did not change scope membership: %+v, %v", changed, err)
	}
	if err = os.Remove(destination); err != nil {
		t.Fatal(err)
	}
	page, err = db.ListTracks(ctx, query, 0, 1)
	if err != nil || page.Total != 1 || page.Items[0].Status != "ready" {
		t.Fatalf("removing the collision should restore readiness: %+v, %v", page, err)
	}
	if changed, err := db.Scope(ctx, scope.ID); err != nil || changed.OutsideFilter != 0 {
		t.Fatalf("removing the collision did not restore scope membership: %+v, %v", changed, err)
	}
}

func TestPreviewAndInboxShowCurrentFilesystemBlockers(t *testing.T) {
	inbox, music := t.TempDir(), t.TempDir()
	source := filepath.Join(inbox, "track.flac")
	if err := os.WriteFile(source, []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}
	db, err := OpenWithRoots(filepath.Join(t.TempDir(), "willem.db"), library.Roots{Inbox: inbox, Library: music})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := t.Context()
	track := library.Track{ID: "track", Root: "inbox", RelativePath: "track.flac", Revision: 1, Writable: true,
		Stamp: library.Stamp(info), Tags: library.Tags{"title": {"Title"}, "artist": {"Artist"}}}
	if err = db.UpdateScan(ctx, func(scan library.ScanWriter) error { return scan.Mark(track) }); err != nil {
		t.Fatal(err)
	}
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, All: true})
	if err != nil {
		t.Fatal(err)
	}
	occupied := func(path string) (bool, error) { return changes.DestinationOccupied(music, path) }
	check := func(issueCode string) {
		t.Helper()
		page, err := db.ListTracks(ctx, library.Query{View: "inbox", Status: "blocked"}, 0, 1)
		if err != nil || page.Total != 1 || page.Items[0].StatusReason == "" {
			t.Fatalf("no blocker from filesystem: %+v %v", page, err)
		}
		preview, err := db.CreatePreview(ctx, changes.PreviewRequest{ScopeID: scope.ID, Operation: changes.Move}, occupied)
		if err != nil || preview.Blocked != 1 || len(preview.Items) != 1 {
			t.Fatalf("preview did not show a blocker: %+v %v", preview, err)
		}
		for _, issue := range preview.Items[0].Errors {
			if issue.Code == issueCode && issue.Message == page.Items[0].StatusReason {
				return
			}
		}
		t.Fatalf("preview and Inbox disagree: %+v %q", preview.Items[0].Errors, page.Items[0].StatusReason)
	}
	if err = os.Remove(music); err != nil {
		t.Fatal(err)
	}
	check("DESTINATION_UNAVAILABLE")
	if err = os.Mkdir(music, 0o700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(source, []byte("different"), 0o600); err != nil {
		t.Fatal(err)
	}
	check("SOURCE_UNAVAILABLE")
}

func TestFilteredSelectionPreservesOutsideTracks(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, IDs: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	filter := library.Query{View: "inbox", Format: "MP3"}
	enabled := true
	scope, err = db.EditScope(ctx, scope.ID, library.ScopeEdit{Filter: &filter, SelectMatching: &enabled})
	if err != nil || scope.Selected != 2 || scope.OutsideFilter != 1 {
		t.Fatalf("add results: %+v %v", scope, err)
	}
	enabled = false
	scope, err = db.EditScope(ctx, scope.ID, library.ScopeEdit{Filter: &filter, SelectMatching: &enabled})
	if err != nil || scope.Selected != 1 || scope.OutsideFilter != 1 {
		t.Fatalf("remove results: %+v %v", scope, err)
	}
	result, err := db.ScopeTracks(ctx, scope.ID, 0, 2)
	if err != nil || len(result.Items) != 1 || result.Items[0].ID != "a" {
		t.Fatalf("remaining tracks: %+v %v", result, err)
	}
}

func TestSelectedTrackQuery(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	scope, err := db.CreateScope(ctx, library.Selection{Query: library.Query{View: "inbox"}, All: true})
	if err != nil {
		t.Fatal(err)
	}
	var query library.Query
	if err := json.Unmarshal([]byte(fmt.Sprintf(`{"view":"inbox","search":"Track","sort":"title","selectedScope":%q}`, scope.ID)), &query); err != nil {
		t.Fatal(err)
	}
	page, err := db.ListTracks(ctx, query, 1, 1)
	if err != nil || page.Total != 2 || len(page.Items) != 1 || page.Items[0].ID != "b" {
		t.Fatalf("expected selected track on the next page: %+v, %v", page, err)
	}
	query.Search = "One"
	page, err = db.ListTracks(ctx, query, 0, 1)
	if err != nil || page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != "a" {
		t.Fatalf("expected only the selected search match: %+v, %v", page, err)
	}
	query.Search = "Track"
	if _, err := db.EditScope(ctx, scope.ID, library.ScopeEdit{Exclude: []string{"a"}}); err != nil {
		t.Fatal(err)
	}
	page, err = db.ListTracks(ctx, query, 0, 1)
	if err != nil || page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != "b" {
		t.Fatalf("unselected track stayed in the result: %+v, %v", page, err)
	}
}

func TestColumnSortAcrossTrackPages(t *testing.T) {
	db := workflowStore(t)
	ctx := t.Context()
	if err := db.UpdateScanRoot(ctx, "library", func(scan library.ScanWriter) error {
		for _, test := range []struct {
			id, year, format string
			length           int64
		}{{"a", "2020", "MP3", 120000}, {"b", "2020", "FLAC", 90000}, {"c", "", "MP3", 0}, {"d", "1999", "M4A", 150000}} {
			track := library.Track{ID: "lib-" + test.id, Root: "library", RelativePath: test.id + ".flac", Revision: 1, Format: test.format, DurationMS: test.length, Tags: library.Tags{"year": {test.year}}}
			if err := scan.Mark(track); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		key, direction, order string
	}{
		{"year", "asc", "dabc"}, {"year", "desc", "abdc"},
		{"duration", "asc", "badc"}, {"duration", "desc", "dabc"},
		{"title", "desc", "dcba"},
		{"format", "asc", "bdac"}, {"format", "desc", "acdb"},
	} {
		for i := range len(test.order) {
			page, err := db.ListTracks(ctx, library.Query{View: "library", Sort: test.key, Direction: test.direction}, i, 1)
			if err != nil || len(page.Items) != 1 || page.Items[0].ID != "lib-"+test.order[i:i+1] {
				t.Fatalf("%s %s page %d: %+v %v", test.key, test.direction, i, page, err)
			}
		}
	}
}
