package web

import (
	"context"
	"errors"
	"net/http"

	"willem/internal/jobs"
)

type JobAPI interface {
	Job(context.Context, string) (jobs.Job, error)
	ActiveJobs(context.Context) ([]jobs.Job, error)
}

func (s *server) jobRoutes(mux *http.ServeMux) {
	if s.config.Jobs == nil || s.config.Scanner == nil {
		return
	}
	mux.HandleFunc("POST /api/scans", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		job, err := s.config.Scanner.StartScan(r.Context())
		if errors.Is(err, jobs.ErrBusy) {
			writeError(w, http.StatusConflict, "SCAN_RUNNING", "A library scan is already running.")
			return
		}
		result(w, job, err)
	}))
	mux.HandleFunc("GET /api/jobs/active", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		active, err := s.config.Jobs.ActiveJobs(r.Context())
		result(w, active, err)
	}))
	mux.HandleFunc("GET /api/jobs/{id}", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		job, err := s.config.Jobs.Job(r.Context(), r.PathValue("id"))
		result(w, job, err)
	}))
	mux.HandleFunc("POST /api/jobs/{id}/cancel", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		result(w, nil, s.config.Scanner.Cancel(r.Context(), r.PathValue("id")))
	}))
}
