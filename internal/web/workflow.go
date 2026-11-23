package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"willem/internal/changes"
	"willem/internal/library"
)

type LibraryStore interface {
	TrackIndex
	Facets(context.Context, string) (map[string][]string, error)
	ListTracks(context.Context, library.Query, int, int) (library.Page, error)
	CreateScope(context.Context, library.Selection) (library.Scope, error)
	Scope(context.Context, string) (library.Scope, error)
	EditScope(context.Context, string, library.ScopeEdit) (library.Scope, error)
	ScopeTracks(context.Context, string, int, int) (library.Page, error)
	ScopeMembership(context.Context, string, []string) ([]string, error)
	ScopePosition(context.Context, string, string) (int, int, error)
	ScopeValues(context.Context, string) (map[string]library.FieldSummary, error)
	GetDraft(context.Context, string) (library.Draft, error)
	PatchDraft(context.Context, string, library.DraftPatch) (library.Draft, error)
	PatchScopeDrafts(context.Context, string, library.DraftPatch) (int, error)
	Related(context.Context, string, string, int, int) ([]library.Track, error)
	CreateGroupScope(context.Context, string, string) (library.Scope, error)
	Views(context.Context) ([]library.SavedView, error)
	SaveView(context.Context, library.SavedView) (library.SavedView, error)
	DeleteView(context.Context, string) error
	Settings(context.Context) (library.Settings, error)
	SaveSettings(context.Context, library.Settings) error
}

func (s *server) workflowRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tracks/{id}", s.requireSession(false, s.track))
	s.workflow(mux, "GET /api/tracks", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		offset, limit, err := pagination(r)
		q := library.Query{}
		if filters := r.URL.Query().Get("filters"); err == nil && filters != "" {
			err = json.Unmarshal([]byte(filters), &q)
			if err != nil {
				err = library.ErrInvalid
			}
		}
		if q.View == "" {
			q.View = r.URL.Query().Get("view")
		}
		if err != nil {
			result(w, nil, err)
			return
		}
		data, err := db.ListTracks(r.Context(), q, offset, limit)
		result(w, data, err)
	})
	s.workflow(mux, "GET /api/facets", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		values, err := db.Facets(r.Context(), r.URL.Query().Get("view"))
		result(w, values, err)
	})
	s.workflow(mux, "POST /api/scopes", true, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		var input library.Selection
		if !decode(w, r, &input) {
			return
		}
		data, err := db.CreateScope(r.Context(), input)
		result(w, data, err)
	})
	s.workflow(mux, "GET /api/scopes/{id}", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		data, err := db.Scope(r.Context(), r.PathValue("id"))
		result(w, data, err)
	})
	s.workflow(mux, "PATCH /api/scopes/{id}", true, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		var input library.ScopeEdit
		if !decode(w, r, &input) {
			return
		}
		data, err := db.EditScope(r.Context(), r.PathValue("id"), input)
		result(w, data, err)
	})
	s.workflow(mux, "GET /api/scopes/{id}/tracks", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		offset, limit, err := pagination(r)
		if err != nil {
			result(w, nil, err)
			return
		}
		data, err := db.ScopeTracks(r.Context(), r.PathValue("id"), offset, limit)
		result(w, data, err)
	})
	s.workflow(mux, "POST /api/scopes/{id}/membership", true, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		var input struct{ IDs []string }
		if !decode(w, r, &input) {
			return
		}
		matches, err := db.ScopeMembership(r.Context(), r.PathValue("id"), input.IDs)
		result(w, matches, err)
	})
	s.workflow(mux, "GET /api/scopes/{id}/position/{trackId}", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		position, total, err := db.ScopePosition(r.Context(), r.PathValue("id"), r.PathValue("trackId"))
		result(w, map[string]int{"position": position, "total": total}, err)
	})
	s.workflow(mux, "GET /api/scopes/{id}/values", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		data, err := db.ScopeValues(r.Context(), r.PathValue("id"))
		result(w, data, err)
	})
	s.workflow(mux, "GET /api/drafts/{id}", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		data, err := db.GetDraft(r.Context(), r.PathValue("id"))
		result(w, data, err)
	})
	s.workflow(mux, "PATCH /api/drafts/{id}", true, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		var input library.DraftPatch
		if !decode(w, r, &input) {
			return
		}
		if input.CoverID != nil && *input.CoverID == "" {
			writeError(w, http.StatusBadRequest, "COVER_REMOVAL_UNAVAILABLE", "Keep the current cover or upload a replacement.")
			return
		}
		data, err := db.PatchDraft(r.Context(), r.PathValue("id"), input)
		result(w, data, err)
	})
	s.workflow(mux, "PATCH /api/scopes/{id}/drafts", true, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		var input library.DraftPatch
		if !decode(w, r, &input) {
			return
		}
		if input.CoverID != nil && *input.CoverID == "" {
			writeError(w, http.StatusBadRequest, "COVER_REMOVAL_UNAVAILABLE", "Keep the current cover or upload a replacement.")
			return
		}
		data, err := db.PatchScopeDrafts(r.Context(), r.PathValue("id"), input)
		result(w, map[string]int{"updated": data}, err)
	})
	s.workflow(mux, "GET /api/tracks/{id}/related", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		offset, limit, err := pagination(r)
		if err != nil {
			result(w, nil, err)
			return
		}
		data, err := db.Related(r.Context(), r.PathValue("id"), r.URL.Query().Get("kind"), offset, limit)
		result(w, data, err)
	})
	s.workflow(mux, "POST /api/tracks/{id}/group-scope", true, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		scope, err := db.CreateGroupScope(r.Context(), r.PathValue("id"), r.URL.Query().Get("kind"))
		result(w, scope, err)
	})
	s.workflow(mux, "GET /api/views", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		data, err := db.Views(r.Context())
		result(w, data, err)
	})
	s.workflow(mux, "POST /api/views", true, saveView)
	s.workflow(mux, "PUT /api/views/{id}", true, saveView)
	s.workflow(mux, "DELETE /api/views/{id}", true, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		result(w, nil, db.DeleteView(r.Context(), r.PathValue("id")))
	})
	s.workflow(mux, "GET /api/settings", false, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		data, err := db.Settings(r.Context())
		result(w, data, err)
	})
	s.workflow(mux, "PUT /api/settings", true, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		var input struct {
			library.Settings
			LegacyByteLimit json.RawMessage `json:"downloadedCoverMaxBytes"`
		}
		if !decode(w, r, &input) {
			return
		}
		saveSettings(w, r, db, input.Settings)
	})
	s.workflow(mux, "POST /api/settings/reset", true, func(w http.ResponseWriter, r *http.Request, db LibraryStore) {
		saveSettings(w, r, db, library.DefaultSettings)
	})
}

