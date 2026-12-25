package admin

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/queue"
	"github.com/nasibwni/backend/internal/pkg/response"
)

func stats(w http.ResponseWriter, r *http.Request, a *app.App) {
	counts := map[string]int{}
	queries := map[string]string{
		"users": `SELECT count(*) FROM users WHERE deleted_at IS NULL`,
		"questions": `SELECT count(*) FROM questions WHERE deleted_at IS NULL`,
		"posts": `SELECT count(*) FROM posts WHERE status='VISIBLE' AND deleted_at IS NULL`,
		"tryouts": `SELECT count(*) FROM tryouts WHERE status='PUBLISHED'`,
		"openReports": `SELECT count(*) FROM reports WHERE status='OPEN'`,
		"openFlags": `SELECT count(*) FROM question_flags WHERE status='OPEN'`,
		"completedTryouts": `SELECT count(*) FROM tryout_attempts WHERE status<>'IN_PROGRESS'`,
	}
	for k, sql := range queries {
		var n int
		_ = a.DB.QueryRow(r.Context(), sql).Scan(&n)
		counts[k] = n
	}
	response.OK(w, counts)
}

func listQuestions(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT q.id, q.stem, q.status::text, q.correct_key, qc.code::text, qt.name
		FROM questions q JOIN question_categories qc ON qc.id=q.category_id JOIN question_topics qt ON qt.id=q.topic_id
		WHERE q.deleted_at IS NULL ORDER BY q.updated_at DESC LIMIT 50`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat soal.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, stem, status, key, code, topic string
		if rows.Scan(&id, &stem, &status, &key, &code, &topic) == nil {
			items = append(items, map[string]any{"id": id, "stem": stem, "status": status, "correctKey": key,
				"category": map[string]string{"code": code}, "topic": map[string]string{"name": topic}})
		}
	}
	response.OK(w, items)
}

func createQuestion(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		CategoryCode string            `json:"categoryCode"`
		TopicID      string            `json:"topicId"`
		Difficulty   string            `json:"difficulty"`
		Stem         string            `json:"stem"`
		Options      []map[string]string `json:"options"`
		CorrectKey   string            `json:"correctKey"`
		Explanation  string            `json:"explanation"`
		Status       string            `json:"status"`
	}
	if err := app.Decode(r, &in); err != nil || len(in.Stem) < 10 || len(in.Options) != 5 || len(in.Explanation) < 5 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Soal wajib memiliki 5 opsi dan pembahasan.")
		return
	}
	if in.Status == "" {
		in.Status = "DRAFT"
	}
	opts, _ := json.Marshal(in.Options)
	var id string
	err := a.DB.QueryRow(r.Context(), `INSERT INTO questions (category_id, topic_id, difficulty, stem, options, correct_key, explanation, status, created_by, reviewed_by)
		VALUES ((SELECT id FROM question_categories WHERE code::text=$1),$2,$3,$4,$5,$6,$7,$8,$9,$9) RETURNING id`,
		in.CategoryCode, in.TopicID, in.Difficulty, in.Stem, opts, in.CorrectKey, in.Explanation, in.Status, actor.UserID).Scan(&id)
	if err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Periksa kategori, materi, dan kesulitan soal.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "categories:")
	response.Created(w, map[string]string{"id": id})
}

func listProfiles(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT id, name, regulation_ref, duration_minutes, min_twk, min_tiu, min_tkp, min_total, is_active
		FROM scoring_profiles ORDER BY effective_from DESC`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat profil penilaian.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, name, ref string
		var dur, minT, minI, minK, minTotal int
		var active bool
		if rows.Scan(&id, &name, &ref, &dur, &minT, &minI, &minK, &minTotal, &active) == nil {
			items = append(items, map[string]any{"id": id, "name": name, "regulationRef": ref, "durationMinutes": dur,
				"minTwk": minT, "minTiu": minI, "minTkp": minK, "minTotal": minTotal, "isActive": active})
		}
	}
	response.OK(w, items)
}

func activateProfile(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct {
		ID       string `json:"id"`
		IsActive bool   `json:"isActive"`
	}
	if err := app.Decode(r, &in); err != nil || !app.IsUUID(in.ID) {
		response.Fail(w, 422, "VALIDATION_ERROR", "ID profil tidak valid.")
		return
	}
	tx, _ := a.DB.Begin(r.Context())
	if in.IsActive {
		_, _ = tx.Exec(r.Context(), `UPDATE scoring_profiles SET is_active=false`)
	}
	_, _ = tx.Exec(r.Context(), `UPDATE scoring_profiles SET is_active=$1, updated_at=now() WHERE id=$2`, in.IsActive, in.ID)
	_ = tx.Commit(r.Context())
	response.OK(w, map[string]bool{"updated": true})
}

