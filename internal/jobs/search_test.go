package jobs_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"willem/internal/changes"
	"willem/internal/jobs"
	"willem/internal/library"
	"willem/internal/matching"
	"willem/internal/providers"
	"willem/internal/store"
)

type providerResult struct {
	failure bool
	err     error
}

func (p providerResult) Search(context.Context, providers.Query) ([]providers.Candidate, error) {
	if p.err != nil {
		return nil, p.err
	}
	if p.failure {
		return nil, errors.New("provider down: willem-credential-sentinel")
	}
	return []providers.Candidate{{Source: "Deezer", RecordingID: "catalog-id", Tags: library.Tags{"title": {"Catalog Title"}}}}, nil
}
func (p providerResult) Release(context.Context, string) (providers.Release, error) {
	return providers.Release{}, errors.New("release unavailable")
}

func searchIndex(t *testing.T) (string, *store.Store, library.Scope) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "willem.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	err = db.UpdateScan(t.Context(), func(sc library.ScanWriter) error {
		return sc.Mark(library.Track{ID: "track", Root: "inbox", RelativePath: "file.flac", Format: "FLAC", Revision: 1, Tags: library.Tags{"title": {"Local Title"}}})
	})
	if err != nil {
		t.Fatal(err)
	}
	scope, err := db.CreateScope(t.Context(), library.Selection{Query: library.Query{View: "inbox"}, All: true})
	if err != nil {
		t.Fatal(err)
	}
	return path, db, scope
}

func TestSearchContinuesAfterProviderFailure(t *testing.T) {
	_, db, scope := searchIndex(t)
	defer db.Close()
	search := jobs.NewSearch(t.Context(), db, map[string]providers.Provider{"MusicBrainz": providerResult{failure: true}, "Deezer": providerResult{}}, nil)
	job, err := search.Start(t.Context(), jobs.SearchRequest{ScopeID: scope.ID, Generation: scope.Generation, Mode: "single"})
	if err != nil {
		t.Fatal(err)
	}
	search.Wait()
	results, err := db.SearchResults(t.Context(), job.ID, "track", 0, 10)
	if err != nil || len(results.Items) != 1 || results.Items[0].Candidate.Source != "Deezer" || results.Sources["MusicBrainz"] != "unavailable" {
		t.Fatalf("search failed to keep successful results: %+v, %v", results, err)
	}
}

func TestSearchDistinguishesTimeoutAndRateLimit(t *testing.T) {
	for name, source := range map[string]error{
		"timed out":    context.DeadlineExceeded,
		"rate limited": providers.HTTPError{Status: 429},
	} {
		t.Run(name, func(t *testing.T) {
			_, db, scope := searchIndex(t)
			defer db.Close()
			ctx := t.Context()
			search := jobs.NewSearch(ctx, db, map[string]providers.Provider{
				"MusicBrainz": providerResult{err: source}, "Deezer": providerResult{},
			}, nil)
			job, err := search.Start(ctx, jobs.SearchRequest{ScopeID: scope.ID, Generation: scope.Generation, Mode: "single"})
			if err != nil {
				t.Fatal(err)
			}
			search.Wait()
			result, err := db.SearchResults(ctx, job.ID, "track", 0, 10)
			if err != nil || result.Sources["MusicBrainz"] != name || len(result.Items) != 1 || result.Items[0].Candidate.Source != "Deezer" {
				t.Fatalf("unexpected results: %+v, %v", result, err)
			}
		})
	}
}

func TestSearchResumeKeepsResults(t *testing.T) {
	path, db, scope := searchIndex(t)
	job, err := db.CreateSearch(t.Context(), jobs.SearchRequest{ScopeID: scope.ID, Generation: scope.Generation, Mode: "single"})
	if err != nil {
		t.Fatal(err)
	}
	before := []matching.RankedCandidate{{Candidate: providers.Candidate{RecordingID: "already-searched", Source: "Deezer"}}}
	if err = db.CompleteSearchTrack(t.Context(), job.ID, "track", 1, before, nil); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	search := jobs.NewSearch(t.Context(), db, map[string]providers.Provider{"Deezer": providerResult{}}, nil)
	if err = search.Resume(t.Context()); err != nil {
		t.Fatal(err)
	}
	search.Wait()
	results, err := db.SearchResults(t.Context(), job.ID, "track", 0, 10)
	if err != nil || len(results.Items) != 1 || results.Items[0].Candidate.RecordingID != "already-searched" {
		t.Fatalf("completed checkpoint was lost: %+v, %v", results, err)
	}
}

