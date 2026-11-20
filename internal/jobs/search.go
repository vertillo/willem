package jobs

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"willem/internal/library"
	"willem/internal/matching"
	"willem/internal/providers"
)

type SearchRequest struct {
	ScopeID     string `json:"scopeId"`
	Generation  int64  `json:"generation"`
	Mode        string `json:"mode"`
	Query       string `json:"query"`
	SourceURL   string `json:"sourceUrl,omitempty"`
	Fingerprint bool   `json:"fingerprint"`
}

type SearchEntry struct {
	TrackID  string
	Revision int64
}

type SearchResult struct {
	Items   []matching.RankedCandidate `json:"items"`
	Sources map[string]string          `json:"sources"`
	Total   int                        `json:"total"`
}

type SearchStore interface {
	Store
	CreateSearch(context.Context, SearchRequest) (Job, error)
	SearchRequest(context.Context, string) (SearchRequest, error)
	NextSearchTrack(context.Context, string) (SearchEntry, bool, error)
	SearchGroup(context.Context, string, library.Track) ([]SearchEntry, error)
	CompleteSearchTrack(context.Context, string, string, int64, []matching.RankedCandidate, map[string]string) error
	CompleteSearchGroup(context.Context, string, []SearchEntry, [][]matching.RankedCandidate, map[string]string) error
	TrackByID(context.Context, string) (library.Track, bool, error)
	Settings(context.Context) (library.Settings, error)
}

type FingerprintLookup func(context.Context, library.Track) ([]providers.Candidate, error)