func saveSettings(w http.ResponseWriter, r *http.Request, db LibraryStore, settings library.Settings) {
	if err := db.SaveSettings(r.Context(), settings); err != nil {
		result(w, nil, err)
		return
	}
	saved, err := db.Settings(r.Context())
	result(w, saved, err)
}

func saveView(w http.ResponseWriter, r *http.Request, db LibraryStore) {
	var input library.SavedView
	if !decode(w, r, &input) {
		return
	}
	input.ID = r.PathValue("id")
	data, err := db.SaveView(r.Context(), input)
	result(w, data, err)
}

func (s *server) workflow(mux *http.ServeMux, pattern string, mutation bool, next func(http.ResponseWriter, *http.Request, LibraryStore)) {
	mux.HandleFunc(pattern, s.requireSession(mutation, func(w http.ResponseWriter, r *http.Request, _ session) {
		if s.config.Library == nil {
			writeError(w, http.StatusServiceUnavailable, "INDEX_UNAVAILABLE", "The library index is temporarily unavailable.")
			return
		}
		next(w, r, s.config.Library)
	}))
}

func pagination(r *http.Request) (int, int, error) {
	values := r.URL.Query()
	v := [2]int{}
	for i, key := range []string{"offset", "limit"} {
		raw := values.Get(key)
		if raw == "" {
			continue
		}
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 {
			return 0, 0, library.ErrInvalid
		}
		v[i] = value
	}
	return v[0], v[1], nil
}

func decode(w http.ResponseWriter, r *http.Request, destination any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128*1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(destination) != nil || decoder.Decode(new(any)) != io.EOF {
		result(w, nil, library.ErrInvalid)
		return false
	}
	return true
}

func result(w http.ResponseWriter, value any, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, value)
	case errors.Is(err, library.ErrInvalid):
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Check the request and try again.")
	case errors.Is(err, library.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "This resource was not found.")
	case errors.Is(err, changes.ErrWorkerBusy):
		writeError(w, http.StatusConflict, "WORKER_BUSY", "This track is part of an active file operation. Retry when it finishes.")
	case errors.Is(err, library.ErrStale):
		writeError(w, http.StatusConflict, "STALE_REVISION", "The library changed. Refresh the selection and try again.")
	default:
		writeError(w, http.StatusInternalServerError, "LIBRARY_ERROR", "The library request could not be completed.")
	}
}
