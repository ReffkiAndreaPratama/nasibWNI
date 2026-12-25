package question

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/response"
)

func categories(w http.ResponseWriter, r *http.Request, a *app.App) {
	var cached []map[string]any
	if app.CacheGet(r.Context(), a, "categories:v1", &cached) {
		response.OK(w, cached)
		return
	}
	rows, err := a.DB.Query(r.Context(), `SELECT id, code::text, name, description, position FROM question_categories ORDER BY position`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat kategori.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, code, name string
		var desc *string
		var pos int
		if err := rows.Scan(&id, &code, &name, &desc, &pos); err != nil {
			continue
		}
		trows, _ := a.DB.Query(r.Context(), `SELECT id, name, slug FROM question_topics WHERE category_id=$1 ORDER BY position`, id)
		topics := []map[string]string{}
		if trows != nil {
			for trows.Next() {
				var tid, tname, tslug string
				if trows.Scan(&tid, &tname, &tslug) == nil {
					topics = append(topics, map[string]string{"id": tid, "name": tname, "slug": tslug})
				}
			}
			trows.Close()
		}
		items = append(items, map[string]any{"id": id, "code": code, "name": name, "description": desc, "position": pos, "topics": topics})
	}
	app.CacheSet(r.Context(), a, "categories:v1", items, time.Hour)
	response.OK(w, items)
}

func list(w http.ResponseWriter, r *http.Request, a *app.App) {
	q := app.Query(r)
	isGuest := true
	actor, ok := app.Actor(r)
	if ok {
		isGuest = false
	}
	limit := app.Limit(q, 20)
	if isGuest && limit > 5 {
		limit = 5
	}
	conditions := []string{"qu.status='PUBLISHED'", "qu.deleted_at IS NULL"}
	args := []any{}
	i := 1
	if v := q["category"]; v != "" {
		conditions = append(conditions, fmt.Sprintf("qu.category_id=(SELECT id FROM question_categories WHERE code::text=$%d)", i))
		args = append(args, v)
		i++
	}
	if v := q["topicId"]; app.IsUUID(v) {
		conditions = append(conditions, fmt.Sprintf("qu.topic_id=$%d", i))
		args = append(args, v)
		i++
	}
	if v := q["difficulty"]; v != "" {
		conditions = append(conditions, fmt.Sprintf("qu.difficulty::text=$%d", i))
		args = append(args, v)
		i++
	}
	if v := strings.TrimSpace(q["q"]); len(v) >= 2 {
		conditions = append(conditions, fmt.Sprintf("qu.stem ILIKE $%d", i))
		args = append(args, "%"+v+"%")
		i++
	}
	if q["bookmarked"] == "true" && !isGuest {
		conditions = append(conditions, fmt.Sprintf("EXISTS (SELECT 1 FROM question_bookmarks b WHERE b.question_id=qu.id AND b.user_id=$%d)", i))
		args = append(args, actor.UserID)
		i++
	}
	where := strings.Join(conditions, " AND ")
	args = append(args, limit+1)
	sql := fmt.Sprintf(`SELECT qu.id, qu.category_id, qu.topic_id, qu.difficulty::text, qu.stem, qu.options, qu.explanation, qu.correct_key::text, qu.version, qu.created_at,
		qc.code::text, qc.name, qt.name, qt.slug
		FROM questions qu
		JOIN question_categories qc ON qc.id=qu.category_id
		LEFT JOIN question_topics qt ON qt.id=qu.topic_id
		WHERE %s ORDER BY qu.created_at DESC, qu.id DESC LIMIT $%d`, where, i)

	rows, err := a.DB.Query(r.Context(), sql, args...)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat soal.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, catID, topicID, difficulty, stem, explanation, correctKey string
		var catCode, catName string
		var topicName, topicSlug *string
		var options json.RawMessage
		var version int
		var created time.Time
		if err := rows.Scan(&id, &catID, &topicID, &difficulty, &stem, &options, &explanation, &correctKey, &version, &created,
			&catCode, &catName, &topicName, &topicSlug); err != nil {
			continue
		}
		topic := map[string]any{"id": topicID, "name": "", "slug": ""}
		if topicName != nil {
			topic["name"] = *topicName
		}
		if topicSlug != nil {
			topic["slug"] = *topicSlug
		}
		item := map[string]any{"id": id, "category_id": catID, "topic_id": topicID, "difficulty": difficulty,
			"stem": stem, "options": options, "version": version, "created_at": created,
			"category": map[string]any{"id": catID, "code": catCode, "name": catName},
			"topic":    topic}
		if !isGuest {
			item["explanation"] = explanation
			item["correctKey"] = correctKey
		}
		items = append(items, item)
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	var cursor *string
	meta := response.Meta{Cursor: cursor, HasMore: hasMore}
	response.OKWithMeta(w, items, meta)
}

