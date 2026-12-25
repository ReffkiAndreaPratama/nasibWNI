package dashboard

import (
	"net/http"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/middleware"
	"github.com/nasibwni/backend/internal/pkg/response"
)

func Register(mux *http.ServeMux, a *app.App) {
	mux.Handle("GET /api/v1/dashboard", middleware.Auth(a.Cfg.JWTSecret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, _ := app.Actor(r)
		var answered, correct, tryouts, posts, followers, interactions, today int
		_ = a.DB.QueryRow(r.Context(), `SELECT COALESCE(sum(questions_answered),0), COALESCE(sum(correct_answers),0),
			COALESCE(sum(tryouts_submitted),0) FROM user_activity_daily WHERE user_id=$1`, actor.UserID).Scan(&answered, &correct, &tryouts)
		_ = a.DB.QueryRow(r.Context(), `SELECT count(*) FROM posts WHERE user_id=$1 AND status='VISIBLE' AND deleted_at IS NULL`, actor.UserID).Scan(&posts)
		_ = a.DB.QueryRow(r.Context(), `SELECT count(*) FROM follows WHERE following_id=$1`, actor.UserID).Scan(&followers)
		_ = a.DB.QueryRow(r.Context(), `SELECT count(*) FROM notifications WHERE user_id=$1 AND type IN ('POST_LIKE','POST_COMMENT','COMMENT_REPLY')`, actor.UserID).Scan(&interactions)
		_ = a.DB.QueryRow(r.Context(), `SELECT COALESCE(questions_answered,0) FROM user_activity_daily WHERE user_id=$1 AND date=((now()+interval '7 hours')::date)`, actor.UserID).Scan(&today)

		var last map[string]any
		var ltID, ltTitle string
		var total *int
		var passed *bool
		err := a.DB.QueryRow(r.Context(), `SELECT ta.id, t.title, ta.total_score, ta.passed FROM tryout_attempts ta
			JOIN tryouts t ON t.id=ta.tryout_id WHERE ta.user_id=$1 AND ta.status<>'IN_PROGRESS' ORDER BY ta.submitted_at DESC LIMIT 1`, actor.UserID).Scan(&ltID, &ltTitle, &total, &passed)
		if err == nil {
			last = map[string]any{"id": ltID, "totalScore": total, "passed": passed, "tryout": map[string]string{"title": ltTitle}}
		}

		stats := []map[string]any{}
		rows, _ := a.DB.Query(r.Context(), `SELECT qc.code::text, count(*)::int, count(*) FILTER (WHERE pa.is_correct)::int
			FROM practice_answers pa JOIN practice_sessions ps ON ps.id=pa.session_id
			JOIN questions q ON q.id=pa.question_id JOIN question_categories qc ON qc.id=q.category_id
			WHERE ps.user_id=$1 GROUP BY qc.code`, actor.UserID)
		if rows != nil {
			for rows.Next() {
				var section string
				var tot, cor int
				if rows.Scan(&section, &tot, &cor) == nil {
					acc := 0
					if tot > 0 {
						acc = cor * 100 / tot
					}
					stats = append(stats, map[string]any{"section": section, "total": tot, "correct": cor, "accuracy": acc})
				}
			}
			rows.Close()
		}
		activity := []map[string]any{}
		arows, _ := a.DB.Query(r.Context(), `SELECT date, questions_answered FROM user_activity_daily WHERE user_id=$1 ORDER BY date DESC LIMIT 14`, actor.UserID)
		if arows != nil {
			for arows.Next() {
				var d time.Time
				var n int
				if arows.Scan(&d, &n) == nil {
					activity = append(activity, map[string]any{"date": d.Format("2006-01-02"), "questionsAnswered": n})
				}
			}
			arows.Close()
		}
		var goalTarget int
		_ = a.DB.QueryRow(r.Context(), `SELECT COALESCE((SELECT daily_question_target FROM user_goals WHERE user_id=$1),20)`, actor.UserID).Scan(&goalTarget)

		// Streak: hari berturut-turut hingga hari ini atau kemarin (WIB)
		streak := 0
		dayRows, _ := a.DB.Query(r.Context(), `SELECT date FROM user_activity_daily WHERE user_id=$1 AND questions_answered>0 ORDER BY date DESC LIMIT 60`, actor.UserID)
		activeDays := map[string]bool{}
		if dayRows != nil {
			for dayRows.Next() {
				var d time.Time
				if dayRows.Scan(&d) == nil {
					activeDays[d.Format("2006-01-02")] = true
				}
			}
			dayRows.Close()
		}
		cursorDay := time.Now().Add(7 * time.Hour)
		if !activeDays[cursorDay.Format("2006-01-02")] {
			cursorDay = cursorDay.AddDate(0, 0, -1)
		}
		for activeDays[cursorDay.Format("2006-01-02")] {
			streak++
			cursorDay = cursorDay.AddDate(0, 0, -1)
		}

		// Tren skor tryout & proyeksi sederhana (rata-rata delta 5 percobaan terakhir)
		scoreHistory := []int{}
		trRows, _ := a.DB.Query(r.Context(), `SELECT total_score FROM tryout_attempts
			WHERE user_id=$1 AND total_score IS NOT NULL ORDER BY submitted_at DESC LIMIT 5`, actor.UserID)
		if trRows != nil {
			for trRows.Next() {
				var sc int
				if trRows.Scan(&sc) == nil {
					scoreHistory = append(scoreHistory, sc)
				}
			}
			trRows.Close()
		}
		projection := 0
		if len(scoreHistory) >= 2 {
			delta := 0
			for i := 0; i < len(scoreHistory)-1; i++ {
				delta += scoreHistory[i] - scoreHistory[i+1]
			}
			projection = scoreHistory[0] + delta/(len(scoreHistory)-1)
		} else if len(scoreHistory) == 1 {
			projection = scoreHistory[0]
		}
		if projection < 0 {
			projection = 0
		}
		if projection > 550 {
			projection = 550
		}
		// UI menampilkan riwayat kronologis (lama → terbaru); query di atas terbaru dulu.
		for i, j := 0, len(scoreHistory)-1; i < j; i, j = i+1, j-1 {
			scoreHistory[i], scoreHistory[j] = scoreHistory[j], scoreHistory[i]
		}

		badges := []map[string]string{}
		if answered >= 10 {
			badges = append(badges, map[string]string{"name": "Pemula Rajin", "description": "Menyelesaikan ≥ 10 soal"})
		}
		if streak >= 3 {
			badges = append(badges, map[string]string{"name": "Konsisten 3 Hari", "description": "Belajar 3 hari berturut-turut"})
		}
		if maxScore(scoreHistory) >= 150 {
			badges = append(badges, map[string]string{"name": "Lolos Ambang Batas", "description": "Meraih skor tryout ≥ 150"})
		}
		if posts >= 3 {
			badges = append(badges, map[string]string{"name": "Suara Komunitas", "description": "Menerbitkan ≥ 3 postingan"})
		}

		acc := 0
		if answered > 0 {
			acc = correct * 100 / answered
		}
		response.OK(w, map[string]any{
			"summary": map[string]any{"questionsAnswered": answered, "accuracy": acc, "tryoutsSubmitted": tryouts,
				"postsCreated": posts, "followers": followers, "interactionsReceived": interactions, "todayQuestions": today, "streak": streak},
			"lastTryout": last, "subtestStats": stats, "goal": map[string]any{"dailyQuestionTarget": goalTarget},
			"activity": activity, "scoreHistory": scoreHistory, "projectedScore": projection, "badges": badges,
			"recommendations": []map[string]string{
				{"title": "Perkuat bank soal TWK/TIU/TKP", "description": "Latihan terarah sesuai materi yang ingin dikuasai.", "href": "/bank-soal"},
				{"title": "Simulasi tryout SKD", "description": "Ukur kesiapan dengan batas waktu dan penilaian aktif.", "href": "/tryout"},
			},
		})
	})))
}

func maxScore(xs []int) int {
	m := 0
	for _, x := range xs {
		if x > m {
			m = x
		}
	}
	return m
}
