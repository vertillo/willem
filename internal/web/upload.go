package web

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"willem/internal/library"
)

func (s *server) uploadRoutes(mux *http.ServeMux) {
	index, ok := s.config.Library.(library.TrackUpdater)
	if !ok || s.config.Roots.Inbox == "" {
		return
	}
	mux.HandleFunc("POST /api/uploads", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		if r.ContentLength > library.MaxTrackUploadBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "UPLOAD_SIZE", "Choose an audio file up to 512 MiB.")
			return
		}
		controller := http.NewResponseController(w)
		deadline := time.Now().Add(20 * time.Minute)
		_ = controller.SetReadDeadline(deadline)
		_ = controller.SetWriteDeadline(deadline)
		body := http.MaxBytesReader(w, r.Body, library.MaxTrackUploadBytes+1)
		defer body.Close()

		name := r.URL.Query().Get("name")
		published, err := library.UploadInbox(r.Context(), s.config.Roots.Inbox, name, body, index, s.config.UploadGate)
		switch {
		case published:
			status := "indexed"
			if err != nil {
				slog.Warn("Inbox upload needs an index check", "event", "upload_index", "error", err)
				status = "index_pending"
			}
			writeJSON(w, http.StatusOK, map[string]string{"name": name, "status": status})
		case errors.Is(err, library.ErrUploadDuplicate):
			writeError(w, http.StatusConflict, "UPLOAD_DUPLICATE", "A file with this name is already in Inbox.")
		case errors.Is(err, library.ErrUploadSize):
			writeError(w, http.StatusRequestEntityTooLarge, "UPLOAD_SIZE", "Choose an audio file up to 512 MiB.")
		case errors.Is(err, library.ErrInvalid):
			writeError(w, http.StatusBadRequest, "UPLOAD_INVALID", "Choose a supported audio file with a valid filename.")
		case errors.Is(err, io.ErrUnexpectedEOF):
			writeError(w, http.StatusBadRequest, "UPLOAD_INCOMPLETE", "The upload was interrupted. Try again.")
		default:
			slog.Warn("Inbox upload failed", "event", "upload_write", "error", err)
			writeError(w, http.StatusInternalServerError, "UPLOAD_FAILED", "Could not save the file in Inbox. Try again.")
		}
	}))
}
