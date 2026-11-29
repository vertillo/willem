package web

import (
	"errors"
	"net/http"
	"strings"

	"willem/internal/library"
)

func (s *server) resetRoutes(mux *http.ServeMux) {
	if s.config.Reset == nil {
		return
	}
	mux.HandleFunc("GET /api/reset", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		state, err := s.config.Reset.State(r.Context())
		result(w, state, err)
	}))
	mux.HandleFunc("POST /api/reset", func(w http.ResponseWriter, r *http.Request) {
		if !s.workspace.TryLock() {
			s.requireSession(true, func(w http.ResponseWriter, _ *http.Request, _ session) {
				writeError(w, http.StatusConflict, "RESET_BUSY", "Finish the active library request and try the reset again.")
			})(w, r)
			return
		}
		defer s.workspace.Unlock()
		s.requireSession(true, s.beginReset)(w, r)
	})
}

func (s *server) workspaceRequest(w http.ResponseWriter, r *http.Request, next http.Handler) {
	if s.config.Reset == nil || !strings.HasPrefix(r.URL.Path, "/api/") || (r.URL.Path == "/api/reset" && r.Method == http.MethodPost) {
		next.ServeHTTP(w, r)
		return
	}
	if r.URL.Path == "/api/session" || r.URL.Path == "/api/reset" {
		s.workspace.RLock()
		defer s.workspace.RUnlock()
		next.ServeHTTP(w, r)
		return
	}
	if s.workspace.TryRLock() {
		defer s.workspace.RUnlock()
		if !s.config.Reset.Pending() {
			next.ServeHTTP(w, r)
			return
		}
	}
	s.requireSession(false, func(w http.ResponseWriter, _ *http.Request, _ session) {
		writeError(w, http.StatusConflict, "RESET_IN_PROGRESS", "Willem is resetting. Wait for the workspace to reopen.")
	})(w, r)
}

func (s *server) beginReset(w http.ResponseWriter, r *http.Request, state session) {
	var input struct {
		Confirmation string
		Generation   *int64
	}
	if !decode(w, r, &input) {
		return
	}
	if input.Confirmation != "RESET" || input.Generation == nil || *input.Generation < 0 {
		writeError(w, http.StatusBadRequest, "RESET_CONFIRMATION", "Type RESET to confirm the full reset.")
		return
	}
	current, started, err := s.config.Reset.Begin(r.Context(), *input.Generation)
	var busy library.ResetBusyError
	if errors.As(err, &busy) {
		writeError(w, http.StatusConflict, "RESET_BUSY", "Finish or cancel the "+busy.Operation+" before resetting Willem.")
		return
	}
	if err != nil {
		result(w, nil, err)
		return
	}
	if started {
		cookie, _ := r.Cookie(sessionCookieName(state.origin))
		s.mu.Lock()
		if initiator, ok := s.sessions[cookie.Value]; ok && initiator.csrf == state.csrf {
			initiator.csrf = randomToken()
			clear(s.sessions)
			s.sessions[cookie.Value] = initiator
		} else {
			clear(s.sessions)
		}
		s.mu.Unlock()
	}
	if current.Pending() {
		if err = s.config.Reset.Resume(); err != nil {
			result(w, nil, err)
			return
		}
		writeJSON(w, http.StatusAccepted, current)
		return
	}
	writeJSON(w, http.StatusOK, current)
}

func (s *server) writeSession(w http.ResponseWriter, r *http.Request, state session) {
	var generation int64
	if s.config.Reset != nil {
		resetState, err := s.config.Reset.State(r.Context())
		if err != nil {
			result(w, nil, err)
			return
		}
		generation = resetState.Generation
	}
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "csrfToken": state.csrf, "resetGeneration": generation})
}
