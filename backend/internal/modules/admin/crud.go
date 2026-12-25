package admin

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/response"
)

// ==================== PERTANYAAN ====================

func updateQuestion(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	id := r.PathValue("id")
	var in struct {
		CategoryCode  string              `json:"categoryCode"`
		TopicID       string              `json:"topicId"`
		Difficulty    string              `json:"difficulty"`
		Stem          string              `json:"stem"`
		Options       []map[string]string `json:"options"`
		CorrectKey    string              `json:"correctKey"`
		Explanation   string              `json:"explanation"`
		ReferenceNote *string             `json:"referenceNote"`
		Status        string              `json:"status"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	if in.Stem != "" && len(in.Stem) < 10 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Stem soal minimal 10 karakter.")
		return
	}
	if in.Options != nil && len(in.Options) != 5 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Soal harus memiliki tepat 5 opsi.")
		return
	}
	var opts any
	if in.Options != nil {
		opts, _ = json.Marshal(in.Options)
	}
	var catID any
	if in.CategoryCode != "" {
		var found string
		if err := a.DB.QueryRow(r.Context(), `SELECT id FROM question_categories WHERE code::text=$1`, in.CategoryCode).Scan(&found); err != nil {
			response.Fail(w, 422, "VALIDATION_ERROR", "Kategori tidak ditemukan.")
			return
		}
		catID = found
	}
	var status any
	if in.Status != "" {
		status = in.Status
	}
	tag, err := a.DB.Exec(r.Context(), `
		UPDATE questions SET
		  category_id=COALESCE($1,category_id),
		  topic_id=COALESCE($2,topic_id),
		  difficulty=COALESCE($3,difficulty),
		  stem=COALESCE($4,stem),
		  options=COALESCE($5,options),
		  correct_key=COALESCE($6,correct_key),
		  explanation=COALESCE($7,explanation),
		  reference_note=COALESCE($8,reference_note),
		  status=COALESCE($9,status),
		  version=version+1,
		  updated_at=now(),
		  reviewed_by=CASE WHEN $9::text='PUBLISHED' THEN $10::uuid ELSE reviewed_by END
		WHERE id=$11 AND deleted_at IS NULL`,
		catID, nullIfEmpty(in.TopicID), nullIfEmpty(in.Difficulty), nullIfEmpty(in.Stem),
		opts, nullIfEmpty(in.CorrectKey), nullIfEmpty(in.Explanation), in.ReferenceNote,
		status, actor.UserID, id)
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "QUESTION_NOT_FOUND", "Soal tidak ditemukan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "")
	response.OK(w, map[string]bool{"updated": true})
}

func deleteQuestion(w http.ResponseWriter, r *http.Request, a *app.App) {
	id := r.PathValue("id")
	tag, err := a.DB.Exec(r.Context(), `UPDATE questions SET deleted_at=now(), status='ARCHIVED', updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "QUESTION_NOT_FOUND", "Soal tidak ditemukan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "")
	response.OK(w, map[string]bool{"deleted": true})
}

// ==================== KATEGORI & MATERI ====================

func listCategories(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT c.id, c.code::text, c.name, c.description, c.position,
		COALESCE((SELECT count(*) FROM question_topics t WHERE t.category_id=c.id),0) AS topics,
		COALESCE((SELECT count(*) FROM questions q WHERE q.category_id=c.id AND q.deleted_at IS NULL),0) AS questions
		FROM question_categories c ORDER BY c.position, c.code`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat kategori.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, code, name string
		var desc *string
		var pos, topics, questions int
		if rows.Scan(&id, &code, &name, &desc, &pos, &topics, &questions) == nil {
			items = append(items, map[string]any{"id": id, "code": code, "name": name, "description": desc,
				"position": pos, "_count": map[string]int{"topics": topics, "questions": questions}})
		}
	}
	trows, _ := a.DB.Query(r.Context(), `SELECT id, category_id, name, slug, position FROM question_topics ORDER BY category_id, position`)
	topics := []map[string]any{}
	if trows != nil {
		for trows.Next() {
			var id, catID, name, slug string
			var pos int
			if trows.Scan(&id, &catID, &name, &slug, &pos) == nil {
				topics = append(topics, map[string]any{"id": id, "categoryId": catID, "name": name, "slug": slug, "position": pos})
			}
		}
		trows.Close()
	}
	response.OK(w, map[string]any{"categories": items, "topics": topics})
}

func createCategory(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct {
		Code        string `json:"code"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Position    int    `json:"position"`
	}
	if err := app.Decode(r, &in); err != nil || len(in.Name) < 2 || (in.Code != "TWK" && in.Code != "TIU" && in.Code != "TKP") {
		response.Fail(w, 422, "VALIDATION_ERROR", "Code harus TWK/TIU/TKP dan nama minimal 2 karakter.")
		return
	}
	_, err := a.DB.Exec(r.Context(), `INSERT INTO question_categories (code, name, description, position)
		VALUES ($1,$2,NULLIF($3,''),$4) ON CONFLICT (code) DO UPDATE SET name=EXCLUDED.name, description=EXCLUDED.description, position=EXCLUDED.position`,
		in.Code, in.Name, in.Description, in.Position)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal menyimpan kategori.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "categories:")
	response.Created(w, map[string]bool{"saved": true})
}

