package practice

import (
	"net/http"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/middleware"
)

func Register(mux *http.ServeMux, a *app.App) {
	guard := func(h http.HandlerFunc) http.Handler {
		return middleware.Auth(a.Cfg.JWTSecret, middleware.SameOrigin(h))
	}
	mux.Handle("GET /api/v1/practice-sessions", guard(func(w http.ResponseWriter, r *http.Request) { listSessions(w, r, a) }))
	mux.Handle("POST /api/v1/practice-sessions", guard(func(w http.ResponseWriter, r *http.Request) { start(w, r, a) }))
	mux.Handle("GET /api/v1/practice-sessions/{id}", guard(func(w http.ResponseWriter, r *http.Request) { detail(w, r, a) }))
	mux.Handle("POST /api/v1/practice-sessions/{id}/answers", guard(func(w http.ResponseWriter, r *http.Request) { answer(w, r, a) }))
	mux.Handle("POST /api/v1/practice-sessions/{id}/finish", guard(func(w http.ResponseWriter, r *http.Request) { finish(w, r, a) }))
}
