package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nasibwni/backend/internal/config"
	"github.com/nasibwni/backend/internal/middleware"
	"github.com/nasibwni/backend/internal/pkg/queue"
	"github.com/nasibwni/backend/internal/pkg/storage"
	"github.com/redis/go-redis/v9"
)

type App struct {
	Cfg     config.Config
	DB      *pgxpool.Pool
	Redis   *redis.Client
	Storage *storage.Service
	Queue   queue.Queue
}

func Decode(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func Actor(r *http.Request) (middleware.Actor, bool) {
	return middleware.GetActor(r)
}

func CacheGet(ctx context.Context, a *App, key string, dst any) bool {
	if a.Redis == nil {
		return false
	}
	raw, err := a.Redis.Get(ctx, key).Bytes()
	if err != nil {
		return false
	}
	return json.Unmarshal(raw, dst) == nil
}

func CacheSet(ctx context.Context, a *App, key string, value any, ttl time.Duration) {
	if a.Redis == nil {
		return
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return
	}
	_ = a.Redis.Set(ctx, key, raw, ttl).Err()
}

func CacheClearPrefix(ctx context.Context, a *App, prefix string) {
	if a.Redis == nil {
		return
	}
	iter := a.Redis.Scan(ctx, 0, prefix+"*", 100).Iterator()
	for iter.Next(ctx) {
		_ = a.Redis.Del(ctx, iter.Val()).Err()
	}
}

// Notify menulis notifikasi ke DB + publish ke Redis SSE bila preferensi pengguna mengizinkan.
func Notify(ctx context.Context, a *App, recipientID string, actorID *string, typ, subjectType, subjectID string) error {
	var prefsRaw []byte
	if err := a.DB.QueryRow(ctx, `SELECT notification_prefs FROM users WHERE id=$1`, recipientID).Scan(&prefsRaw); err != nil {
		return err
	}
	var prefs map[string]bool
	_ = json.Unmarshal(prefsRaw, &prefs)
	if enabled, ok := prefs[typ]; ok && !enabled {
		return nil
	}
	id := NewUUID()
	_, err := a.DB.Exec(ctx, `INSERT INTO notifications (id, user_id, actor_id, type, subject_type, subject_id)
		VALUES ($1,$2,$3,$4,$5,$6)`, id, recipientID, actorID, typ, subjectType, nullIfEmpty(subjectID))
	if err != nil {
		return err
	}
	payload := map[string]any{"id": id, "type": typ, "subjectType": subjectType, "subjectId": nullIfEmpty(subjectID), "actor": nil, "createdAt": time.Now()}
	if actorID != nil {
		var username, display string
		var avatar *string
		if a.DB.QueryRow(ctx, `SELECT username, display_name, avatar_key FROM users WHERE id=$1`, *actorID).Scan(&username, &display, &avatar) == nil {
			payload["actor"] = map[string]any{"id": *actorID, "username": username, "displayName": display, "avatarKey": avatar}
		}
	}
	PublishNotification(ctx, a, recipientID, payload)
	return nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func PublishNotification(ctx context.Context, a *App, userID string, payload any) {
	if a.Redis == nil {
		return
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_ = a.Redis.Publish(ctx, "notif:"+userID, raw).Err()
}

func IsUUID(s string) bool {
	if len(s) == 32 {
		for _, c := range s {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
		return true
	}
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue
		}
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// NewUUID menghasilkan UUID kanonik 8-4-4-4-12 dari 16 byte acak.
func NewUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func Query(r *http.Request) map[string]string {
	out := map[string]string{}
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			out[k] = v[0]
		}
	}
	return out
}

func Limit(q map[string]string, max int) int {
	v := strings.TrimSpace(q["limit"])
	n := max
	if v != "" {
		var parsed int
		if _, err := fmt.Sscan(v, &parsed); err == nil && parsed > 0 && parsed <= max {
			n = parsed
		}
	}
	return n
}
