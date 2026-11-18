package web

import (
	"context"
	"net/http"

	"willem/internal/library"
)

type TrackIndex interface {
	TrackByID(context.Context, string) (library.Track, bool, error)
}

func (s *server) track(w http.ResponseWriter, r *http.Request, _ session) {
	if s.config.Library == nil {
		writeError(w, http.StatusServiceUnavailable, "INDEX_UNAVAILABLE", "The library index is temporarily unavailable.")
		return
	}
	track, found, err := s.config.Library.TrackByID(r.Context(), r.PathValue("id"))
	switch {
	case err != nil:
		writeError(w, http.StatusInternalServerError, "INDEX_ERROR", "Could not read this track.")
	case !found:
		writeError(w, http.StatusNotFound, "TRACK_NOT_FOUND", "This track was not found.")
	default:
		writeJSON(w, http.StatusOK, track)
	}
}
