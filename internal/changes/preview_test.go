package changes

import (
	"slices"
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

func TestCandidateReplacesManagedTagsWithManualPrecedence(t *testing.T) {
	track := exampleTrack()
	track.Tags["genre"] = []string{"Old genre"}
	track.Tags["private"] = []string{"Keep"}
	draft := library.Draft{
		CandidateID: "spotify/recording/album", Provider: "Spotify",
		CandidateTags: library.Tags{"title": {"Spotify title"}, "artist": {"Spotify artist"}, "genre": {" "}, "album": {"Release"}},
		Set:           library.Tags{"artist": {"My artist"}},
		Clear:         []string{"album"},
	}
	item := BuildItem(track, draft, Move, "{artist} - {title}", "")
	if item.After.RelativePath != "My artist - Spotify title.flac" ||
		!slices.Equal(item.After.Tags["private"], []string{"Keep"}) ||
		!slices.Contains(item.Edit.Clear, "comment") || !slices.Contains(item.Edit.Clear, "genre") ||
		len(item.After.Tags["genre"]) != 0 || len(item.After.Tags["album"]) != 0 {
		t.Fatalf("unexpected replacement: %+v", item)
	}
	draft.CandidateID = "other/recording/album"
	draft.CandidateTags = library.Tags{"title": {"Other title"}, "albumartist": {"Other artist"}}
	item = BuildItem(track, draft, Move, "{artist} - {title}", "")
	if item.After.RelativePath != "My artist - Other title.flac" || len(item.After.Tags["album"]) != 0 {
		t.Fatalf("old candidate carried over or override lost: %+v", item)
	}
}