type Search struct {
	root     context.Context
	db       SearchStore
	sources  map[string]providers.Provider
	identify FingerprintLookup
	mu       sync.Mutex
	active   string
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

func NewSearch(ctx context.Context, db SearchStore, sources map[string]providers.Provider, identify FingerprintLookup) *Search {
	return &Search{root: ctx, db: db, sources: sources, identify: identify}
}

func (s *Search) Start(ctx context.Context, request SearchRequest) (Job, error) {
	if request.SourceURL != "" {
		link, err := providers.ParseCatalogLink(request.SourceURL)
		if err != nil {
			return Job{}, err
		}
		if link.Source != "Spotify" && request.Query != "" {
			return Job{}, library.ErrInvalid
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active != "" {
		return Job{}, ErrBusy
	}
	if err := s.root.Err(); err != nil {
		return Job{}, err
	}
	job, err := s.db.CreateSearch(ctx, request)
	if err == nil {
		s.launch(job)
	}
	return job, err
}

func (s *Search) Resume(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active != "" || s.root.Err() != nil {
		return nil
	}
	active, err := s.db.ActiveJobs(ctx)
	if err != nil {
		return err
	}
	for _, job := range active {
		if job.Kind == "search" {
			s.launch(job)
			break
		}
	}
	return nil
}

func (s *Search) Cancel(ctx context.Context, id string) error {
	s.mu.Lock()
	if s.active == id {
		s.cancel()
	}
	s.mu.Unlock()
	return s.db.CancelJob(ctx, id)
}

func (s *Search) Wait() { s.wg.Wait() }

func (s *Search) launch(job Job) {
	ctx, cancel := context.WithCancel(s.root)
	s.active, s.cancel = job.ID, cancel
	s.wg.Go(func() {
		defer func() {
			cancel()
			s.mu.Lock()
			s.active, s.cancel = "", nil
			s.mu.Unlock()
		}()
		err := s.run(ctx, job.ID)
		background, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		switch {
		case s.root.Err() != nil:
			_ = s.db.SetJobStatus(background, job.ID, "paused", "Search will resume after restart.")
		case errors.Is(ctx.Err(), context.Canceled):
			_ = s.db.CancelJob(background, job.ID)
		case err != nil:
			_ = s.db.SetJobStatus(background, job.ID, "failed", "The search could not finish.")
		default:
			_ = s.db.SetJobStatus(background, job.ID, "complete", "Search complete.")
		}
	})
}

func (s *Search) run(ctx context.Context, id string) error {
	if err := s.db.SetJobStatus(ctx, id, "running", ""); err != nil {
		return err
	}
	request, err := s.db.SearchRequest(ctx, id)
	if err != nil {
		return err
	}
	settings, err := s.db.Settings(ctx)
	if err != nil {
		return err
	}
	for {
		entry, pending, err := s.db.NextSearchTrack(ctx, id)
		if err != nil || !pending {
			return err
		}
		track, found, err := s.db.TrackByID(ctx, entry.TrackID)
		if err != nil {
			return err
		}
		var candidates []matching.RankedCandidate
		var sources map[string]string
		if found && track.Revision == entry.Revision {
			candidates, sources = s.lookup(ctx, track, request, settings.Providers)
			if request.Mode == "album" {
				handled, err := s.assignGroup(ctx, id, track, candidates, sources)
				if err != nil {
					return err
				}
				if handled {
					continue
				}
			}
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if err = s.db.CompleteSearchTrack(ctx, id, entry.TrackID, entry.Revision, candidates, sources); err != nil {
			return err
		}
	}
}

func lookupFailure(source, trackID string, err error) string {
	status, code := "unavailable", "PROVIDER_UNAVAILABLE"
	var response providers.HTTPError
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		status, code = "timed out", "PROVIDER_TIMEOUT"
	case errors.As(err, &response) && response.Status == http.StatusTooManyRequests:
		status, code = "rate limited", "PROVIDER_RATE_LIMIT"
	case response.Status == http.StatusNotFound:
		status, code = "not found", "PROVIDER_NOT_FOUND"
	}
	slog.Warn("catalog request failed", "event", "provider_lookup", "provider", source, "file_id", trackID, "outcome", "failed", "error_code", code, "http_status", response.Status)
	return status
}

func searchCatalog(ctx context.Context, provider providers.Provider, query providers.Query, input matching.Input) ([]providers.Candidate, error) {
	rows, err := provider.Search(ctx, query)
	if err != nil {
		return nil, err
	}
	if albums, ok := provider.(interface {
		SearchAlbums(context.Context, providers.Query) ([]providers.Candidate, error)
	}); ok {
		ranked := matching.Rank(input, rows)
		if len(ranked) == 0 || ranked[0].Recommendation == "low" || ranked[0].Recommendation == "none" {
			if releases, err := albums.SearchAlbums(ctx, query); err == nil {
				rows = append(rows, releases...)
			}
		}
	}
	var normalized []providers.Candidate
	releases := 0
	for _, item := range rows {
		if item.RecordingID != "" {
			normalized = append(normalized, item)
			continue
		}
		if item.ReleaseID == "" || releases >= 3 {
			continue
		}
		releases++
		release, err := provider.Release(ctx, item.ReleaseID)
		if err == nil {
			normalized = append(normalized, release.Tracks...)
		}
	}
	return normalized, nil
}

func (s *Search) lookup(ctx context.Context, track library.Track, request SearchRequest, names []string) ([]matching.RankedCandidate, map[string]string) {
	status := make(map[string]string, len(names))
	var reference []matching.RankedCandidate
	if request.SourceURL != "" {
		link, err := providers.ParseCatalogLink(request.SourceURL)
		if err != nil {
			return nil, status
		}
		provider := s.sources[link.Source]
		if !slices.Contains(names, link.Source) {
			status[link.Source] = "disabled"
			return nil, status
		}
		if provider == nil {
			status[link.Source] = "not configured"
			return nil, status
		}
		rows, err := link.Lookup(ctx, provider)
		if err != nil {
			status[link.Source] = lookupFailure(link.Source, track.ID, err)
			return nil, status
		}
		status[link.Source] = "available"
		ranked := matching.Rank(matching.Input{Track: track}, rows)
		if link.Source != "Spotify" || len(ranked) == 0 {
			return ranked, status
		}
		reference = ranked[:min(len(ranked), 8)]
	}
	title, artist, album := firstTag(track, "title"), firstTag(track, "artist"), firstTag(track, "album")
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(track.RelativePath), filepath.Ext(track.RelativePath))
	}
	query := providers.Query{Text: request.Query, Track: title, Artist: artist, Album: album}
	type response struct {
		name string
		rows []providers.Candidate
		err  error
	}
	results := make(chan response, len(names))
	var wg sync.WaitGroup
	for _, name := range names {
		if len(reference) > 0 && name == "Spotify" {
			continue
		}
		provider := s.sources[name]
		if provider == nil {
			status[name] = "not configured"
			continue
		}
		wg.Go(func() {
			rows, err := searchCatalog(ctx, provider, query, matching.Input{Track: track})
			results <- response{name, rows, err}
		})
	}
	wg.Wait()
	close(results)
	bySource := make(map[string][]providers.Candidate, len(names))
	for item := range results {
		if item.err != nil {
			status[item.name] = lookupFailure(item.name, track.ID, item.err)
			continue
		}
		status[item.name] = "available"
		bySource[item.name] = item.rows
	}
	var combined []providers.Candidate
	seen := map[string]bool{}
	add := func(items []providers.Candidate) {
		for _, item := range items {
			key := item.Key()
			if !seen[key] {
				combined = append(combined, item)
				seen[key] = true
			}
		}
	}
	for _, name := range names {
		add(bySource[name])
	}
	ranked := matching.Rank(matching.Input{Track: track}, combined)
	if len(reference) > 0 {
		best := reference[0]
		if len(reference) == 1 || (best.Recommendation == "strong" && reference[1].Distance-best.Distance >= 0.04) {
			// Compare versions here; outbound queries use only the user's file or entered text.
			target := track
			target.Tags = best.Candidate.Tags
			target.DurationMS = best.Candidate.DurationMS
			ranked = matching.Rank(matching.Input{Track: target, IncludeAlbum: true}, combined)
		}
		return append(reference, ranked[:min(len(ranked), 30-len(reference))]...), status
	}
	if s.identify != nil && (request.Fingerprint || len(ranked) == 0 || ranked[0].Recommendation == "none") && ctx.Err() == nil {
		items, err := s.identify(ctx, track)
		if err != nil {
			status["AcoustID"] = "unavailable"
			slog.Warn("fingerprint lookup unavailable", "event", "provider_lookup", "provider", "AcoustID", "file_id", track.ID, "outcome", "failed", "error_code", "FINGERPRINT_UNAVAILABLE", "retryable", true)
		} else {
			status["AcoustID"] = "available"
			add(items)
			ranked = matching.Rank(matching.Input{Track: track}, combined)
		}
	}
	return ranked[:min(len(ranked), 30)], status
}

func firstTag(track library.Track, key string) string {
	if values := track.Tags[key]; len(values) > 0 {
		return values[0]
	}
	return ""
}

func (s *Search) assignGroup(ctx context.Context, id string, anchor library.Track, candidates []matching.RankedCandidate, sources map[string]string) (bool, error) {
	entries, err := s.db.SearchGroup(ctx, id, anchor)
	if err != nil || len(entries) < 2 || len(entries) > 500 {
		return false, err
	}
	files := make([]library.Track, 0, len(entries))
	for _, entry := range entries {
		file, ok, err := s.db.TrackByID(ctx, entry.TrackID)
		if err != nil {
			return false, err
		}
		if !ok || file.Revision != entry.Revision {
			return false, nil
		}
		files = append(files, file)
	}
	type option struct {
		release  providers.Release
		pairs    matching.Assignment
		distance float64
	}
	var options []option
	seen := map[string]bool{}
	perSource := map[string]int{}
	for _, ranked := range candidates {
		item := ranked.Candidate
		key := item.Source + "/" + item.ReleaseID
		if item.ReleaseID == "" || seen[key] || perSource[item.Source] >= 2 || s.sources[item.Source] == nil {
			continue
		}
		seen[key] = true
		perSource[item.Source]++
		release, err := s.sources[item.Source].Release(ctx, item.ReleaseID)
		if err != nil || len(release.Tracks) == 0 {
			continue
		}
		assignment := matching.Assign(files, release.Tracks)
		if assignment.Err != nil {
			continue
		}
		distance := matching.AlbumDistance(anchor.Tags, release, files, assignment, time.Now().Year()).Value()
		options = append(options, option{release, assignment, distance})
	}
	if len(options) == 0 {
		return false, nil
	}
	sort.SliceStable(options, func(i, j int) bool { return options[i].distance < options[j].distance })
	mapped := make([][]matching.RankedCandidate, len(files))
	for _, option := range options {
		for _, pair := range option.pairs.Pairs {
			mapped[pair[0]] = append(mapped[pair[0]], matching.RankedCandidate{Candidate: option.release.Tracks[pair[1]], Distance: option.distance})
		}
	}
	return true, s.db.CompleteSearchGroup(ctx, id, entries, mapped, sources)
}