func updateCategory(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Position    *int    `json:"position"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	tag, err := a.DB.Exec(r.Context(), `UPDATE question_categories SET
		name=COALESCE($1,name), description=COALESCE($2,description), position=COALESCE($3,position)
		WHERE id=$4`, in.Name, in.Description, in.Position, r.PathValue("id"))
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "CATEGORY_NOT_FOUND", "Kategori tidak ditemukan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "categories:")
	response.OK(w, map[string]bool{"updated": true})
}

func deleteCategory(w http.ResponseWriter, r *http.Request, a *app.App) {
	var count int
	_ = a.DB.QueryRow(r.Context(), `SELECT count(*) FROM question_topics WHERE category_id=$1`, r.PathValue("id")).Scan(&count)
	if count > 0 {
		response.Fail(w, 409, "CATEGORY_HAS_TOPICS", "Kategori masih memiliki materi; hapus materi terlebih dahulu.")
		return
	}
	tag, err := a.DB.Exec(r.Context(), `DELETE FROM question_categories WHERE id=$1`, r.PathValue("id"))
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "CATEGORY_NOT_FOUND", "Kategori tidak ditemukan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "categories:")
	response.OK(w, map[string]bool{"deleted": true})
}

func createTopic(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct {
		CategoryID string `json:"categoryId"`
		Name       string `json:"name"`
		Slug       string `json:"slug"`
		Position   int    `json:"position"`
	}
	if err := app.Decode(r, &in); err != nil || !app.IsUUID(in.CategoryID) || len(in.Name) < 2 {
		response.Fail(w, 422, "VALIDATION_ERROR", "CategoryId & nama materi wajib diisi.")
		return
	}
	slug := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(in.Slug), " ", "-"))
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(in.Name, " ", "-"))
	}
	_, err := a.DB.Exec(r.Context(), `INSERT INTO question_topics (category_id, name, slug, position) VALUES ($1,$2,$3,$4)`,
		in.CategoryID, in.Name, slug, in.Position)
	if err != nil {
		response.Fail(w, 409, "CONFLICT", "Slug materi sudah digunakan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "categories:")
	response.Created(w, map[string]bool{"created": true})
}

func updateTopic(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct {
		Name     *string `json:"name"`
		Slug     *string `json:"slug"`
		Position *int    `json:"position"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	tag, err := a.DB.Exec(r.Context(), `UPDATE question_topics SET name=COALESCE($1,name), slug=COALESCE($2,slug), position=COALESCE($3,position) WHERE id=$4`,
		in.Name, in.Slug, in.Position, r.PathValue("id"))
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "TOPIC_NOT_FOUND", "Materi tidak ditemukan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "categories:")
	response.OK(w, map[string]bool{"updated": true})
}

func deleteTopic(w http.ResponseWriter, r *http.Request, a *app.App) {
	var count int
	_ = a.DB.QueryRow(r.Context(), `SELECT count(*) FROM questions WHERE topic_id=$1 AND deleted_at IS NULL`, r.PathValue("id")).Scan(&count)
	if count > 0 {
		response.Fail(w, 409, "TOPIC_HAS_QUESTIONS", "Materi masih dipakai soal.")
		return
	}
	tag, err := a.DB.Exec(r.Context(), `DELETE FROM question_topics WHERE id=$1`, r.PathValue("id"))
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "TOPIC_NOT_FOUND", "Materi tidak ditemukan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "categories:")
	response.OK(w, map[string]bool{"deleted": true})
}

// ==================== PROFIL PENILAIAN ====================

