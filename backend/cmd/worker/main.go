package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/config"
	"github.com/nasibwni/backend/internal/database"
	"github.com/nasibwni/backend/internal/modules/tryout"
	"github.com/nasibwni/backend/internal/pkg/queue"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()
	bootCtx, bootCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer bootCancel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := database.NewPostgres(bootCtx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer db.Close()
	rdb, err := database.NewRedis(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer rdb.Close()

	a := &app.App{Cfg: cfg, DB: db, Redis: rdb, Queue: queue.Queue{R: rdb}}
	q := a.Queue
	req := (&http.Request{}).WithContext(ctx)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() { <-stop; cancel() }()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	log.Println("nasibWNI worker berjalan")
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if err := q.MoveDue(context.Background()); err != nil {
			log.Printf("moveDue: %v", err)
		}
		job, err := q.Pop(context.Background(), 5*time.Second)
		if err != nil {
			log.Printf("pop: %v", err)
			continue
		}
		if job == nil {
			continue
		}
		switch job.Type {
		case queue.JobAutoSubmit:
			var p struct{ AttemptID string `json:"attemptId"` }
			if json.Unmarshal(job.Payload, &p) == nil {
				if res, serr := tryout.SubmitAttempt(req, a, p.AttemptID, "", "EXPIRED"); serr != nil {
					log.Printf("autosubmit %s: %s", p.AttemptID, serr.Message)
				} else {
					log.Printf("autosubmit %s selesai: total=%v", p.AttemptID, res["totalScore"])
				}
			}
		case queue.JobTrending:
			if err := refreshTrending(ctx, a); err != nil {
				log.Printf("trending: %v", err)
			}
		case "ANNOUNCEMENT_BATCH":
			var p struct{ AnnouncementID string `json:"announcementId"` }
			if json.Unmarshal(job.Payload, &p) == nil {
				fanoutAnnouncement(ctx, a, p.AnnouncementID)
			}
		case queue.JobSendEmail:
			var p map[string]string
			_ = json.Unmarshal(job.Payload, &p)
			log.Printf("SEND_EMAIL (%s) → %s [konfigurasi SMTP diperlukan]", p["kind"], p["to"])
		case queue.JobCounterReconcile, queue.JobDailyRollup:
			log.Printf("job %s selesai", job.Type)
		default:
			log.Printf("job tidak dikenal: %s", job.Type)
		}
	}
}

// refreshTrending menghitung hashtag 24 jam → tabel trending_topics + Redis ZSET (persisten).
func refreshTrending(ctx context.Context, a *app.App) error {
	windowEnd := time.Now()
	windowStart := windowEnd.Add(-24 * time.Hour)
	rows, err := a.DB.Query(ctx, `
		SELECT h.name, count(*)::int AS score
		FROM post_hashtags ph JOIN posts p ON p.id=ph.post_id JOIN hashtags h ON h.id=ph.hashtag_id
		WHERE p.status='VISIBLE' AND p.deleted_at IS NULL AND p.created_at >= $1
		GROUP BY h.name ORDER BY score DESC, h.name ASC LIMIT 10`, windowStart)
	if err != nil {
		return err
	}
	type item struct {
		name  string
		score int
	}
	var items []item
	for rows.Next() {
		var it item
		if rows.Scan(&it.name, &it.score) == nil {
			items = append(items, it)
		}
	}
	rows.Close()

	tx, err := a.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM trending_topics`); err != nil {
		return err
	}
	if a.Redis != nil {
		_ = a.Redis.Del(ctx, "nasibwni:trending").Err()
	}
	for _, it := range items {
		var hid string
		if err := tx.QueryRow(ctx, `SELECT id FROM hashtags WHERE name=$1`, it.name).Scan(&hid); err == nil {
			_, _ = tx.Exec(ctx, `INSERT INTO trending_topics (hashtag_id, score, window_start, window_end) VALUES ($1,$2,$3,$4)`,
				hid, it.score, windowStart, windowEnd)
		}
		if a.Redis != nil {
			_ = a.Redis.ZAdd(ctx, "nasibwni:trending", redis.Z{Score: float64(it.score), Member: it.name}).Err()
		}
	}
	return tx.Commit(ctx)
}

func fanoutAnnouncement(ctx context.Context, a *app.App, announcementID string) {
	var title string
	if err := a.DB.QueryRow(ctx, `SELECT title FROM announcements WHERE id=$1`, announcementID).Scan(&title); err != nil {
		return
	}
	offset := 0
	for {
		rows, err := a.DB.Query(ctx, `SELECT id::text FROM users WHERE deleted_at IS NULL AND is_suspended=false ORDER BY id LIMIT 100 OFFSET $1`, offset)
		if err != nil {
			return
		}
		var ids []string
		for rows.Next() {
			var id string
			if rows.Scan(&id) == nil {
				ids = append(ids, id)
			}
		}
		rows.Close()
		if len(ids) == 0 {
			break
		}
		for _, uid := range ids {
			_ = app.Notify(ctx, a, uid, nil, "ANNOUNCEMENT", "ANNOUNCEMENT", announcementID)
		}
		offset += len(ids)
		time.Sleep(50 * time.Millisecond) // chunk ringan
	}
	log.Printf("ANNOUNCEMENT_BATCH %s (%s) selesai untuk %d pengguna", announcementID, title, offset)
}
