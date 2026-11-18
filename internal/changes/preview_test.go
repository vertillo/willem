package changes

import (
	"testing"

	"willem/internal/library"
)

func exampleTrack() library.Track {
	return library.Track{ID: "track", Root: "inbox", RelativePath: "album/file.flac", Revision: 7, Format: "FLAC", Writable: true,
		Tags: library.Tags{"artist": {"Artist"}, "title": {"Title"}, "comment": {"original"}}}
}

func TestApprovalRevision(t *testing.T) {
	track := exampleTrack()
	draft := library.Draft{TrackID: track.ID, TrackRevision: 7, ApprovedRevision: 7}
	if got := BuildItem(track, draft, "move", "{artist} - {title}", "New Name"); !got.Ready() || got.After.RelativePath != "New Name.flac" {
		t.Fatalf("rename lost approval or extension: %+v", got)
	}
	draft.Apply(library.DraftPatch{Set: library.Tags{"title": {"Manual title"}}})
	if got := BuildItem(track, draft, "move", "{artist} - {title}", ""); got.Ready() || !got.NeedsApproval() {
		t.Fatalf("edited draft remained ready: %+v", got)
	}
	if got := BuildItem(track, draft, "move", "{artist} - {title}", ""); got.BulkApprovable() {
		t.Fatal("manual edit eligible for bulk approval")
	}
}

func TestPatternAndCollisions(t *testing.T) {
	for _, pattern := range []string{"../{title}", "{unknown}", "{album", ""} {
		if ValidatePattern(pattern) == nil {
			t.Fatalf("accepted invalid pattern %q", pattern)
		}
	}
	track := exampleTrack()
	track.Tags["artist"] = []string{"A/B"}
	item := BuildItem(track, library.Draft{}, "move", "{artist} - {title}", "")
	if item.After.RelativePath != "A–B - Title.flac" {
		t.Fatalf("unsafe filename: %s", item.After.RelativePath)
	}
	item.AddCollision()
	if item.NeedsApproval() || item.Ready() {
		t.Fatal("collision did not block individual approval")
	}
}
