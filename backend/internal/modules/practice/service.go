package practice

import (
	"crypto/rand"
	"encoding/json"
	"math/big"
	"net/http"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/response"
)

func newID() string { return app.NewUUID() }

func listSessions(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	rows, err := a.DB.Query(r.Context(), `SELECT id, mode::text, total_questions, correct_count, started_at, completed_at, category_id, topic_id
		FROM practice_sessions WHERE user_id=$1 ORDER BY started_at DESC LIMIT 20`, actor.UserID)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat riwayat.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, mode string
		var total, correct int
		var started, completed interface{}
		var catID, topicID *string
		if rows.Scan(&id, &mode, &total, &correct, &started, &completed, &catID, &topicID) == nil {
			items = append(items, map[string]any{"id": id, "mode": mode, "total_questions": total, "correct_count": correct,
				"started_at": started, "completed_at": completed, "category_id": catID, "topic_id": topicID})
		}
	}
	response.OK(w, items)
}

func start(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		Mode       string `json:"mode"`
		Category   string `json:"category"`
		TopicID    string `json:"topicId"`
		Difficulty string `json:"difficulty"`
		Count      int    `json:"count"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	if in.Mode == "" {
		in.Mode = "LANGSUNG"
	}
	if in.Count != 5 && in.Count != 10 && in.Count != 20 {
		in.Count = 10
	}
	conds := []string{"status='PUBLISHED'", "deleted_at IS NULL"}
	args := []any{}
	if in.Category != "" {
		conds = append(conds, `category_id=(SELECT id FROM question_categories WHERE code::text=$1)`)
		args = append(args, in.Category)
	}
	if app.IsUUID(in.TopicID) {
		conds = append(conds, `topic_id=$`+itoa(len(args)+1))
		args = append(args, in.TopicID)
	}
	if in.Difficulty != "" {
		conds = append(conds, `difficulty::text=$`+itoa(len(args)+1))
		args = append(args, in.Difficulty)
	}
	rows, err := a.DB.Query(r.Context(),
		`SELECT id, version FROM questions WHERE `+joinAnd(conds)+` LIMIT 1000`, args...)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal mengambil soal.")
		return
	}
	type cand struct {
		id      string
		version int
	}
	var pool []cand
	for rows.Next() {
		var c cand
		if rows.Scan(&c.id, &c.version) == nil {
			pool = append(pool, c)
		}
	}
	rows.Close()
	if len(pool) == 0 {
		response.Fail(w, 404, "NO_QUESTIONS", "Belum ada soal untuk filter ini.")
		return
	}
	// Fisher-Yates parsial
	for i := 0; i < in.Count && i < len(pool); i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(pool)-i)))
		j := i + int(n.Int64())
		pool[i], pool[j] = pool[j], pool[i]
	}
	if in.Count < len(pool) {
		pool = pool[:in.Count]
	}

	sessionID := newID()
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memulai sesi.")
		return
	}
	defer tx.Rollback(r.Context())
	if _, err := tx.Exec(r.Context(), `INSERT INTO practice_sessions (id, user_id, mode, total_questions, topic_id, difficulty)
		VALUES ($1,$2,$3,$4,NULLIF($5,'')::uuid,NULLIF($6,'')::"Difficulty")`,
		sessionID, actor.UserID, in.Mode, len(pool), in.TopicID, in.Difficulty); err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memulai sesi latihan.")
		return
	}
	for _, c := range pool {
		if _, err := tx.Exec(r.Context(), `INSERT INTO practice_answers (session_id, question_id, question_version, is_correct) VALUES ($1,$2,$3,false)`, sessionID, c.id, c.version); err != nil {
			response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memulai sesi latihan.")
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memulai sesi latihan.")
		return
	}

	questions := []map[string]any{}
	for _, c := range pool {
		var stem, diff, code, topic string
		var opts json.RawMessage
		err := a.DB.QueryRow(r.Context(), `SELECT q.stem, q.difficulty::text, qc.code::text, qt.name, q.options
			FROM questions q JOIN question_categories qc ON qc.id=q.category_id JOIN question_topics qt ON qt.id=q.topic_id WHERE q.id=$1`, c.id).
			Scan(&stem, &diff, &code, &topic, &opts)
		if err == nil {
			questions = append(questions, map[string]any{"id": c.id, "stem": stem, "difficulty": diff, "section": code, "topic": topic, "options": opts})
		}
	}
	response.Created(w, map[string]any{"id": sessionID, "mode": in.Mode, "totalQuestions": len(questions), "questions": questions})
}

func answer(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	sid := r.PathValue("id")
	var in struct {
		QuestionID  string `json:"questionId"`
		ChosenKey   string `json:"chosenKey"`
		TimeSpentMs *int   `json:"timeSpentMs"`
	}
	if err := app.Decode(r, &in); err != nil || !app.IsUUID(sid) || !app.IsUUID(in.QuestionID) ||
		(in.ChosenKey != "A" && in.ChosenKey != "B" && in.ChosenKey != "C" && in.ChosenKey != "D" && in.ChosenKey != "E") {
		response.Fail(w, 422, "VALIDATION_ERROR", "Jawaban tidak valid.")
		return
	}
	var mode string
	var completed interface{}
	err := a.DB.QueryRow(r.Context(), `SELECT mode::text, completed_at FROM practice_sessions WHERE id=$1 AND user_id=$2`, sid, actor.UserID).Scan(&mode, &completed)
	if err != nil || completed != nil {
		response.Fail(w, 409, "SESSION_CLOSED", "Sesi latihan tidak ditemukan atau sudah selesai.")
		return
	}
	var correctKey, explanation string
	err = a.DB.QueryRow(r.Context(), `SELECT correct_key, explanation FROM questions WHERE id=$1 AND status='PUBLISHED'`, in.QuestionID).Scan(&correctKey, &explanation)
	if err != nil {
		response.Fail(w, 404, "QUESTION_NOT_FOUND", "Soal tidak ditemukan.")
		return
	}
	isCorrect := in.ChosenKey == correctKey
	tx, _ := a.DB.Begin(r.Context())
	_, _ = tx.Exec(r.Context(), `UPDATE practice_answers SET chosen_key=$1, is_correct=$2, time_spent_ms=$3, answered_at=now()
		WHERE session_id=$4 AND question_id=$5`, in.ChosenKey, isCorrect, in.TimeSpentMs, sid, in.QuestionID)
	_, _ = tx.Exec(r.Context(), `INSERT INTO user_question_states (user_id, question_id, attempt_count, correct_count, last_answer_key, last_is_correct, last_attempt_at)
		VALUES ($1,$2,1,$3,$4,$5,now())
		ON CONFLICT (user_id, question_id) DO UPDATE SET attempt_count=user_question_states.attempt_count+1,
		  correct_count=user_question_states.correct_count+EXCLUDED.correct_count, last_answer_key=EXCLUDED.last_answer_key,
		  last_is_correct=EXCLUDED.last_is_correct, last_attempt_at=now()`, actor.UserID, in.QuestionID, boolToInt(isCorrect), in.ChosenKey, isCorrect)
	_ = tx.Commit(r.Context())

	res := map[string]any{}
	if mode == "LANGSUNG" {
		res = map[string]any{"isCorrect": isCorrect, "correctKey": correctKey, "explanation": explanation}
	} else {
		res = map[string]any{"isCorrect": nil, "correctKey": nil, "explanation": nil}
	}
	response.OK(w, res)
}

func finish(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	sid := r.PathValue("id")
	detail, err := loadSession(r, a, sid, actor.UserID)
	if err != nil || detail == nil {
		response.Fail(w, 404, "SESSION_NOT_FOUND", "Sesi latihan tidak ditemukan.")
		return
	}
	if detail["completed_at"] == nil {
		correct := 0
		total := 0
		for _, row := range detail["answers"].([]map[string]any) {
			total++
			if b, ok := row["is_correct"].(bool); ok && b {
				correct++
			}
		}
		tx, _ := a.DB.Begin(r.Context())
		_, _ = tx.Exec(r.Context(), `UPDATE practice_sessions SET completed_at=now(), correct_count=$1 WHERE id=$2`, correct, sid)
		_, _ = tx.Exec(r.Context(), `INSERT INTO user_activity_daily (user_id, date, questions_answered, correct_answers)
			VALUES ($1, ((now() + interval '7 hours')::date), $2, $3)
			ON CONFLICT (user_id, date) DO UPDATE SET questions_answered=user_activity_daily.questions_answered+EXCLUDED.questions_answered,
			  correct_answers=user_activity_daily.correct_answers+EXCLUDED.correct_answers`, actor.UserID, total, correct)
		_ = tx.Commit(r.Context())
		detail = reloadSession(w, r, a, sid, actor.UserID)
	}
	response.OK(w, detail)
}

func detail(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	d, err := loadSession(r, a, r.PathValue("id"), actor.UserID)
	if err != nil || d == nil {
		response.Fail(w, 404, "SESSION_NOT_FOUND", "Sesi latihan tidak ditemukan.")
		return
	}
	response.OK(w, d)
}

func reloadSession(w http.ResponseWriter, r *http.Request, a *app.App, sid, uid string) map[string]any {
	d, _ := loadSession(r, a, sid, uid)
	return d
}

func loadSession(r *http.Request, a *app.App, sid, uid string) (map[string]any, error) {
	if !app.IsUUID(sid) {
		return nil, nil
	}
	var mode string
	var total, correct int
	var started, completed interface{}
	err := a.DB.QueryRow(r.Context(), `SELECT mode::text, total_questions, correct_count, started_at, completed_at
		FROM practice_sessions WHERE id=$1 AND user_id=$2`, sid, uid).Scan(&mode, &total, &correct, &started, &completed)
	if err != nil {
		return nil, err
	}
	rows, err := a.DB.Query(r.Context(), `SELECT pa.question_id, pa.chosen_key, pa.is_correct, q.stem, q.options, q.correct_key, q.explanation, qc.code::text, qt.name
		FROM practice_answers pa JOIN questions q ON q.id=pa.question_id
		JOIN question_categories qc ON qc.id=q.category_id JOIN question_topics qt ON qt.id=q.topic_id
		WHERE pa.session_id=$1 ORDER BY pa.question_id`, sid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	answers := []map[string]any{}
	for rows.Next() {
		var qid string
		var chosen *string
		var isCorrect bool
		var stem, correctKey, explanation, code, topic string
		var opts json.RawMessage
		if rows.Scan(&qid, &chosen, &isCorrect, &stem, &opts, &correctKey, &explanation, &code, &topic) != nil {
			continue
		}
		item := map[string]any{"questionId": qid, "chosenKey": chosen, "isCorrect": isCorrect, "stem": stem, "options": opts, "section": code, "topic": topic}
		if completed != nil || mode == "LANGSUNG" {
			item["correctKey"] = correctKey
			item["explanation"] = explanation
		}
		answers = append(answers, item)
	}
	return map[string]any{"id": sid, "mode": mode, "completedAt": completed, "startedAt": started,
		"totalQuestions": total, "correctCount": correct, "answers": answers}, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func joinAnd(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " AND "
		}
		out += p
	}
	return out
}