func listTryouts(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT t.id, t.title, t.status::text, sp.name, (SELECT count(*) FROM tryout_questions tq WHERE tq.tryout_id=t.id)
		FROM tryouts t JOIN scoring_profiles sp ON sp.id=t.scoring_profile_id ORDER BY t.created_at DESC LIMIT 50`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat tryout.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, title, status, spName string
		var count int
		if rows.Scan(&id, &title, &status, &spName, &count) == nil {
			items = append(items, map[string]any{"id": id, "title": title, "status": status,
				"scoringProfile": map[string]string{"name": spName}, "_count": map[string]int{"questions": count}})
		}
	}
	response.OK(w, items)
}

func createTryout(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		Title            string   `json:"title"`
		Description      string   `json:"description"`
		ScoringProfileID string   `json:"scoringProfileId"`
		QuestionIDs      []string `json:"questionIds"`
		Publish          bool     `json:"publish"`
	}
	if err := app.Decode(r, &in); err != nil || len(in.Title) < 3 || !app.IsUUID(in.ScoringProfileID) || len(in.QuestionIDs) == 0 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tryout tidak valid.")
		return
	}
	status := "DRAFT"
	if in.Publish {
		status = "PUBLISHED"
	}
	var id string
	err := a.DB.QueryRow(r.Context(), `INSERT INTO tryouts (title, description, scoring_profile_id, status, published_at, created_by)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, in.Title, in.Description, in.ScoringProfileID, status,
		map[bool]*time.Time{true: ptrTime(time.Now()), false: nil}[in.Publish], actor.UserID).Scan(&id)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal membuat tryout.")
		return
	}
	for i, qid := range in.QuestionIDs {
		if !app.IsUUID(qid) {
			continue
		}
		_, _ = a.DB.Exec(r.Context(), `INSERT INTO tryout_questions (tryout_id, question_id, section, position)
			SELECT $1, q.id, qc.code, $2 FROM questions q JOIN question_categories qc ON qc.id=q.category_id
			WHERE q.id=$3 AND q.status='PUBLISHED' ON CONFLICT DO NOTHING`, id, i+1, qid)
	}
	response.Created(w, map[string]string{"id": id})
}

func listReports(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT id, target_type::text, target_id, reason, detail, status::text, created_at
		FROM reports WHERE status='OPEN' ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat laporan.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, targetType, targetID, reason, status string
		var detail *string
		var created time.Time
		if rows.Scan(&id, &targetType, &targetID, &reason, &detail, &status, &created) == nil {
			items = append(items, map[string]any{"id": id, "targetType": targetType, "targetId": targetID,
				"reason": reason, "detail": detail, "status": status, "createdAt": created})
		}
	}
	response.OK(w, items)
}

func handleReport(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		ReportID string `json:"reportId"`
		Action   string `json:"action"`
		Reason   string `json:"reason"`
	}
	if err := app.Decode(r, &in); err != nil || !app.IsUUID(in.ReportID) || len(in.Reason) < 3 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tindakan tidak valid.")
		return
	}
	var targetType, targetID string
	err := a.DB.QueryRow(r.Context(), `SELECT target_type::text, target_id::text FROM reports WHERE id=$1 AND status='OPEN'`, in.ReportID).Scan(&targetType, &targetID)
	if err != nil {
		response.Fail(w, 404, "REPORT_NOT_FOUND", "Laporan tidak ditemukan atau sudah diproses.")
		return
	}
	tx, _ := a.DB.Begin(r.Context())
	_, _ = tx.Exec(r.Context(), `UPDATE reports SET status='ACTIONED', handled_by=$1, handled_at=now() WHERE id=$2`, actor.UserID, in.ReportID)
	_, _ = tx.Exec(r.Context(), `INSERT INTO moderation_actions (target_type, target_id, actor_id, action, reason) VALUES ($1,$2,$3,$4,$5)`,
		targetType, targetID, actor.UserID, in.Action, in.Reason)
	if in.Action == "HIDE" && targetType == "POST" {
		_, _ = tx.Exec(r.Context(), `UPDATE posts SET status='HIDDEN' WHERE id=$1`, targetID)
	}
	if in.Action == "HIDE" && targetType == "COMMENT" {
		_, _ = tx.Exec(r.Context(), `UPDATE comments SET status='HIDDEN' WHERE id=$1`, targetID)
	}
	if in.Action == "SUSPEND_USER" && targetType == "USER" {
		_, _ = tx.Exec(r.Context(), `UPDATE users SET is_suspended=true WHERE id=$1`, targetID)
	}
	_, _ = tx.Exec(r.Context(), `INSERT INTO audit_logs (actor_id, action, target_type, target_id, metadata) VALUES ($1,$2,$3,$4,$5)`,
		actor.UserID, "MODERATION_"+in.Action, targetType, targetID, map[string]string{"reportId": in.ReportID, "reason": in.Reason})
	_ = tx.Commit(r.Context())
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.OK(w, map[string]bool{"handled": true})
}

