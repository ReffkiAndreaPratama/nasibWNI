package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/nasibwni/backend/internal/pkg/jwt"
	"github.com/nasibwni/backend/internal/pkg/response"
)

type Actor struct {
	UserID string
	Role   string
}

type ctxKey struct{}

func GetActor(r *http.Request) (Actor, bool) {
	a, ok := r.Context().Value(ctxKey{}).(Actor)
	return a, ok
}

func Auth(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ""
		if c, err := r.Cookie("nasibwni_session"); err == nil {
			token = c.Value
		} else if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
			token = strings.TrimPrefix(h, "Bearer ")
		}
		if token == "" {
			response.Fail(w, http.StatusUnauthorized, "UNAUTHORIZED", "Silakan masuk terlebih dahulu.")
			return
		}
		claims, err := jwt.Verify(secret, token)
		if err != nil {
			response.Fail(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau kedaluwarsa.")
			return
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, Actor{UserID: claims.UserID, Role: claims.Role})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func Role(minimum string, next http.Handler) http.Handler {
	rank := map[string]int{"GUEST": 0, "USER": 1, "MODERATOR": 2, "ADMIN": 3, "SUPER_ADMIN": 4}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, ok := GetActor(r)
		if !ok || rank[actor.Role] < rank[minimum] {
			response.Fail(w, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki hak akses untuk aksi ini.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
