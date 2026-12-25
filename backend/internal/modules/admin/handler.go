package admin

import (
	"net/http"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/middleware"
)

func Register(mux *http.ServeMux, a *app.App) {
	admin := func(h http.HandlerFunc) http.Handler {
		return middleware.Auth(a.Cfg.JWTSecret, middleware.SameOrigin(middleware.Role("ADMIN", h)))
	}
	mod := func(h http.HandlerFunc) http.Handler {
		return middleware.Auth(a.Cfg.JWTSecret, middleware.SameOrigin(middleware.Role("MODERATOR", h)))
	}
	mux.Handle("GET /api/v1/admin/stats", admin(func(w http.ResponseWriter, r *http.Request) { stats(w, r, a) }))
	mux.Handle("GET /api/v1/admin/questions", admin(func(w http.ResponseWriter, r *http.Request) { listQuestions(w, r, a) }))
	mux.Handle("POST /api/v1/admin/questions", admin(func(w http.ResponseWriter, r *http.Request) { createQuestion(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/questions/{id}", admin(func(w http.ResponseWriter, r *http.Request) { updateQuestion(w, r, a) }))
	mux.Handle("DELETE /api/v1/admin/questions/{id}", admin(func(w http.ResponseWriter, r *http.Request) { deleteQuestion(w, r, a) }))
	mux.Handle("GET /api/v1/admin/categories", admin(func(w http.ResponseWriter, r *http.Request) { listCategories(w, r, a) }))
	mux.Handle("POST /api/v1/admin/categories", admin(func(w http.ResponseWriter, r *http.Request) { createCategory(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/categories/{id}", admin(func(w http.ResponseWriter, r *http.Request) { updateCategory(w, r, a) }))
	mux.Handle("DELETE /api/v1/admin/categories/{id}", admin(func(w http.ResponseWriter, r *http.Request) { deleteCategory(w, r, a) }))
	mux.Handle("POST /api/v1/admin/topics", admin(func(w http.ResponseWriter, r *http.Request) { createTopic(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/topics/{id}", admin(func(w http.ResponseWriter, r *http.Request) { updateTopic(w, r, a) }))
	mux.Handle("DELETE /api/v1/admin/topics/{id}", admin(func(w http.ResponseWriter, r *http.Request) { deleteTopic(w, r, a) }))
	mux.Handle("GET /api/v1/admin/scoring-profiles", admin(func(w http.ResponseWriter, r *http.Request) { listProfiles(w, r, a) }))
	mux.Handle("POST /api/v1/admin/scoring-profiles", admin(func(w http.ResponseWriter, r *http.Request) { createProfile(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/scoring-profiles", admin(func(w http.ResponseWriter, r *http.Request) { activateProfile(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/scoring-profiles/{id}", admin(func(w http.ResponseWriter, r *http.Request) { updateProfile(w, r, a) }))
	mux.Handle("DELETE /api/v1/admin/scoring-profiles/{id}", admin(func(w http.ResponseWriter, r *http.Request) { deleteProfile(w, r, a) }))
	mux.Handle("GET /api/v1/admin/tryouts", admin(func(w http.ResponseWriter, r *http.Request) { listTryouts(w, r, a) }))
	mux.Handle("POST /api/v1/admin/tryouts", admin(func(w http.ResponseWriter, r *http.Request) { createTryout(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/tryouts/{id}", admin(func(w http.ResponseWriter, r *http.Request) { updateTryout(w, r, a) }))
	mux.Handle("DELETE /api/v1/admin/tryouts/{id}", admin(func(w http.ResponseWriter, r *http.Request) { deleteTryout(w, r, a) }))
	mux.Handle("GET /api/v1/admin/question-flags", admin(func(w http.ResponseWriter, r *http.Request) { listQuestionFlags(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/question-flags/{id}", admin(func(w http.ResponseWriter, r *http.Request) { handleQuestionFlag(w, r, a) }))
	mux.Handle("GET /api/v1/admin/audit-logs", admin(func(w http.ResponseWriter, r *http.Request) { listAuditLogs(w, r, a) }))
	mux.Handle("GET /api/v1/admin/reports", mod(func(w http.ResponseWriter, r *http.Request) { listReports(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/reports", mod(func(w http.ResponseWriter, r *http.Request) { handleReport(w, r, a) }))
	mux.Handle("GET /api/v1/admin/announcements", admin(func(w http.ResponseWriter, r *http.Request) { listAnnouncements(w, r, a) }))
	mux.Handle("POST /api/v1/admin/announcements", admin(func(w http.ResponseWriter, r *http.Request) { createAnnouncement(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/announcements/{id}", admin(func(w http.ResponseWriter, r *http.Request) { updateAnnouncement(w, r, a) }))
	mux.Handle("DELETE /api/v1/admin/announcements/{id}", admin(func(w http.ResponseWriter, r *http.Request) { deleteAnnouncement(w, r, a) }))
	mux.Handle("GET /api/v1/admin/users", admin(func(w http.ResponseWriter, r *http.Request) { listUsers(w, r, a) }))
	mux.Handle("PATCH /api/v1/admin/users", admin(func(w http.ResponseWriter, r *http.Request) { updateUser(w, r, a) }))
	mux.Handle("DELETE /api/v1/admin/users/{id}", admin(func(w http.ResponseWriter, r *http.Request) { deleteUser(w, r, a) }))
}
