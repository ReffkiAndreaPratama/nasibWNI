package tryout

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/queue"
	"github.com/nasibwni/backend/internal/pkg/response"
	"github.com/nasibwni/backend/internal/pkg/scoring"
)

func newID() string { return app.NewUUID() }

func list(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	rows, err := a.DB.Query(r.Context(), `
		SELECT t.id, t.title, t.description, sp.name, sp.regulation_ref, sp.duration_minutes,
		       sp.twk_count, sp.tiu_count, sp.tkp_count, sp.min_twk, sp.min_tiu, sp.min_tkp, sp.min_total,
		       (SELECT count(*) FROM tryout_questions tq WHERE tq.tryout_id=t.id)
		FROM tryouts t JOIN scoring_profiles sp ON sp.id=t.scoring_profile_id
		WHERE t.status='PUBLISHED' ORDER BY t.published_at DESC NULLS LAST`)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat tryout.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, title, spName, ref string
		var desc *string
		var dur, twkC, tiuC, tkpC, minT, minI, minK, minTotal, qCount int
		if rows.Scan(&id, &title, &desc, &spName, &ref, &dur, &twkC, &tiuC, &tkpC, &minT, &minI, &minK, &minTotal, &qCount) == nil {
			history := []map[string]any{}
			hrows, herr := a.DB.Query(r.Context(), `SELECT total_score, passed, submitted_at FROM tryout_attempts
				WHERE tryout_id=$1 AND user_id=$2 AND status='SUBMITTED' ORDER BY submitted_at DESC LIMIT 5`, id, actor.UserID)
			if herr == nil {
				for hrows.Next() {
					var total *int
					var passed *bool
					var submitted *time.Time
					if hrows.Scan(&total, &passed, &submitted) == nil {
						history = append(history, map[string]any{"totalScore": total, "passed": passed, "submittedAt": submitted})
					}
				}
				hrows.Close()
			}
			items = append(items, map[string]any{"id": id, "title": title, "description": desc, "questionCount": qCount,
				"myHistory": history,
				"scoringProfile": map[string]any{"name": spName, "regulationRef": ref, "durationMinutes": dur,
					"twkCount": twkC, "tiuCount": tiuC, "tkpCount": tkpC,
					"minTwk": minT, "minTiu": minI, "minTkp": minK, "minTotal": minTotal}})
		}
	}
	response.OK(w, items)
}

func start(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		TryoutID string `json:"tryoutId"`
	}
	if err := app.Decode(r, &in); err != nil || !app.IsUUID(in.TryoutID) {
		response.Fail(w, 422, "VALIDATION_ERROR", "ID tryout tidak valid.")
		return
	}
	var spID string
	var dur int
	err := a.DB.QueryRow(r.Context(), `SELECT scoring_profile_id, sp.duration_minutes
		FROM tryouts t JOIN scoring_profiles sp ON sp.id=t.scoring_profile_id
		WHERE t.id=$1 AND t.status='PUBLISHED'`, in.TryoutID).Scan(&spID, &dur)
	if err != nil {
		response.Fail(w, 404, "TRYOUT_NOT_FOUND", "Tryout tidak ditemukan atau belum dibuka.")
		return
	}
	rows, err := a.DB.Query(r.Context(), `
		SELECT q.id, q.version, tq.position, qc.code::text, q.stem, q.options
		FROM tryout_questions tq JOIN questions q ON q.id=tq.question_id
		JOIN question_categories qc ON qc.id=q.category_id
		WHERE tq.tryout_id=$1 ORDER BY tq.position`, in.TryoutID)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat soal.")
		return
	}
	type qrow struct {
		id, section, stem string
		version, position int
		options           json.RawMessage
	}
	var qs []qrow
	for rows.Next() {
		var q qrow
		if rows.Scan(&q.id, &q.version, &q.position, &q.section, &q.stem, &q.options) == nil {
			qs = append(qs, q)
		}
	}
	rows.Close()
	if len(qs) == 0 {
		response.Fail(w, 409, "TRYOUT_EMPTY", "Paket tryout belum memiliki soal.")
		return
	}

	attemptID := newID()
	expiresAt := time.Now().Add(time.Duration(dur) * time.Minute)
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memulai sesi.")
		return
	}
	defer tx.Rollback(r.Context())
	_, err = tx.Exec(r.Context(), `INSERT INTO tryout_attempts (id, user_id, tryout_id, scoring_profile_id, expires_at, empty_count)
		VALUES ($1,$2,$3,$4,$5,$6)`, attemptID, actor.UserID, in.TryoutID, spID, expiresAt, len(qs))
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal membuat sesi.")
		return
	}
	for _, q := range qs {
		_, _ = tx.Exec(r.Context(), `INSERT INTO tryout_answers (attempt_id, question_id, question_version) VALUES ($1,$2,$3)`, attemptID, q.id, q.version)
	}
	_ = tx.Commit(r.Context())

	// Auto-submit terjadwal via Redis ZSET (worker memindahkan ke queue saat jatuh tempo)
	payload, _ := json.Marshal(map[string]string{"attemptId": attemptID})
	_ = a.Queue.Enqueue(r.Context(), queue.Job{Type: queue.JobAutoSubmit, Payload: payload}, time.Duration(dur)*time.Minute)

	questions := []map[string]any{}
	for _, q := range qs {
		questions = append(questions, map[string]any{"id": q.id, "position": q.position, "section": q.section, "stem": q.stem, "options": q.options})
	}
	response.Created(w, map[string]any{"id": attemptID, "tryoutId": in.TryoutID, "expiresAt": expiresAt, "durationMinutes": dur, "questions": questions})
}