func listAnnouncements(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT id, title, body, created_at FROM announcements ORDER BY created_at DESC LIMIT 20`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat pengumuman.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, title, body string
		var created time.Time
		if rows.Scan(&id, &title, &body, &created) == nil {
			items = append(items, map[string]any{"id": id, "title": title, "body": body, "createdAt": created})
		}
	}
	response.OK(w, items)
}

func createAnnouncement(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := app.Decode(r, &in); err != nil || len(in.Title) < 3 || len(in.Body) < 3 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Judul & isi pengumuman wajib diisi.")
		return
	}
	var id string
	err := a.DB.QueryRow(r.Context(), `INSERT INTO announcements (title, body, published_by) VALUES ($1,$2,$3) RETURNING id`, in.Title, in.Body, actor.UserID).Scan(&id)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal menerbitkan pengumuman.")
		return
	}
	_, _ = a.DB.Exec(r.Context(), `INSERT INTO audit_logs (actor_id, action, target_type, target_id) VALUES ($1,'ANNOUNCEMENT_CREATE','ANNOUNCEMENT',$2)`, actor.UserID, id)
	payload, _ := json.Marshal(map[string]string{"announcementId": id})
	_ = a.Queue.Enqueue(r.Context(), queue.Job{Type: "ANNOUNCEMENT_BATCH", Payload: payload}, 0)
	response.Created(w, map[string]string{"id": id})
}

func listUsers(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT id, email, username, display_name, role::text, is_verified, is_suspended FROM users WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat pengguna.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, email, username, display, role string
		var verified, suspended bool
		if rows.Scan(&id, &email, &username, &display, &role, &verified, &suspended) == nil {
			items = append(items, map[string]any{"id": id, "email": email, "username": username,
				"displayName": display, "role": role, "isVerified": verified, "isSuspended": suspended})
		}
	}
	response.OK(w, items)
}

func updateUser(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		UserID      string `json:"userId"`
		IsSuspended *bool  `json:"isSuspended"`
		Role        string `json:"role"`
	}
	if err := app.Decode(r, &in); err != nil || !app.IsUUID(in.UserID) {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data pengguna tidak valid.")
		return
	}
	if in.IsSuspended != nil {
		_, _ = a.DB.Exec(r.Context(), `UPDATE users SET is_suspended=$1 WHERE id=$2`, *in.IsSuspended, in.UserID)
		if *in.IsSuspended {
			_, _ = a.DB.Exec(r.Context(), `DELETE FROM user_sessions WHERE user_id=$1`, in.UserID)
		}
	}
	if in.Role != "" {
		rank := map[string]int{"USER": 1, "MODERATOR": 2, "ADMIN": 3, "SUPER_ADMIN": 4}
		var actorRole string
		_ = a.DB.QueryRow(r.Context(), `SELECT role::text FROM users WHERE id=$1`, actor.UserID).Scan(&actorRole)
		if rank[in.Role] >= rank[actorRole] {
			response.Fail(w, 403, "FORBIDDEN", "Tidak dapat memberikan role setara atau lebih tinggi.")
			return
		}
		_, _ = a.DB.Exec(r.Context(), `UPDATE users SET role=$1 WHERE id=$2`, in.Role, in.UserID)
	}
	_, _ = a.DB.Exec(r.Context(), `INSERT INTO audit_logs (actor_id, action, target_type, target_id) VALUES ($1,'USER_UPDATE','USER',$2)`, actor.UserID, in.UserID)
	response.OK(w, map[string]bool{"updated": true})
}

func ptrTime(t time.Time) *time.Time { return &t }
