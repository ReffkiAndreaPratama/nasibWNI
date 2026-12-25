package notification

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/response"
)

func list(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	q := app.Query(r)
	limit := app.Limit(q, 20)
	cond := "n.user_id=$1"
	if q["unread"] == "true" {
		cond += " AND n.read_at IS NULL"
	}
	rows, err := a.DB.Query(r.Context(), `
		SELECT n.id, n.type::text, n.subject_type::text, n.subject_id::text, n.read_at, n.created_at,
		       u.id, u.username, u.display_name, u.avatar_key
		FROM notifications n LEFT JOIN users u ON u.id=n.actor_id
		WHERE `+cond+` ORDER BY n.created_at DESC, n.id DESC LIMIT $2`, actor.UserID, limit+1)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat notifikasi.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, typ, subjectType string
		var subjectID *string
		var readAt interface{}
		var created time.Time
		var actorID *string
		var username, display *string
		var avatar *string
		if rows.Scan(&id, &typ, &subjectType, &subjectID, &readAt, &created, &actorID, &username, &display, &avatar) != nil {
			continue
		}
		var actor any
		if actorID != nil && username != nil && display != nil {
			actor = map[string]any{"id": *actorID, "username": *username, "displayName": *display, "avatarKey": avatar}
		}
		items = append(items, map[string]any{"id": id, "type": typ, "subjectType": subjectType, "subjectId": subjectID,
			"actor": actor, "readAt": readAt, "createdAt": created})
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	var unread int
	_ = a.DB.QueryRow(r.Context(), `SELECT count(*) FROM notifications WHERE user_id=$1 AND read_at IS NULL`, actor.UserID).Scan(&unread)
	response.OKWithMeta(w, map[string]any{"items": items, "unreadCount": unread}, response.Meta{HasMore: hasMore})
}

func markRead(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		ID  *string `json:"id"`
		All bool    `json:"all"`
	}
	if err := app.Decode(r, &in); err != nil || (!in.All && in.ID == nil) {
		response.Fail(w, 400, "INVALID_INPUT", "Tentukan id notifikasi atau all: true.")
		return
	}
	var tag interface{}
	if in.All {
		tag, _ = a.DB.Exec(r.Context(), `UPDATE notifications SET read_at=now() WHERE user_id=$1 AND read_at IS NULL`, actor.UserID)
	} else {
		tag, _ = a.DB.Exec(r.Context(), `UPDATE notifications SET read_at=now() WHERE user_id=$1 AND id=$2 AND read_at IS NULL`, actor.UserID, *in.ID)
	}
	updated := 0
	if t, ok := tag.(interface{ RowsAffected() int64 }); ok {
		updated = int(t.RowsAffected())
	}
	response.OK(w, map[string]int{"updated": updated})
}

func publicAnnouncements(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT id, title, body, created_at FROM announcements
		WHERE is_active=true AND (starts_at IS NULL OR starts_at<=now()) AND (ends_at IS NULL OR ends_at>=now())
		ORDER BY created_at DESC LIMIT 5`)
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

func stream(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	flusher, ok := w.(http.Flusher)
	if !ok {
		response.Fail(w, 500, "STREAM_UNSUPPORTED", "Server tidak mendukung SSE.")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	_, _ = w.Write([]byte(": terhubung\n\n"))
	flusher.Flush()

	pubsub := a.Redis.Subscribe(r.Context(), "notif:"+actor.UserID)
	defer pubsub.Close()
	ch := pubsub.Channel()
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			_, _ = w.Write([]byte(": keepalive\n\n"))
			flusher.Flush()
		case msg, ok := <-ch:
			if !ok {
				return
			}
			var payload any
			_ = json.Unmarshal([]byte(msg.Payload), &payload)
			raw, _ := json.Marshal(payload)
			_, _ = w.Write([]byte("event: notification\ndata: " + string(raw) + "\n\n"))
			flusher.Flush()
		}
	}
}