type profileInput struct {
	Name                string         `json:"name"`
	RegulationRef       string         `json:"regulationRef"`
	DurationMinutes     int            `json:"durationMinutes"`
	TWKCount            int            `json:"twkCount"`
	TIUCount            int            `json:"tiuCount"`
	TKPCount            int            `json:"tkpCount"`
	TWKPointsPerCorrect int            `json:"twkPointsPerCorrect"`
	TIUPointsPerCorrect int            `json:"tiuPointsPerCorrect"`
	TKPWeights          map[string]int `json:"tkpWeights"`
	MinTWk              int            `json:"minTwk"`
	MinTIU              int            `json:"minTiu"`
	MinTKP              int            `json:"minTkp"`
	MinTotal            int            `json:"minTotal"`
	EffectiveFrom       string         `json:"effectiveFrom"`
	IsActive            bool           `json:"isActive"`
	Notes               string         `json:"notes"`
}

func validateProfile(in profileInput) ([]byte, error) {
	if len(in.Name) < 3 || len(in.RegulationRef) < 3 || in.DurationMinutes < 10 || in.DurationMinutes > 240 {
		return nil, responseValidation("Nama, regulasi & durasi 10–240 menit wajib diisi.")
	}
	w, err := json.Marshal(in.TKPWeights)
	if err != nil || len(in.TKPWeights) != 5 {
		return nil, responseValidation("tkpWeights wajib berisi A–E.")
	}
	return w, nil
}

func responseValidation(msg string) error { return &validationErr{msg} }

type validationErr struct{ msg string }

func (e *validationErr) Error() string { return e.msg }

func createProfile(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in profileInput
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	weights, verr := validateProfile(in)
	if verr != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", verr.Error())
		return
	}
	eff := time.Now().Format("2006-01-02")
	if in.EffectiveFrom != "" {
		eff = in.EffectiveFrom
	}
	tx, _ := a.DB.Begin(r.Context())
	if in.IsActive {
		_, _ = tx.Exec(r.Context(), `UPDATE scoring_profiles SET is_active=false`)
	}
	_, err := tx.Exec(r.Context(), `INSERT INTO scoring_profiles (name, regulation_ref, duration_minutes, twk_count, tiu_count, tkp_count,
		twk_points_per_correct, tiu_points_per_correct, tkp_weights, min_twk, min_tiu, min_tkp, min_total, effective_from, is_active, notes)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
		in.Name, in.RegulationRef, in.DurationMinutes, in.TWKCount, in.TIUCount, in.TKPCount,
		in.TWKPointsPerCorrect, in.TIUPointsPerCorrect, weights, in.MinTWk, in.MinTIU, in.MinTKP, in.MinTotal, eff, in.IsActive, in.Notes)
	if err != nil {
		tx.Rollback(r.Context())
		response.Fail(w, 409, "CONFLICT", "Gagal membuat profil penilaian (nama mungkin sudah ada).")
		return
	}
	_ = tx.Commit(r.Context())
	app.CacheClearPrefix(r.Context(), a, "")
	response.Created(w, map[string]bool{"created": true})
}

func updateProfile(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in profileInput
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	weights, verr := validateProfile(in)
	if verr != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", verr.Error())
		return
	}
	tx, _ := a.DB.Begin(r.Context())
	if in.IsActive {
		_, _ = tx.Exec(r.Context(), `UPDATE scoring_profiles SET is_active=false`)
	}
	tag, err := tx.Exec(r.Context(), `UPDATE scoring_profiles SET name=$1, regulation_ref=$2, duration_minutes=$3,
		twk_count=$4, tiu_count=$5, tkp_count=$6, twk_points_per_correct=$7, tiu_points_per_correct=$8,
		tkp_weights=$9, min_twk=$10, min_tiu=$11, min_tkp=$12, min_total=$13, is_active=$14, notes=$15, updated_at=now()
		WHERE id=$16`, in.Name, in.RegulationRef, in.DurationMinutes, in.TWKCount, in.TIUCount, in.TKPCount,
		in.TWKPointsPerCorrect, in.TIUPointsPerCorrect, weights, in.MinTWk, in.MinTIU, in.MinTKP, in.MinTotal, in.IsActive, in.Notes, r.PathValue("id"))
	if err != nil || tag.RowsAffected() == 0 {
		tx.Rollback(r.Context())
		response.Fail(w, 404, "PROFILE_NOT_FOUND", "Profil penilaian tidak ditemukan.")
		return
	}
	_ = tx.Commit(r.Context())
	app.CacheClearPrefix(r.Context(), a, "")
	response.OK(w, map[string]bool{"updated": true})
}

func deleteProfile(w http.ResponseWriter, r *http.Request, a *app.App) {
	id := r.PathValue("id")
	var used int
	_ = a.DB.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM tryouts WHERE scoring_profile_id=$1)
		+ (SELECT count(*) FROM tryout_attempts WHERE scoring_profile_id=$1)`, id).Scan(&used)
	if used > 0 {
		response.Fail(w, 409, "PROFILE_IN_USE", "Profil dipakai tryout/riwayat; tidak dapat dihapus.")
		return
	}
	tag, err := a.DB.Exec(r.Context(), `DELETE FROM scoring_profiles WHERE id=$1`, id)
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "PROFILE_NOT_FOUND", "Profil penilaian tidak ditemukan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "")
	response.OK(w, map[string]bool{"deleted": true})
}

