package jobs_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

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

func TestApplyCandidateKeepsOverrides(t *testing.T) {
	_, db, scope := searchIndex(t)
	defer db.Close()
	draft, err := db.PatchDraft(t.Context(), "track", library.DraftPatch{TrackRevision: 1, Set: library.Tags{"title": {"Manual Title"}}})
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
	item := matching.RankedCandidate{Candidate: providers.Candidate{Source: "Deezer", RecordingID: "picked", Tags: library.Tags{"title": {"Other Title"}, "album": {"New album"}}}}
	if err = db.CompleteSearchTrack(t.Context(), job.ID, "track", 1, []matching.RankedCandidate{item}, nil); err != nil {
		t.Fatal(err)
	}
	after, err := db.PickCandidate(t.Context(), "track", job.ID, item.Candidate.Key(), 1, draft.Version)
	if err != nil || after.Set["title"][0] != "Manual Title" || after.CandidateTags["album"][0] != "New album" || after.ApprovedRevision != 0 {
		t.Fatalf("selection failed or lost manual override: %+v, %v", after, err)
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
	if err := db.SaveSettings(ctx, library.Settings{Pattern: "{title}", Providers: []string{"MusicBrainz"}}); err != nil {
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
		Source: "Spotify", RecordingID: "4WKGd7naDX5LV3YhNA57e9",
		Tags: library.Tags{"title": {"Spotify-only value"}, "artist": {"Catalog Artist"}, "album": {"Live"}},
	}}, nil
}

type localCatalog struct {
	providerResult
	t *testing.T
}

func (p localCatalog) Search(_ context.Context, query providers.Query) ([]providers.Candidate, error) {
	if query.Track != "Local Title" || query.Text != "Refined lookup" || query.Artist != "" {
		p.t.Errorf("independent catalog received a nonlocal query: %+v", query)
	}
	return []providers.Candidate{
		{Source: "Deezer", RecordingID: "studio", Tags: library.Tags{"title": {"Local Title"}, "album": {"Studio"}}},
		{Source: "Deezer", RecordingID: "live", Tags: library.Tags{"title": {"Local Title"}, "album": {"Live"}}},
	}, nil
}

func TestSpotifyLinkFindsWritableCatalogCandidates(t *testing.T) {
	_, db, scope := searchIndex(t)
	defer db.Close()
	ctx := t.Context()
	search := jobs.NewSearch(ctx, db, map[string]providers.Provider{
		"Spotify": spotifyRecording{}, "Deezer": localCatalog{t: t},
	}, nil)
	job, err := search.Start(ctx, jobs.SearchRequest{
		ScopeID: scope.ID, Generation: scope.Generation, Mode: "single",
		SourceURL: "https://open.spotify.com/track/4WKGd7naDX5LV3YhNA57e9", Query: "Refined lookup",
	})
	if err != nil {
		t.Fatal(err)
	}
	search.Wait()
	result, err := db.SearchResults(ctx, job.ID, "track", 0, 10)
	if err != nil || len(result.Items) != 3 || result.Items[0].Candidate.Source != "Spotify" || result.Items[1].Candidate.RecordingID != "live" {
		t.Fatalf("expected Spotify reference and the matching version first: %+v, %v", result, err)
	}
	if _, err = db.PickCandidate(ctx, "track", job.ID, result.Items[0].Candidate.Key(), 1, 0); !errors.Is(err, library.ErrInvalid) {
		t.Fatalf("Spotify reference was selectable: %v", err)
	}
	draft, err := db.GetDraft(ctx, "track")
	if err != nil || draft.CandidateID != "" {
		t.Fatalf("search selected a proposal: %+v, %v", draft, err)
	}
	for _, row := range result.Items[1:] {
		if row.Candidate.RecordingID != "studio" {
			continue
		}
		draft, err = db.PickCandidate(ctx, "track", job.ID, row.Candidate.Key(), 1, draft.Version)
		if err != nil || draft.Provider != "Deezer" || draft.CandidateTags["album"][0] != "Studio" || draft.ApprovedRevision != 0 {
			t.Fatalf("expected independent unapproved draft: %+v, %v", draft, err)
		}
		return
	}
	t.Fatal("studio version missing")
}
