package web

import (
	"context"
	"net/http"
	"strconv"

	"willem/internal/library"
	"willem/internal/store"
)

type NotificationStore interface {
	Notifications(context.Context, int64, int) (store.NotificationPage, error)
	ReadNotifications(context.Context, int64) (int, error)
}

func (s *server) notificationRoutes(mux *http.ServeMux) {
	db := s.config.Notifications
	if db == nil {
		return
	}
	mux.HandleFunc("GET /api/notifications", s.requireSession(false, func(w http.ResponseWriter, r *http.Request, _ session) {
		w.Header().Set("Cache-Control", "no-store")
		var before int64
		limit := 30
		query := r.URL.Query()
		if query.Has("before") {
			value, err := strconv.ParseInt(query.Get("before"), 10, 64)
			if err != nil || value < 0 {
				result(w, nil, library.ErrInvalid)
				return
			}
			before = value
		}
		if query.Has("limit") {
			value, err := strconv.Atoi(query.Get("limit"))
			if err != nil || value < 0 || value > 100 {
				result(w, nil, library.ErrInvalid)
				return
			}
			limit = value
		}
		page, err := db.Notifications(r.Context(), before, limit)
		result(w, page, err)
	}))
	mux.HandleFunc("POST /api/notifications/read", s.requireSession(true, func(w http.ResponseWriter, r *http.Request, _ session) {
		var input struct{ Through *int64 }
		if !decode(w, r, &input) {
			return
		}
		if input.Through == nil || *input.Through < 0 {
			result(w, nil, library.ErrInvalid)
			return
		}
		unread, err := db.ReadNotifications(r.Context(), *input.Through)
		result(w, map[string]int{"unread": unread}, err)
	}))
}
