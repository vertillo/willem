package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"willem/internal/changes"
	"willem/internal/jobs"
	"willem/internal/library"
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
		var input struct{ Root string }
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128*1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != io.EOF && (err != nil || decoder.Decode(new(any)) != io.EOF) {
			result(w, nil, library.ErrInvalid)
			return
		}
		if input.Root != "" && input.Root != "inbox" && input.Root != "library" {
			result(w, nil, library.ErrInvalid)
			return
		}
		job, err := s.config.Scanner.StartScan(r.Context(), input.Root)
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
		id := r.PathValue("id")
		job, err := s.config.Jobs.Job(r.Context(), id)
		if err == nil {
			if job.Kind == "search" && s.config.Search != nil {
				err = s.config.Search.Cancel(r.Context(), id)
			} else {
				err = s.config.Scanner.Cancel(r.Context(), id)
				if err == nil && job.Kind == "changes" && s.config.ChangeWorker != nil && (job.Status == "paused" || job.Status == "queued") {
					err = s.config.ChangeWorker.Start(r.Context(), id)
					if errors.Is(err, changes.ErrWorkerBusy) {
						err = nil
					}
				}
			}
		}
		result(w, nil, err)
	}))
}