// ==================== TRYOUT ====================

func updateTryout(w http.ResponseWriter, r *http.Request, a *app.App) {
	id := r.PathValue("id")
	var in struct {
		Title            string   `json:"title"`
		Description      *string  `json:"description"`
		ScoringProfileID string   `json:"scoringProfileId"`
		Status           string   `json:"status"`
		QuestionIDs      []string `json:"questionIds"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	tag, err := a.DB.Exec(r.Context(), `UPDATE tryouts SET title=COALESCE($1,title), description=COALESCE($2,description),
		scoring_profile_id=COALESCE($3,scoring_profile_id),
		status=COALESCE($4,status),
		published_at=CASE WHEN $4='PUBLISHED' AND published_at IS NULL THEN now() ELSE published_at END,
		updated_at=now()
		WHERE id=$5`, nullIfEmpty(in.Title), in.Description, nullIfEmpty(in.ScoringProfileID), nullIfEmpty(in.Status), id)
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "TRYOUT_NOT_FOUND", "Tryout tidak ditemukan.")
		return
	}
	if in.QuestionIDs != nil {
		tx, _ := a.DB.Begin(r.Context())
		_, _ = tx.Exec(r.Context(), `DELETE FROM tryout_questions WHERE tryout_id=$1`, id)
		for i, qid := range in.QuestionIDs {
			_, _ = tx.Exec(r.Context(), `INSERT INTO tryout_questions (tryout_id, question_id, section, position)
				SELECT $1, q.id, qc.code, $2 FROM questions q JOIN question_categories qc ON qc.id=q.category_id
				WHERE q.id=$3 AND q.status='PUBLISHED' AND q.deleted_at IS NULL ON CONFLICT DO NOTHING`, id, i+1, qid)
		}
		_ = tx.Commit(r.Context())
	}
	app.CacheClearPrefix(r.Context(), a, "")
	response.OK(w, map[string]bool{"updated": true})
}

func deleteTryout(w http.ResponseWriter, r *http.Request, a *app.App) {
	tag, err := a.DB.Exec(r.Context(), `UPDATE tryouts SET status='ARCHIVED', updated_at=now() WHERE id=$1`, r.PathValue("id"))
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "TRYOUT_NOT_FOUND", "Tryout tidak ditemukan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "")
	response.OK(w, map[string]bool{"archived": true})
}

// ==================== PENGUMUMAN & PENGGUNA ====================

func updateAnnouncement(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct {
		Title    *string `json:"title"`
		Body     *string `json:"body"`
		IsActive *bool   `json:"isActive"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	tag, err := a.DB.Exec(r.Context(), `UPDATE announcements SET title=COALESCE($1,title), body=COALESCE($2,body), is_active=COALESCE($3,is_active) WHERE id=$4`,
		in.Title, in.Body, in.IsActive, r.PathValue("id"))
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "ANNOUNCEMENT_NOT_FOUND", "Pengumuman tidak ditemukan.")
		return
	}
	response.OK(w, map[string]bool{"updated": true})
}

func deleteAnnouncement(w http.ResponseWriter, r *http.Request, a *app.App) {
	tag, err := a.DB.Exec(r.Context(), `DELETE FROM announcements WHERE id=$1`, r.PathValue("id"))
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "ANNOUNCEMENT_NOT_FOUND", "Pengumuman tidak ditemukan.")
		return
	}
	response.OK(w, map[string]bool{"deleted": true})
}

