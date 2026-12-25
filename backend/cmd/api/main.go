package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/config"
	"github.com/nasibwni/backend/internal/database"
	"github.com/nasibwni/backend/internal/middleware"
	"github.com/nasibwni/backend/internal/modules/account"
	"github.com/nasibwni/backend/internal/modules/admin"
	"github.com/nasibwni/backend/internal/modules/auth"
	"github.com/nasibwni/backend/internal/modules/community"
	"github.com/nasibwni/backend/internal/modules/dashboard"
	"github.com/nasibwni/backend/internal/modules/notification"
	"github.com/nasibwni/backend/internal/modules/practice"
	"github.com/nasibwni/backend/internal/modules/question"
	"github.com/nasibwni/backend/internal/modules/tryout"
	"github.com/nasibwni/backend/internal/pkg/queue"
	"github.com/nasibwni/backend/internal/pkg/response"
	"github.com/nasibwni/backend/internal/pkg/storage"
)

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer db.Close()
	rdb, err := database.NewRedis(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer rdb.Close()
	if err := database.PingRedis(ctx, rdb); err != nil {
		log.Fatalf("redis ping: %v", err)
	}

	a := &app.App{
		Cfg: cfg, DB: db, Redis: rdb,
		Storage: storage.New(cfg.UploadDir),
		Queue:   queue.Queue{R: rdb},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			response.Fail(w, 503, "DB_DOWN", "Database tidak tersedia.")
			return
		}
		response.OK(w, map[string]any{"status": "ok", "db": "up", "redis": "up", "timestamp": time.Now()})
	})
	auth.Register(mux, a)
	account.Register(mux, a)
	question.Register(mux, a)
	practice.Register(mux, a)
	tryout.Register(mux, a)
	community.Register(mux, a)
	notification.Register(mux, a)
	dashboard.Register(mux, a)
	admin.Register(mux, a)

	middleware.SetAllowedOrigins(cfg.CORSOrigins)
	handler := middleware.CORS(cfg.CORSOrigins, recoverMiddleware(loggingMiddleware(mux)))
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      120 * time.Second, // SSE membutuhkan write timeout panjang
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		log.Printf("nasibWNI API berjalan di :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shut, c := context.WithTimeout(context.Background(), 10*time.Second)
	defer c()
	_ = srv.Shutdown(shut)
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic %s %s: %v", r.Method, r.URL.Path, rec)
				response.Fail(w, 500, "INTERNAL_ERROR", "Terjadi kesalahan pada server.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

var _ = middleware.SameOrigin
