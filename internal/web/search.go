package web

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"willem/internal/audio"
	"willem/internal/jobs"
	"willem/internal/library"
	"willem/internal/providers"
)

type SearchAPI interface {
	SearchResults(context.Context, string, string, int, int) (jobs.SearchResult, error)
	PickCandidate(context.Context, string, string, string, int64, int64) (library.Draft, error)
	SearchArtwork(context.Context, string, string, string) (string, error)
	LatestSearch(context.Context, string) (string, error)
}

func (s *server) searchRoutes(mux *http.ServeMux) {
	if s.config.Search == nil || s.config.SearchIndex == nil {
		return
	}
	mux.HandleFunc("POST /api/searches", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		var input jobs.SearchRequest
		if !decode(w, r, &input) {
			return
		}
		job, err := s.config.Search.Start(r.Context(), input)
		if errors.Is(err, providers.ErrCatalogLink) {
			writeError(w, http.StatusBadRequest, "UNSUPPORTED_LINK", "Paste a direct track or release link from Spotify, Deezer, MusicBrainz or Discogs.")
			return
		}
		if errors.Is(err, jobs.ErrBusy) {
			writeError(w, http.StatusConflict, "SEARCH_RUNNING", "A metadata search is already running.")
			return
		}
		result(w, job, err)
	}))
	mux.HandleFunc("GET /api/searches/{jobId}/candidates", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		offset, limit, err := pagination(r)
		if err != nil {
			result(w, nil, err)
			return
		}
		data, err := s.config.SearchIndex.SearchResults(r.Context(), r.PathValue("jobId"), r.URL.Query().Get("trackId"), offset, limit)
		result(w, data, err)
	}))
	mux.HandleFunc("GET /api/tracks/{id}/search", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		id, err := s.config.SearchIndex.LatestSearch(r.Context(), r.PathValue("id"))
		result(w, map[string]string{"jobId": id}, err)
	}))
	mux.HandleFunc("PATCH /api/drafts/{id}/candidate", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		var input struct {
			JobID, CandidateID     string
			TrackRevision, Version int64
		}
		if !decode(w, r, &input) {
			return
		}
		draft, err := s.config.SearchIndex.PickCandidate(r.Context(), r.PathValue("id"), input.JobID, input.CandidateID, input.TrackRevision, input.Version)
		result(w, draft, err)
	}))
	mux.HandleFunc("GET /api/searches/{jobId}/artwork", s.requireSession(false, s.searchArtwork))
	mux.HandleFunc("POST /api/searches/{jobId}/artwork", s.requireSession(true, s.prepareSearchArtwork))
	mux.HandleFunc("GET /api/covers/{id}", s.requireSession(false, s.coverByID))
	mux.HandleFunc("GET /api/tracks/{id}/artwork", s.requireSession(false, s.embeddedArtwork))
}

func (s *server) searchArtwork(w http.ResponseWriter, r *http.Request, _ session) {
	query := r.URL.Query()
	target, err := s.config.SearchIndex.SearchArtwork(r.Context(), r.PathValue("jobId"), query.Get("trackId"), query.Get("candidateId"))
	if err != nil {
		result(w, nil, err)
		return
	}
	image, err := catalogArtwork(r.Context(), target, query.Get("size") == "thumbnail")
	if err != nil {
		result(w, nil, library.ErrNotFound)
		return
	}
	sendArtwork(w, image)
}

func coverArchiveOriginal(target string) string {
	if strings.HasPrefix(target, "https://coverartarchive.org/release/") {
		return strings.TrimSuffix(target, "-500")
	}
	return target
}

func catalogArtwork(ctx context.Context, target string, thumbnail bool) (audio.Artwork, error) {
	original := coverArchiveOriginal(target)
	var variants = []string{original}
	if strings.HasPrefix(original, "https://coverartarchive.org/release/") {
		if thumbnail {
			variants = []string{original + "-250", original + "-500"}
		} else {
			variants = append(variants, original+"-1200", original+"-500")
		}
	}
	var lastErr error
	for _, variant := range variants {
		data, err := providers.DownloadArtwork(ctx, variant)
		if err == nil {
			var image audio.Artwork
			image, err = audio.DisplayArtwork(data)
			if err == nil {
				return image, nil
			}
		}
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	return audio.Artwork{}, lastErr
}

func (s *server) prepareSearchArtwork(w http.ResponseWriter, r *http.Request, _ session) {
	query := r.URL.Query()
	key := query.Get("candidateId")
	if !strings.HasPrefix(key, "MusicBrainz/") {
		result(w, nil, library.ErrInvalid)
		return
	}
	target, err := s.config.SearchIndex.SearchArtwork(r.Context(), r.PathValue("jobId"), query.Get("trackId"), key)
	if err != nil {
		result(w, nil, err)
		return
	}
	settingsStore, ok := s.config.Library.(LibraryStore)
	if !ok || s.config.Covers.Dir == "" {
		result(w, nil, library.ErrNotFound)
		return
	}
	settings, err := settingsStore.Settings(r.Context())
	if err != nil {
		result(w, nil, err)
		return
	}
	image, err := catalogArtwork(r.Context(), target, false)
	if err != nil {
		result(w, nil, library.ErrNotFound)
		return
	}
	data, err := audio.LimitDownloadedArtwork(image.Data, settings.DownloadedCoverMaxPixels, settings.DownloadedCoverMaxBytes)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ARTWORK_LIMIT", "This cover could not be prepared with the current settings.")
		return
	}
	id, err := s.config.Covers.Save(data)
	result(w, map[string]string{"coverId": id}, err)
}

func (s *server) coverByID(w http.ResponseWriter, r *http.Request, state session) {
	id := r.PathValue("id")
	if len(id) == 64 && s.config.Covers.Dir != "" {
		if art, err := s.config.Covers.Artwork(id); err == nil {
			sendArtwork(w, art)
			return
		}
	}
	s.embeddedArtwork(w, r, state)
}

func (s *server) embeddedArtwork(w http.ResponseWriter, r *http.Request, _ session) {
	track, found, err := s.config.Library.TrackByID(r.Context(), r.PathValue("id"))
	if err != nil || !found {
		result(w, nil, library.ErrNotFound)
		return
	}
	file, err := library.OpenAudio(s.config.Roots, track)
	if err != nil {
		result(w, nil, library.ErrNotFound)
		return
	}
	defer file.Close()
	image, err := audio.EmbeddedArtwork(file)
	if err != nil {
		result(w, nil, library.ErrNotFound)
		return
	}
	sendArtwork(w, image)
}

func sendArtwork(w http.ResponseWriter, image audio.Artwork) {
	w.Header().Set("Content-Type", image.MIME)
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(image.Data)
}
