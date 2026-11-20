package web

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"

	"willem/internal/audio"
	"willem/internal/changes"
	"willem/internal/jobs"
	"willem/internal/library"
)

type ChangeIndex interface {
	CreatePreview(context.Context, changes.PreviewRequest, changes.Occupied) (changes.Preview, error)
	Preview(context.Context, string, int, int) (changes.Preview, error)
	RenamePreview(context.Context, string, string, string, changes.Occupied) error
	NextPreviewApproval(context.Context, string, string) (string, int, error)
	ApprovePreview(context.Context, string, string, changes.Occupied) error
	ConfirmPreview(context.Context, string, int64) (jobs.Job, error)
}

type ChangeWorker interface {
	Start(context.Context, string) error
	StartUndo(context.Context, string) error
	Busy() bool
}

func (s *server) changeRoutes(mux *http.ServeMux) {
	if s.config.ChangeIndex == nil {
		return
	}
	index := s.config.ChangeIndex
	mux.HandleFunc("POST /api/previews", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		var request changes.PreviewRequest
		if !decode(w, r, &request) {
			return
		}
		preview, err := index.CreatePreview(r.Context(), request, s.occupied)
		result(w, preview, err)
	}))
	mux.HandleFunc("GET /api/previews/{id}", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		offset, limit, err := pagination(r)
		if err != nil {
			result(w, nil, err)
			return
		}
		preview, err := index.Preview(r.Context(), r.PathValue("id"), offset, limit)
		result(w, preview, err)
	}))
	mux.HandleFunc("GET /api/previews/{id}/next-approval", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		track, position, err := index.NextPreviewApproval(r.Context(), r.PathValue("id"), r.URL.Query().Get("after"))
		result(w, map[string]any{"trackId": track, "position": position}, err)
	}))
	mux.HandleFunc("PATCH /api/previews/{id}/files/{trackId}", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		var input struct{ Filename string }
		if !decode(w, r, &input) {
			return
		}
		if len(input.Filename) > 220 {
			result(w, nil, library.ErrInvalid)
			return
		}
		result(w, nil, index.RenamePreview(r.Context(), r.PathValue("id"), r.PathValue("trackId"), input.Filename, s.occupied))
	}))
	mux.HandleFunc("POST /api/previews/{id}/approve", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		var input struct{ TrackID string }
		if !decode(w, r, &input) {
			return
		}
		result(w, nil, index.ApprovePreview(r.Context(), r.PathValue("id"), input.TrackID, s.occupied))
	}))
	mux.HandleFunc("POST /api/previews/{id}/confirm", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		var input struct{ Version int64 }
		if !decode(w, r, &input) {
			return
		}
		if s.config.ChangeWorker == nil {
			writeError(w, http.StatusServiceUnavailable, "WRITER_UNAVAILABLE", "The file writer is unavailable.")
			return
		}
		if s.config.ChangeWorker.Busy() {
			writeError(w, http.StatusConflict, "WORKER_BUSY", "A file operation is already running.")
			return
		}
		job, err := index.ConfirmPreview(r.Context(), r.PathValue("id"), input.Version)
		if err == nil && job.Status == "queued" {
			err = s.config.ChangeWorker.Start(r.Context(), job.ID)
		}
		if errors.Is(err, changes.ErrWorkerBusy) {
			writeError(w, http.StatusConflict, "WORKER_BUSY", "Finish or resume the earlier operation first.")
			return
		}
		result(w, job, err)
	}))
	mux.HandleFunc("POST /api/covers", s.requireSession(true, s.uploadCover))
}

func (s *server) occupied(path string) (bool, error) {
	root, err := os.OpenRoot(s.config.Roots.Library)
	if err != nil {
		return false, err
	}
	defer root.Close()
	_, err = root.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (s *server) uploadCover(w http.ResponseWriter, r *http.Request, _ session) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, audio.MaxArtworkBytes))
	if err != nil {
		writeError(w, http.StatusBadRequest, "ARTWORK_SIZE", "Choose an image up to 5 MiB.")
		return
	}
	id, err := s.config.Covers.Save(data)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ARTWORK_INVALID", "Choose a valid PNG, JPEG or WebP image up to 4096 pixels per side.")
		return
	}
	result(w, map[string]string{"coverId": id}, nil)
}
