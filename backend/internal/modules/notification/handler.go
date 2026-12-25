package notification

import (
	"net/http"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/middleware"
)

func Register(mux *http.ServeMux, a *app.App) {
	guard := func(h http.HandlerFunc) http.Handler {
		return middleware.Auth(a.Cfg.JWTSecret, h)
	}
	mux.Handle("GET /api/v1/notifications", guard(func(w http.ResponseWriter, r *http.Request) { list(w, r, a) }))
	mux.Handle("PATCH /api/v1/notifications", middleware.SameOrigin(guard(func(w http.ResponseWriter, r *http.Request) { markRead(w, r, a) })))
	mux.Handle("GET /api/v1/notifications/stream", guard(func(w http.ResponseWriter, r *http.Request) { stream(w, r, a) }))
	mux.HandleFunc("GET /api/v1/announcements", func(w http.ResponseWriter, r *http.Request) { publicAnnouncements(w, r, a) })
}