func deleteUser(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	id := r.PathValue("id")
	if id == actor.UserID {
		response.Fail(w, 422, "CANNOT_DELETE_SELF", "Tidak dapat menghapus akun sendiri.")
		return
	}
	var role string
	if err := a.DB.QueryRow(r.Context(), `SELECT role::text FROM users WHERE id=$1 AND deleted_at IS NULL`, id).Scan(&role); err != nil {
		response.Fail(w, 404, "USER_NOT_FOUND", "Pengguna tidak ditemukan.")
		return
	}
	if role == "SUPER_ADMIN" && actor.Role != "SUPER_ADMIN" {
		response.Fail(w, 403, "FORBIDDEN", "Hanya Super Admin yang dapat menghapus Super Admin lain.")
		return
	}
	tx, _ := a.DB.Begin(r.Context())
	_, _ = tx.Exec(r.Context(), `UPDATE users SET deleted_at=now(), is_suspended=true WHERE id=$1`, id)
	_, _ = tx.Exec(r.Context(), `DELETE FROM user_sessions WHERE user_id=$1`, id)
	_, _ = tx.Exec(r.Context(), `INSERT INTO audit_logs (actor_id, action, target_type, target_id) VALUES ($1,'USER_DELETE','USER',$2)`, actor.UserID, id)
	_ = tx.Commit(r.Context())
	app.CacheClearPrefix(r.Context(), a, "")
	response.OK(w, map[string]bool{"deleted": true})
}

func listQuestionFlags(w http.ResponseWriter, r *http.Request, a *app.App) {
	status := app.Query(r)["status"]
	if status == "" {
		status = "OPEN"
	}
	rows, err := a.DB.Query(r.Context(), `SELECT f.id, f.question_id, f.user_id, f.reason, f.detail, f.status, f.created_at,
		u.username, left(q.stem, 140) AS stem
		FROM question_flags f JOIN users u ON u.id=f.user_id JOIN questions q ON q.id=f.question_id
		WHERE f.status=$1 ORDER BY f.created_at DESC LIMIT 50`, status)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat laporan soal.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, qid, uid, reason, status, username, stem string
		var detail *string
		var created time.Time
		if rows.Scan(&id, &qid, &uid, &reason, &detail, &status, &created, &username, &stem) == nil {
			items = append(items, map[string]any{"id": id, "questionId": qid, "userId": uid, "reason": reason,
				"detail": detail, "status": status, "createdAt": created, "username": username, "stem": stem})
		}
	}
	response.OK(w, items)
}

func handleQuestionFlag(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		Status         string `json:"status"`
		ArchiveQuestion bool  `json:"archiveQuestion"`
		Reason         string `json:"reason"`
	}
	if err := app.Decode(r, &in); err != nil || (in.Status != "ACTIONED" && in.Status != "DISMISSED") {
		response.Fail(w, 422, "VALIDATION_ERROR", "Status harus ACTIONED atau DISMISSED.")
		return
	}
	id := r.PathValue("id")
	var qid string
	if err := a.DB.QueryRow(r.Context(), `SELECT question_id FROM question_flags WHERE id=$1 AND status='OPEN'`, id).Scan(&qid); err != nil {
		response.Fail(w, 404, "FLAG_NOT_FOUND", "Laporan soal tidak ditemukan atau selesai.")
		return
	}
	tx, _ := a.DB.Begin(r.Context())
	_, _ = tx.Exec(r.Context(), `UPDATE question_flags SET status=$1, handled_by=$2, handled_at=now() WHERE id=$3`, in.Status, actor.UserID, id)
	if in.ArchiveQuestion {
		_, _ = tx.Exec(r.Context(), `UPDATE questions SET status='ARCHIVED', updated_at=now() WHERE id=$1`, qid)
	}
	_, _ = tx.Exec(r.Context(), `INSERT INTO audit_logs (actor_id, action, target_type, target_id, metadata)
		VALUES ($1,$2,'QUESTION',$3,$4)`, actor.UserID, "QUESTION_FLAG_"+in.Status, qid, map[string]string{"flagId": id, "reason": in.Reason})
	_ = tx.Commit(r.Context())
	app.CacheClearPrefix(r.Context(), a, "")
	response.OK(w, map[string]bool{"handled": true})
}

func listAuditLogs(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT l.id, l.action, l.target_type, l.target_id, l.ip_address, l.created_at,
		COALESCE(u.username,'system') AS actor
		FROM audit_logs l LEFT JOIN users u ON u.id=l.actor_id ORDER BY l.created_at DESC LIMIT 50`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat audit log.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, action, targetType, targetID, actor string
		var ip *string
		var created time.Time
		if rows.Scan(&id, &action, &targetType, &targetID, &ip, &created, &actor) == nil {
			items = append(items, map[string]any{"id": id, "action": action, "targetType": targetType,
				"targetId": targetID, "ipAddress": ip, "createdAt": created, "actor": actor})
		}
	}
	response.OK(w, items)
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
