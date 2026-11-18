package web

import (
	"context"
	"errors"
	"net/http"

	"willem/internal/changes"
	"willem/internal/library"
	"willem/internal/store"
)

type HistoryStore interface {
	History(context.Context, int, int) (store.History, error)
	HistoryFiles(context.Context, string, int, int) ([]changes.Record, error)
	RetryScope(context.Context, string) (library.Scope, string, error)
}

func (s *server) historyRoutes(mux *http.ServeMux) {
	if s.config.History == nil || s.config.ChangeWorker == nil || s.config.ChangeIndex == nil {
		return
	}
	db, worker := s.config.History, s.config.ChangeWorker
	mux.HandleFunc("GET /api/history", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		offset, limit, err := pagination(r)
		if err != nil {
			result(w, nil, err)
			return
		}
		history, err := db.History(r.Context(), offset, limit)
		result(w, history, err)
	}))
	mux.HandleFunc("GET /api/history/{id}/files", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		offset, limit, err := pagination(r)
		if err != nil {
			result(w, nil, err)
			return
		}
		records, err := db.HistoryFiles(r.Context(), r.PathValue("id"), offset, limit)
		if records == nil {
			records = []changes.Record{}
		}
		result(w, records, err)
	}))
	for route, run := range map[string]func(context.Context, string) error{
		"POST /api/history/{id}/undo":   worker.StartUndo,
		"POST /api/history/{id}/resume": worker.Start,
	} {
		mux.HandleFunc(route, s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
			id := r.PathValue("id")
			if r.Pattern == "POST /api/history/{id}/resume" {
				job, err := s.config.Jobs.Job(r.Context(), id)
				if err != nil {
					result(w, nil, err)
					return
				}
				if job.Kind != "changes" || (job.Status != "paused" && job.Status != "queued") {
					result(w, nil, library.ErrInvalid)
					return
				}
			}
			err := run(r.Context(), id)
			if errors.Is(err, changes.ErrWorkerBusy) {
				writeError(w, http.StatusConflict, "WORKER_BUSY", "A file operation is already running.")
				return
			}
			result(w, nil, err)
		}))
	}
	mux.HandleFunc("POST /api/history/{id}/retry-preview", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		scope, op, err := db.RetryScope(r.Context(), r.PathValue("id"))
		if err != nil {
			result(w, nil, err)
			return
		}
		preview, err := s.config.ChangeIndex.CreatePreview(r.Context(), changes.PreviewRequest{ScopeID: scope.ID, Operation: op}, s.occupied)
		result(w, preview, err)
	}))
}
