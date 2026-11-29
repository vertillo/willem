package web

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"willem/internal/audio"
	"willem/internal/jobs"
	"willem/internal/library"
	"willem/internal/providers"
)

type SearchAPI interface {
	SetCandidateArtwork(context.Context, library.Draft, string, string) (library.Draft, error)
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
			writeError(w, http.StatusBadRequest, "UNSUPPORTED_LINK", "Paste a direct track or release link from Spotify, Deezer, MusicBrainz, Discogs or Bandcamp.")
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
	mux.HandleFunc("POST /api/drafts/{id}/artwork", s.requireSession(true, s.prepareSearchArtwork))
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
	var input struct {
		CandidateID            string
		TrackRevision, Version int64
	}
	if !decode(w, r, &input) {
		return
	}
	if s.config.Library == nil || s.config.Covers.Dir == "" {
		result(w, nil, library.ErrNotFound)
		return
	}
	ctx := r.Context()
	draft, err := s.config.Library.GetDraft(ctx, r.PathValue("id"))
	if err != nil {
		result(w, nil, err)
		return
	}
	if draft.CandidateID != input.CandidateID || draft.TrackRevision != input.TrackRevision || draft.Version != input.Version || draft.CatalogCover == nil || draft.CatalogCover.ID != "" {
		result(w, nil, library.ErrStale)
		return
	}
	settings, err := s.config.Library.Settings(ctx)
	if err != nil {
		result(w, nil, err)
		return
	}
	downloadCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	image, err := catalogArtwork(downloadCtx, draft.CatalogCover.URL, false)
	var id, issue string
	switch {
	case errors.Is(downloadCtx.Err(), context.DeadlineExceeded):
		issue = "Cover download timed out. Try again or keep the original."
	case err != nil:
		issue = "Could not download the edition's cover. Try again or keep the original."
	default:
		data, err := audio.LimitDownloadedArtwork(image.Data, settings.DownloadedCoverMaxPixels)
		if err != nil {
			issue = "Could not prepare the cover with the current limits. Try again or keep the original."
		} else if id, err = s.config.Covers.Save(data); err != nil {
			issue = "Could not save the cover. Try again or keep the original."
		}
	}
	updated, err := s.config.SearchIndex.SetCandidateArtwork(ctx, draft, id, issue)
	result(w, updated, err)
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
	if expected := r.URL.Query().Get("revision"); expected != "" && expected != strconv.FormatInt(track.Revision, 10) {
		result(w, nil, library.ErrNotFound)
		return
	}
	file, err := library.OpenAudio(r.Context(), s.config.Roots, track)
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