func saveAnswer(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	aid := r.PathValue("id")
	qid := r.PathValue("questionId")
	var in struct {
		ChosenKey *string `json:"chosenKey"`
		IsFlagged *bool   `json:"isFlagged"`
	}
	if err := app.Decode(r, &in); err != nil || !app.IsUUID(aid) || !app.IsUUID(qid) {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	if in.ChosenKey != nil && !validChoice(*in.ChosenKey) {
		response.Fail(w, 422, "VALIDATION_ERROR", "Pilihan jawaban harus A–E.")
		return
	}
	var status string
	var expires time.Time
	err := a.DB.QueryRow(r.Context(), `SELECT status::text, expires_at FROM tryout_attempts WHERE id=$1 AND user_id=$2`, aid, actor.UserID).Scan(&status, &expires)
	if err != nil {
		response.Fail(w, 404, "ATTEMPT_NOT_FOUND", "Sesi tryout tidak ditemukan.")
		return
	}
	if status != "IN_PROGRESS" {
		response.Fail(w, 409, "ATTEMPT_LOCKED", "Jawaban sudah dikunci.")
		return
	}
	if !time.Now().Before(expires) {
		response.Fail(w, 409, "TIME_EXPIRED", "Waktu tryout telah habis.")
		return
	}
	tx, _ := a.DB.Begin(r.Context())
	if in.ChosenKey != nil {
		_, _ = tx.Exec(r.Context(), `UPDATE tryout_answers SET chosen_key=$1, answered_at=now() WHERE attempt_id=$2 AND question_id=$3`, *in.ChosenKey, aid, qid)
	}
	if in.IsFlagged != nil {
		_, _ = tx.Exec(r.Context(), `UPDATE tryout_answers SET is_flagged=$1 WHERE attempt_id=$2 AND question_id=$3`, *in.IsFlagged, aid, qid)
	}
	var flagged, answered, total int
	_ = tx.QueryRow(r.Context(), `SELECT count(*) FILTER (WHERE is_flagged), count(*) FILTER (WHERE chosen_key IS NOT NULL), count(*) FROM tryout_answers WHERE attempt_id=$1`, aid).Scan(&flagged, &answered, &total)
	_, _ = tx.Exec(r.Context(), `UPDATE tryout_attempts SET flagged_count=$1, empty_count=$2 WHERE id=$3`, flagged, total-answered, aid)
	_ = tx.Commit(r.Context())
	response.OK(w, map[string]any{"saved": true, "flaggedCount": flagged})
}

func submit(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	aid := r.PathValue("id")
	res, err := SubmitAttempt(r, a, aid, actor.UserID, "USER")
	if err != nil {
		response.Fail(w, err.Status, err.Code, err.Message)
		return
	}
	response.OK(w, res)
}

type SubmitError struct {
	Status  int
	Code    string
	Message string
}

func (e *SubmitError) Error() string { return e.Message }

// SubmitAttempt dipakai juga oleh worker untuk auto-submit saat waktu habis.
func SubmitAttempt(r *http.Request, a *app.App, aid, userID, reason string) (map[string]any, *SubmitError) {
	if !app.IsUUID(aid) {
		return nil, &SubmitError{400, "INVALID_ID", "ID sesi tidak valid."}
	}
	var uid, status, profileID string
	var expires time.Time
	var twkS, tiuS, tkpS, totalS *int
	var passed *bool
	var correctCount, wrongCount, emptyCount int
	err := a.DB.QueryRow(r.Context(), `
		SELECT user_id, status::text, scoring_profile_id::text, expires_at, twk_score, tiu_score, tkp_score, total_score, passed, correct_count, wrong_count, empty_count
		FROM tryout_attempts WHERE id=$1`, aid).
		Scan(&uid, &status, &profileID, &expires, &twkS, &tiuS, &tkpS, &totalS, &passed, &correctCount, &wrongCount, &emptyCount)
	if err != nil {
		return nil, &SubmitError{404, "ATTEMPT_NOT_FOUND", "Sesi tryout tidak ditemukan."}
	}
	if userID != "" && uid != userID {
		return nil, &SubmitError{403, "FORBIDDEN", "Sesi ini bukan milik Anda."}
	}
	if status != "IN_PROGRESS" {
		return map[string]any{"attemptId": aid, "status": status, "twkScore": val(twkS), "tiuScore": val(tiuS),
			"tkpScore": val(tkpS), "totalScore": val(totalS), "passed": passed != nil && *passed,
			"correctCount": correctCount, "wrongCount": wrongCount, "emptyCount": emptyCount}, nil
	}
	if reason == "USER" && !time.Now().Before(expires) {
		return nil, &SubmitError{409, "TIME_EXPIRED", "Waktu tryout telah habis; jawaban dikunci sistem."}
	}

	var p scoring.Profile
	var weightsRaw json.RawMessage
	err = a.DB.QueryRow(r.Context(), `SELECT duration_minutes, twk_points_per_correct, tiu_points_per_correct, tkp_weights, min_twk, min_tiu, min_tkp, min_total
		FROM scoring_profiles WHERE id=$1`, profileID).
		Scan(&p.DurationMinutes, &p.TWKPointsPerCorrect, &p.TIUPointsPerCorrect, &weightsRaw, &p.MinTWk, &p.MinTIU, &p.MinTKP, &p.MinTotal)
	if err != nil {
		return nil, &SubmitError{500, "INTERNAL_ERROR", "Profil penilaian tidak ditemukan."}
	}
	_ = json.Unmarshal(weightsRaw, &p.TKPWeights)

	rows, err := a.DB.Query(r.Context(), `SELECT ta.question_id, qc.code::text, q.correct_key, ta.chosen_key
		FROM tryout_answers ta JOIN questions q ON q.id=ta.question_id JOIN question_categories qc ON qc.id=q.category_id
		WHERE ta.attempt_id=$1`, aid)
	if err != nil {
		return nil, &SubmitError{500, "INTERNAL_ERROR", "Gagal membaca jawaban."}
	}
	type gradedAnswer struct {
		questionID string
		scoring.Answer
	}
	var graded []gradedAnswer
	var answers []scoring.Answer
	for rows.Next() {
		var qid, section, correct string
		var chosen *string
		if rows.Scan(&qid, &section, &correct, &chosen) == nil {
			ch := ""
			if chosen != nil {
				ch = *chosen
			}
			ans := scoring.Answer{Section: section, CorrectKey: correct, ChosenKey: ch}
			graded = append(graded, gradedAnswer{questionID: qid, Answer: ans})
			answers = append(answers, ans)
		}
	}
	rows.Close()
	result := scoring.ScoreAttempt(p, answers)

	newStatus := "SUBMITTED"
	if reason == "EXPIRED" {
		newStatus = "EXPIRED"
	}
	tx, _ := a.DB.Begin(r.Context())
	_, _ = tx.Exec(r.Context(), `UPDATE tryout_attempts SET status=$1, submitted_at=now(), twk_score=$2, tiu_score=$3, tkp_score=$4,
		total_score=$5, passed=$6, correct_count=$7, wrong_count=$8, empty_count=$9 WHERE id=$10`,
		newStatus, result.TWkScore, result.TIUScore, result.TKPScore, result.TotalScore, result.Passed,
		result.CorrectCount, result.WrongCount, result.EmptyCount, aid)
	for _, ans := range graded {
		award := 0
		switch ans.Section {
		case "TWK":
			if ans.ChosenKey == ans.CorrectKey {
				award = p.TWKPointsPerCorrect
			}
		case "TIU":
			if ans.ChosenKey == ans.CorrectKey {
				award = p.TIUPointsPerCorrect
			}
		case "TKP":
			award = p.TKPWeights[ans.ChosenKey]
		}
		_, _ = tx.Exec(r.Context(), `UPDATE tryout_answers SET score_awarded=$1 WHERE attempt_id=$2 AND question_id=$3`, award, aid, ans.questionID)
	}
	_ = tx.Commit(r.Context())
	return map[string]any{"attemptId": aid, "status": newStatus,
		"twkScore": result.TWkScore, "tiuScore": result.TIUScore, "tkpScore": result.TKPScore,
		"totalScore": result.TotalScore, "passed": result.Passed,
		"correctCount": result.CorrectCount, "wrongCount": result.WrongCount, "emptyCount": result.EmptyCount}, nil
}

func detail(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	aid := r.PathValue("id")
	var status, title string
	var started, expires interface{}
	var submitted interface{}
	var twkS, tiuS, tkpS, totalS *int
	var passed *bool
	var minT, minI, minK, minTotal int
	err := a.DB.QueryRow(r.Context(), `
		SELECT ta.status::text, t.title, ta.started_at, ta.expires_at, ta.submitted_at,
		       ta.twk_score, ta.tiu_score, ta.tkp_score, ta.total_score, ta.passed,
		       sp.min_twk, sp.min_tiu, sp.min_tkp, sp.min_total
		FROM tryout_attempts ta JOIN tryouts t ON t.id=ta.tryout_id JOIN scoring_profiles sp ON sp.id=ta.scoring_profile_id
		WHERE ta.id=$1 AND ta.user_id=$2`, aid, actor.UserID).
		Scan(&status, &title, &started, &expires, &submitted, &twkS, &tiuS, &tkpS, &totalS, &passed, &minT, &minI, &minK, &minTotal)
	if err != nil {
		response.Fail(w, 404, "ATTEMPT_NOT_FOUND", "Sesi tryout tidak ditemukan.")
		return
	}
	reviewReady := status != "IN_PROGRESS"
	rows, err := a.DB.Query(r.Context(), `
		SELECT ta.question_id, q.stem, q.options, q.correct_key, q.explanation, ta.chosen_key, ta.is_flagged, ta.score_awarded, qc.code::text
		FROM tryout_answers ta JOIN questions q ON q.id=ta.question_id JOIN question_categories qc ON qc.id=q.category_id
		WHERE ta.attempt_id=$1`, aid)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat jawaban.")
		return
	}
	defer rows.Close()
	answers := []map[string]any{}
	for rows.Next() {
		var qid, stem, correctKey, explanation, section string
		var opts json.RawMessage
		var chosen *string
		var flagged bool
		var award int
		if rows.Scan(&qid, &stem, &opts, &correctKey, &explanation, &chosen, &flagged, &award, &section) != nil {
			continue
		}
		item := map[string]any{"questionId": qid, "section": section, "stem": stem, "options": opts,
			"chosenKey": chosen, "isFlagged": flagged, "scoreAwarded": award}
		if reviewReady {
			item["correctKey"] = correctKey
			item["explanation"] = explanation
		}
		answers = append(answers, item)
	}
	var scores any
	if reviewReady {
		scores = map[string]any{"twk": val(twkS), "tiu": val(tiuS), "tkp": val(tkpS), "total": val(totalS),
			"passed":     passed != nil && *passed,
			"thresholds": map[string]int{"minTwk": minT, "minTiu": minI, "minTkp": minK, "minTotal": minTotal}}
	}
	response.OK(w, map[string]any{"id": aid, "status": status, "title": title, "startedAt": started, "expiresAt": expires,
		"submittedAt": submitted, "scores": scores, "answers": answers})
}

func val(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func validChoice(s string) bool {
	return strings.Contains("ABCDE", s) && len(s) == 1
}
