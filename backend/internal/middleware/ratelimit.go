package middleware

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/nasibwni/backend/internal/pkg/response"
	"github.com/redis/go-redis/v9"
)

func RateLimit(rdb *redis.Client, limit int, window time.Duration, prefix string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subject := clientIP(r)
		if actor, ok := GetActor(r); ok && actor.UserID != "" {
			subject = "u:" + actor.UserID
		}
		key := fmt.Sprintf("ratelimit:%s:%s", prefix, subject)
		n, err := rdb.Incr(r.Context(), key).Result()
		if err == nil {
			if n == 1 {
				_ = rdb.Expire(r.Context(), key, window).Err()
			}
			if n > int64(limit) {
				w.Header().Set("Retry-After", fmt.Sprintf("%d", int(window.Seconds())))
				response.Fail(w, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak permintaan. Coba lagi nanti.")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	if f := r.Header.Get("X-Forwarded-For"); f != "" {
		ip, _, _ := net.SplitHostPort(strings.TrimSpace(strings.Split(f, ",")[0]))
		if ip != "" {
			return ip
		}
		return strings.TrimSpace(strings.Split(f, ",")[0])
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

var allowedOrigins = map[string]bool{}

func SetAllowedOrigins(list string) {
	allowedOrigins = map[string]bool{}
	for _, o := range strings.Split(list, ",") {
		if o = strings.TrimSpace(o); o != "" {
			allowedOrigins[o] = true
		}
	}
}

func SameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		origin := r.Header.Get("Origin")
		if origin != "" {
			u, err := url.Parse(origin)
			host := r.Header.Get("X-Forwarded-Host")
			if host == "" {
				host = r.Host
			}
			if err != nil || (u.Host != host && !allowedOrigins[origin]) {
				response.Fail(w, http.StatusForbidden, "CSRF_REJECTED", "Asal permintaan tidak diizinkan.")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