func TestApplyCandidateRestoresMatch(t *testing.T) {
	_, db, scope := searchIndex(t)
	defer db.Close()
	draft, err := db.PatchDraft(t.Context(), "track", library.DraftPatch{TrackRevision: 1, Set: library.Tags{"title": {"Manual Title"}}, Clear: []string{"album"}, KeepOriginalCover: true})
	if err != nil {
		t.Fatal(err)
	}
	scope, err = db.EditScope(t.Context(), scope.ID, library.ScopeEdit{})
	if err != nil {
		t.Fatal(err)
	}
	job, err := db.CreateSearch(t.Context(), jobs.SearchRequest{ScopeID: scope.ID, Generation: scope.Generation, Mode: "single"})
	if err != nil {
		t.Fatal(err)
	}
	item := matching.RankedCandidate{Candidate: providers.Candidate{Source: "Deezer", RecordingID: "picked", Tags: library.Tags{"title": {"Other Title"}, "album": {"New album"}}, ArtworkURL: "https://e-cdns-images.dzcdn.net/images/cover/example"}}
	if err = db.CompleteSearchTrack(t.Context(), job.ID, "track", 1, []matching.RankedCandidate{item}, nil); err != nil {
		t.Fatal(err)
	}
	replacement := "manual-cover"
	for _, choice := range []string{"different match", "same match"} {
		after, err := db.PickCandidate(t.Context(), "track", job.ID, item.Candidate.Key(), 1, draft.Version)
		if err != nil || len(after.Set) != 0 || len(after.Clear) != 0 || after.KeepOriginalCover ||
			after.CoverID != nil || after.CatalogCover == nil || after.CatalogCover.URL != item.Candidate.ArtworkURL ||
			after.CandidateTags["album"][0] != "New album" || after.ApprovedRevision != 0 {
			t.Fatalf("%s did not reset the draft: %+v, %v", choice, after, err)
		}
		if choice == "different match" {
			draft, err = db.PatchDraft(t.Context(), "track", library.DraftPatch{TrackRevision: 1, Version: after.Version, Set: library.Tags{"title": {"Changed Again"}}, Clear: []string{"album"}, CoverID: &replacement})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestFingerprintSerial(t *testing.T) {
	_, db, scope := searchIndex(t)
	defer db.Close()
	probes := 0
	search := jobs.NewSearch(t.Context(), db, map[string]providers.Provider{"Deezer": providerResult{}}, func(ctx context.Context, track library.Track) ([]providers.Candidate, error) {
		probes++
		return []providers.Candidate{{Source: "AcoustID", RecordingID: "fingerprint", Tags: library.Tags{"title": {"Local Title"}}}}, nil
	})
	job, err := search.Start(t.Context(), jobs.SearchRequest{ScopeID: scope.ID, Generation: scope.Generation, Mode: "single", Fingerprint: true})
	if err != nil {
		t.Fatal(err)
	}
	search.Wait()
	results, err := db.SearchResults(t.Context(), job.ID, "track", 0, 10)
	if err != nil || probes != 1 || len(results.Items) != 2 || results.Items[0].Candidate.RecordingID != "fingerprint" {
		t.Fatalf("fingerprint was not incorporated into one completed work item: probes=%d %+v, %v", probes, results, err)
	}
}

func TestOperationalLogsRedactSecrets(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	t.Run("provider failure", TestSearchContinuesAfterProviderFailure)
	if !bytes.Contains(output.Bytes(), []byte(`"event":"provider_lookup"`)) ||
		!bytes.Contains(output.Bytes(), []byte(`"provider":"MusicBrainz"`)) ||
		bytes.Contains(output.Bytes(), []byte("willem-credential-sentinel")) {
		t.Fatalf("unexpected operational logs: %s", output.Bytes())
	}
}

func TestSearchCacheExpirationPreservesJob(t *testing.T) {
	_, db, scope := searchIndex(t)
	defer db.Close()
	search := jobs.NewSearch(t.Context(), db, map[string]providers.Provider{"Deezer": providerResult{}}, nil)
	job, err := search.Start(t.Context(), jobs.SearchRequest{ScopeID: scope.ID, Generation: scope.Generation, Mode: "single"})
	if err != nil {
		t.Fatal(err)
	}
	search.Wait()
	if err := db.PruneSearchCache(t.Context(), time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	result, err := db.SearchResults(t.Context(), job.ID, "track", 0, 10)
	if err != nil || result.Total != 0 {
		t.Fatalf("expired cache survived: %+v, %v", result, err)
	}
	current, err := db.Job(t.Context(), job.ID)
	if err != nil || current.Status != "complete" {
		t.Fatalf("cache cleanup modified job history: %+v, %v", current, err)
	}
}

func TestDirectLinkDoesNotFallBackWhenProviderIsDisabled(t *testing.T) {
	_, db, scope := searchIndex(t)
	defer db.Close()
	ctx := t.Context()
	if err := db.SaveSettings(ctx, library.Settings{Pattern: library.DefaultSettings.Pattern, Providers: []string{"MusicBrainz"}}); err != nil {
		t.Fatal(err)
	}
	search := jobs.NewSearch(ctx, db, map[string]providers.Provider{"Deezer": providerResult{}, "MusicBrainz": providerResult{}},
		func(context.Context, library.Track) ([]providers.Candidate, error) {
			t.Error("a direct link started fingerprint fallback")
			return nil, nil
		})
	job, err := search.Start(ctx, jobs.SearchRequest{ScopeID: scope.ID, Generation: scope.Generation, Mode: "single", SourceURL: "https://www.deezer.com/track/123"})
	if err != nil {
		t.Fatal(err)
	}
	search.Wait()
	result, err := db.SearchResults(ctx, job.ID, "track", 0, 10)
	if err != nil || len(result.Items) != 0 || result.Sources["Deezer"] != "disabled" {
		t.Fatalf("unexpected direct result: %+v, %v", result, err)
	}
}

type bandcampLinkResult struct {
	providerResult
	t *testing.T
}

func (p bandcampLinkResult) Search(context.Context, providers.Query) ([]providers.Candidate, error) {
	p.t.Error("text search called the direct-only Bandcamp provider")
	return nil, nil
}

func (p bandcampLinkResult) Recording(_ context.Context, id string) ([]providers.Candidate, error) {
	if id == "https://demo.bandcamp.com/track/missing" {
		return nil, providers.ErrBandcampMetadata
	}
	return []providers.Candidate{{
		Source: providers.BandcampSource, RecordingID: id, Tags: library.Tags{"title": {"Local Title"}},
	}}, nil
}

func TestBandcampIsAvailableOnlyForDirectLinks(t *testing.T) {
	for _, tc := range []struct {
		name, url, status string
		wantCandidates    int
	}{
		{name: "text search", wantCandidates: 1},
		{name: "explicit Bandcamp link", url: "https://demo.bandcamp.com/track/local", status: "available", wantCandidates: 1},
		{name: "missing metadata", url: "https://demo.bandcamp.com/track/missing", status: "metadata missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, db, scope := searchIndex(t)
			defer db.Close()
			search := jobs.NewSearch(t.Context(), db, map[string]providers.Provider{
				providers.BandcampSource: bandcampLinkResult{t: t}, "Deezer": providerResult{},
			}, nil)
			job, err := search.Start(t.Context(), jobs.SearchRequest{
				ScopeID: scope.ID, Generation: scope.Generation, Mode: "single", SourceURL: tc.url,
			})
			if err != nil {
				t.Fatal(err)
			}
			search.Wait()
			results, err := db.SearchResults(t.Context(), job.ID, "track", 0, 10)
			if err != nil || len(results.Items) != tc.wantCandidates || results.Sources[providers.BandcampSource] != tc.status {
				t.Fatalf("unexpected results %+v, error %v", results, err)
			}
		})
	}
}

type deezerAlbumSearch struct {
	providerResult
	rows []providers.Candidate
	fail bool
}

func (p deezerAlbumSearch) Search(context.Context, providers.Query) ([]providers.Candidate, error) {
	return p.rows, nil
}

func (p deezerAlbumSearch) SearchAlbums(_ context.Context, query providers.Query) ([]providers.Candidate, error) {
	if query.Text != "project one love is not enough" || p.fail {
		return nil, providers.ErrUnavailable
	}
	return []providers.Candidate{{Source: "Deezer", ReleaseID: "1121323762"}}, nil
}

func (p deezerAlbumSearch) Release(_ context.Context, id string) (providers.Release, error) {
	return providers.Release{Tracks: []providers.Candidate{{
		Source: "Deezer", ReleaseID: id, RecordingID: "project-one",
		Tags: library.Tags{"title": {"Love Is Not Enough"}, "artist": {"Project One"}},
	}}}, nil
}

func TestDeezerAlbumFallback(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []providers.Candidate
		fail bool
		want string
	}{
		{name: "track search empty", want: "project-one"},
		{name: "keep useful track result", rows: []providers.Candidate{{Source: "Deezer", RecordingID: "useful", Tags: library.Tags{"title": {"Local Title"}}}}, want: "useful"},
		{name: "keep track result on album search failure", rows: []providers.Candidate{{Source: "Deezer", RecordingID: "weak", Tags: library.Tags{"title": {"Unrelated"}}}}, fail: true, want: "weak"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, db, scope := searchIndex(t)
			defer db.Close()
			ctx := t.Context()
			search := jobs.NewSearch(ctx, db, map[string]providers.Provider{"Deezer": deezerAlbumSearch{rows: tc.rows, fail: tc.fail}}, nil)
			job, err := search.Start(ctx, jobs.SearchRequest{ScopeID: scope.ID, Generation: scope.Generation, Mode: "single", Query: "project one love is not enough"})
			if err != nil {
				t.Fatal(err)
			}
			search.Wait()
			result, err := db.SearchResults(ctx, job.ID, "track", 0, 10)
			if err != nil || len(result.Items) != 1 || result.Items[0].Candidate.RecordingID != tc.want {
				t.Fatalf("unexpected results: %+v, %v", result, err)
			}
		})
	}
}

type spotifyRecording struct{ providerResult }

func (spotifyRecording) Recording(context.Context, string) ([]providers.Candidate, error) {
	return []providers.Candidate{{
		Source: "Spotify", RecordingID: "4WKGd7naDX5LV3YhNA57e9", ArtworkURL: "https://i.scdn.co/image/test",
		Tags: library.Tags{"title": {"Spotify-only value"}, "artist": {"Catalog Artist"}, "album": {"Live"}},
	}}, nil
}

func TestSpotifyLinkSelectsTheSpotifyEdition(t *testing.T) {
	_, db, scope := searchIndex(t)
	defer db.Close()
	ctx := t.Context()
	search := jobs.NewSearch(ctx, db, map[string]providers.Provider{
		"Spotify": spotifyRecording{}, "Deezer": providerResult{},
	}, nil)
	job, err := search.Start(ctx, jobs.SearchRequest{
		ScopeID: scope.ID, Generation: scope.Generation, Mode: "single",
		SourceURL: "https://open.spotify.com/track/4WKGd7naDX5LV3YhNA57e9",
	})
	if err != nil {
		t.Fatal(err)
	}
	search.Wait()
	result, err := db.SearchResults(ctx, job.ID, "track", 0, 10)
	if err != nil || len(result.Items) != 1 || result.Items[0].Candidate.Source != "Spotify" {
		t.Fatalf("expected Spotify edition: %+v, %v", result, err)
	}
	draft, err := db.PickCandidate(ctx, "track", job.ID, result.Items[0].Candidate.Key(), 1, 0)
	if err != nil || draft.Provider != "Spotify" || draft.CandidateTags["album"][0] != "Live" || draft.ApprovedRevision != 0 {
		t.Fatalf("expected an unapproved Spotify draft: %+v, %v", draft, err)
	}
	track, _, err := db.TrackByID(ctx, "track")
	if err != nil {
		t.Fatal(err)
	}
	item := changes.BuildItem(track, draft, changes.Move, "{artist} - {title}", "")
	if !slices.ContainsFunc(item.Errors, func(issue changes.Issue) bool { return issue.Code == "COVER_PENDING" }) {
		t.Fatalf("cover preparation did not block approval: %+v", item.Errors)
	}
	failed, err := db.SetCandidateArtwork(ctx, draft, "", "Download failed.")
	if err != nil || failed.CatalogCover.Error != "Download failed." {
		t.Fatalf("failed download was not retained: %+v, %v", failed, err)
	}
	if _, err = db.SetCandidateArtwork(ctx, draft, "late", ""); !errors.Is(err, library.ErrStale) {
		t.Fatalf("obsolete download was accepted: %v", err)
	}
	retried, err := db.SetCandidateArtwork(ctx, failed, "prepared", "")
	if err != nil || retried.EffectiveCoverID() == nil || *retried.EffectiveCoverID() != "prepared" {
		t.Fatalf("retry did not install the cover: %+v, %v", retried, err)
	}
	kept, err := db.PatchDraft(ctx, "track", library.DraftPatch{TrackRevision: 1, Version: retried.Version, KeepOriginalCover: true})
	if err != nil || kept.CatalogCover != nil || kept.EffectiveCoverID() != nil {
		t.Fatalf("keeping the original failed: %+v, %v", kept, err)
	}
	if _, err = db.SetCandidateArtwork(ctx, failed, "late", ""); !errors.Is(err, library.ErrStale) {
		t.Fatalf("late download overwrote the manual cover choice: %v", err)
	}
}
