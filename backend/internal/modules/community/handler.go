package community

import (
	"net/http"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/middleware"
)

func Register(mux *http.ServeMux, a *app.App) {
	guard := func(h http.HandlerFunc) http.Handler {
		return middleware.Auth(a.Cfg.JWTSecret, middleware.SameOrigin(h))
	}
	mux.Handle("GET /api/v1/feed", guard(func(w http.ResponseWriter, r *http.Request) { feed(w, r, a) }))
	mux.Handle("POST /api/v1/posts", guard(func(w http.ResponseWriter, r *http.Request) { createPost(w, r, a) }))
	mux.Handle("GET /api/v1/posts/{id}", guard(func(w http.ResponseWriter, r *http.Request) { getPost(w, r, a) }))
	mux.Handle("PATCH /api/v1/posts/{id}", guard(func(w http.ResponseWriter, r *http.Request) { updatePost(w, r, a) }))
	mux.Handle("DELETE /api/v1/posts/{id}", guard(func(w http.ResponseWriter, r *http.Request) { deletePost(w, r, a) }))
	mux.Handle("PATCH /api/v1/comments/{id}", guard(func(w http.ResponseWriter, r *http.Request) { updateComment(w, r, a) }))
	mux.Handle("DELETE /api/v1/comments/{id}", guard(func(w http.ResponseWriter, r *http.Request) { deleteComment(w, r, a) }))
	mux.Handle("POST /api/v1/uploads", guard(func(w http.ResponseWriter, r *http.Request) { uploads(w, r, a) }))
	mux.Handle("POST /api/v1/posts/{id}/like", guard(func(w http.ResponseWriter, r *http.Request) { like(w, r, a) }))
	mux.Handle("POST /api/v1/posts/{id}/repost", guard(func(w http.ResponseWriter, r *http.Request) { repost(w, r, a) }))
	mux.Handle("POST /api/v1/posts/{id}/bookmark", guard(func(w http.ResponseWriter, r *http.Request) { bookmark(w, r, a) }))
	mux.Handle("POST /api/v1/posts/{id}/report", guard(func(w http.ResponseWriter, r *http.Request) { report(w, r, a) }))
	mux.Handle("GET /api/v1/posts/{id}/comments", guard(func(w http.ResponseWriter, r *http.Request) { listComments(w, r, a) }))
	mux.Handle("POST /api/v1/posts/{id}/comments", guard(func(w http.ResponseWriter, r *http.Request) { createComment(w, r, a) }))
	mux.Handle("GET /api/v1/trending", guard(func(w http.ResponseWriter, r *http.Request) { trending(w, r, a) }))
	mux.Handle("GET /api/v1/hashtags/{name}", guard(func(w http.ResponseWriter, r *http.Request) { hashtagPosts(w, r, a) }))
	mux.HandleFunc("GET /api/v1/search", func(w http.ResponseWriter, r *http.Request) { search(w, r, a) })
}
