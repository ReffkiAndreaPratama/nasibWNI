package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/middleware"
	"github.com/nasibwni/backend/internal/pkg/response"
)

func Register(mux *http.ServeMux, a *app.App) {
	mux.Handle("POST /api/v1/auth/register", middleware.SameOrigin(middleware.RateLimit(a.Redis, 5, time.Hour, "register", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		register(w, r, a)
	}))))
	mux.Handle("POST /api/v1/auth/login", middleware.SameOrigin(middleware.RateLimit(a.Redis, 10, 15*time.Minute, "login", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		login(w, r, a)
	}))))
	mux.Handle("POST /api/v1/auth/logout", middleware.SameOrigin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "nasibwni_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: strings.HasPrefix(a.Cfg.AppURL, "https://"), SameSite: http.SameSiteLaxMode})
		response.OK(w, map[string]bool{"loggedOut": true})
	})))
	mux.Handle("GET /api/v1/auth/me", middleware.Auth(a.Cfg.JWTSecret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, _ := app.Actor(r)
		var u struct {
			ID          string `json:"id"`
			Email       string `json:"email"`
			Username    string `json:"username"`
			DisplayName string `json:"display_name"`
			Bio         *string `json:"bio"`
			AvatarKey   *string `json:"avatar_key"`
			Role        string `json:"role"`
			IsVerified  bool   `json:"is_verified"`
		}
		err := a.DB.QueryRow(r.Context(), `SELECT id, email, username, display_name, bio, avatar_key, role::text, is_verified FROM users WHERE id=$1 AND deleted_at IS NULL AND is_suspended=false`, actor.UserID).
			Scan(&u.ID, &u.Email, &u.Username, &u.DisplayName, &u.Bio, &u.AvatarKey, &u.Role, &u.IsVerified)
		if err != nil {
			response.Fail(w, http.StatusUnauthorized, "UNAUTHORIZED", "Akun tidak ditemukan atau ditangguhkan.")
			return
		}
		response.OK(w, u)
	})))
	mux.HandleFunc("POST /api/v1/auth/verify", func(w http.ResponseWriter, r *http.Request) { verify(w, r, a) })
	mux.HandleFunc("POST /api/v1/auth/forgot-password", func(w http.ResponseWriter, r *http.Request) { forgotPassword(w, r, a) })
	mux.HandleFunc("POST /api/v1/auth/reset-password", func(w http.ResponseWriter, r *http.Request) { resetPassword(w, r, a) })
	mux.HandleFunc("GET /api/v1/auth/oauth/providers", func(w http.ResponseWriter, _ *http.Request) { listOAuthProviders(w, a) })
	mux.HandleFunc("GET /api/v1/auth/oauth/{provider}/start", func(w http.ResponseWriter, r *http.Request) { oauthStart(w, r, a) })
	mux.HandleFunc("GET /api/v1/auth/oauth/{provider}/callback", func(w http.ResponseWriter, r *http.Request) { oauthCallback(w, r, a) })
}
