package question

import (
	"net/http"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/middleware"
)

func Register(mux *http.ServeMux, a *app.App) {
	mux.HandleFunc("GET /api/v1/categories", func(w http.ResponseWriter, r *http.Request) { categories(w, r, a) })
	mux.HandleFunc("GET /api/v1/questions", func(w http.ResponseWriter, r *http.Request) { list(w, r, a) })
	guard := func(h http.Handler) http.Handler {
		return middleware.Auth(a.Cfg.JWTSecret, middleware.SameOrigin(h))
	}
	mux.Handle("POST /api/v1/questions/{id}/bookmark", guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { bookmark(w, r, a) })))
	mux.Handle("POST /api/v1/questions/{id}/mark", guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { mark(w, r, a) })))
	mux.Handle("POST /api/v1/questions/{id}/report", guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { report(w, r, a) })))
	mux.Handle("POST /api/v1/admin/questions/generate", guard(middleware.Role("ADMIN", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { generateQuestions(w, r, a) }))))
}