func generateQuestions(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		Count int   `json:"count"`
		Seed  int64 `json:"seed"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	if in.Count < 1 || in.Count > 100 {
		in.Count = 20
	}
	items := GenerateTIU(in.Count, in.Seed)
	created := 0
	for _, g := range items {
		opts, _ := json.Marshal(g.Options)
		var id string
		err := a.DB.QueryRow(r.Context(), `INSERT INTO questions (category_id, topic_id, difficulty, stem, options, correct_key, explanation,
			reference_note, status, created_by, reviewed_by)
			SELECT qc.id, qt.id, $1, $2, $3, $4, $5, 'SOAL GENERATOR ORISINAL (pola logika/matematika, bukan salinan)', 'PUBLISHED', $6, $6
			FROM question_categories qc JOIN question_topics qt ON qt.category_id=qc.id
			WHERE qc.code::text=$7 AND qt.slug=$8
			AND NOT EXISTS (SELECT 1 FROM questions WHERE stem=$2)
			RETURNING id`, g.Difficulty, g.Stem, opts, g.CorrectKey, g.Explanation, actor.UserID, g.CategoryCode, g.TopicSlug).Scan(&id)
		if err == nil {
			created++
		}
	}
	app.CacheClearPrefix(r.Context(), a, "")
	response.Created(w, map[string]any{"generated": len(items), "inserted": created, "note": "Soal orisinal hasil generator pola TIU"})
}

func bookmark(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	id := r.PathValue("id")
	if !app.IsUUID(id) {
		response.Fail(w, 400, "INVALID_ID", "ID soal tidak valid.")
		return
	}
	var exists bool
	_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM question_bookmarks WHERE user_id=$1 AND question_id=$2)`, actor.UserID, id).Scan(&exists)
	if exists {
		_, _ = a.DB.Exec(r.Context(), `DELETE FROM question_bookmarks WHERE user_id=$1 AND question_id=$2`, actor.UserID, id)
	} else {
		_, _ = a.DB.Exec(r.Context(), `INSERT INTO question_bookmarks (user_id, question_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, actor.UserID, id)
	}
	response.OK(w, map[string]bool{"bookmarked": !exists})
}

func mark(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	id := r.PathValue("id")
	if !app.IsUUID(id) {
		response.Fail(w, 400, "INVALID_ID", "ID soal tidak valid.")
		return
	}
	var marked bool
	_ = a.DB.QueryRow(r.Context(), `SELECT COALESCE((SELECT marked_for_review FROM user_question_states WHERE user_id=$1 AND question_id=$2), false)`, actor.UserID, id).Scan(&marked)
	next := !marked
	_, _ = a.DB.Exec(r.Context(), `INSERT INTO user_question_states (user_id, question_id, marked_for_review) VALUES ($1,$2,$3)
		ON CONFLICT (user_id, question_id) DO UPDATE SET marked_for_review=EXCLUDED.marked_for_review`, actor.UserID, id, next)
	response.OK(w, map[string]bool{"markedForReview": next})
}

func report(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	id := r.PathValue("id")
	var in struct {
		Reason string `json:"reason"`
		Detail string `json:"detail"`
	}
	if err := app.Decode(r, &in); err != nil || len(in.Reason) < 3 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Alasan laporan wajib diisi.")
		return
	}
	if !app.IsUUID(id) {
		response.Fail(w, 400, "INVALID_ID", "ID soal tidak valid.")
		return
	}
	_, err := a.DB.Exec(r.Context(), `INSERT INTO question_flags (question_id, user_id, reason, detail) VALUES ($1,$2,$3,$4)`,
		id, actor.UserID, in.Reason, in.Detail)
	if err != nil {
		response.Fail(w, 409, "CONFLICT", "Gagal mengirim laporan.")
		return
	}
	response.Created(w, map[string]bool{"reported": true})
}
