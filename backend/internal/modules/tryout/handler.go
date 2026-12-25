package tryout

import (
	"net/http"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/middleware"
)

func Register(mux *http.ServeMux, a *app.App) {
	mux.Handle("GET /api/v1/tryouts", middleware.Auth(a.Cfg.JWTSecret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { list(w, r, a) })))
	guard := func(h http.HandlerFunc) http.Handler {
		return middleware.Auth(a.Cfg.JWTSecret, middleware.SameOrigin(h))
	}
	mux.Handle("POST /api/v1/tryout-attempts", guard(func(w http.ResponseWriter, r *http.Request) { start(w, r, a) }))
	mux.Handle("GET /api/v1/tryout-attempts/{id}", guard(func(w http.ResponseWriter, r *http.Request) { detail(w, r, a) }))
	mux.Handle("PUT /api/v1/tryout-attempts/{id}/answers/{questionId}", guard(func(w http.ResponseWriter, r *http.Request) { saveAnswer(w, r, a) }))
	mux.Handle("POST /api/v1/tryout-attempts/{id}/submit", guard(func(w http.ResponseWriter, r *http.Request) { submit(w, r, a) }))
}
