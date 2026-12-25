package account

import (
	"net/http"
	"strconv"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/middleware"
	"github.com/nasibwni/backend/internal/pkg/response"
)

func Register(mux *http.ServeMux, a *app.App) {
	guard := func(h http.HandlerFunc) http.Handler {
		return middleware.Auth(a.Cfg.JWTSecret, middleware.SameOrigin(h))
	}
	mux.Handle("GET /api/v1/me/profile", guard(func(w http.ResponseWriter, r *http.Request) { getMe(w, r, a) }))
	mux.Handle("PATCH /api/v1/me/profile", guard(func(w http.ResponseWriter, r *http.Request) { patchMe(w, r, a) }))
	mux.Handle("POST /api/v1/me/avatar", guard(func(w http.ResponseWriter, r *http.Request) { uploadAvatar(w, r, a) }))
	mux.Handle("GET /api/v1/me/notification-prefs", guard(func(w http.ResponseWriter, r *http.Request) { getNotificationPrefs(w, r, a) }))
	mux.Handle("PATCH /api/v1/me/notification-prefs", guard(func(w http.ResponseWriter, r *http.Request) { patchNotificationPrefs(w, r, a) }))
	mux.Handle("GET /api/v1/suggestions", guard(func(w http.ResponseWriter, r *http.Request) { suggestions(w, r, a) }))
	mux.Handle("GET /api/v1/users/by-username/{username}", guard(func(w http.ResponseWriter, r *http.Request) { publicProfile(w, r, a) }))
	mux.Handle("POST /api/v1/users/{id}/follow", guard(func(w http.ResponseWriter, r *http.Request) { follow(w, r, a) }))
	mux.Handle("POST /api/v1/users/{id}/block", guard(func(w http.ResponseWriter, r *http.Request) { block(w, r, a) }))
	mux.Handle("POST /api/v1/users/{id}/mute", guard(func(w http.ResponseWriter, r *http.Request) { mute(w, r, a) }))
	mux.HandleFunc("GET /api/v1/media/{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		data, mime, err := a.Storage.Read(key)
		if err != nil {
			response.Fail(w, http.StatusNotFound, "NOT_FOUND", "Gambar tidak ditemukan.")
			return
		}
		w.Header().Set("Content-Type", mime)
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data)
	})
}
