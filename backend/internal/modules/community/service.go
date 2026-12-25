package community

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/queue"
	"github.com/nasibwni/backend/internal/pkg/response"
)

var hashtagRe = regexp.MustCompile(`#([a-zA-Z0-9_]{2,50})`)

type cursor struct {
	CreatedAt string `json:"createdAt"`
	ID        string `json:"id"`
}

func newID() string { return app.NewUUID() }

func decodeCursor(s string) *cursor {
	if s == "" {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil
	}
	var c cursor
	if json.Unmarshal(raw, &c) != nil || c.ID == "" {
		return nil
	}
	return &c
}

func encodeCursor(created time.Time, id string) string {
	raw, _ := json.Marshal(cursor{CreatedAt: created.Format(time.RFC3339Nano), ID: id})
	return base64.RawURLEncoding.EncodeToString(raw)
}

func extractHashtags(body string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, m := range hashtagRe.FindAllStringSubmatch(body, -1) {
		tag := strings.ToLower(m[1])
		if !seen[tag] {
			seen[tag] = true
			out = append(out, tag)
		}
		if len(out) >= 5 {
			break
		}
	}
	return out
}

func validOwnedKeys(r *http.Request, a *app.App, userID string, keys []string) bool {
	for _, k := range keys {
		if !a.Storage.IsValidKey(k) {
			return false
		}
		var owner string
		if err := a.DB.QueryRow(r.Context(), `SELECT user_id::text FROM uploaded_assets WHERE storage_key=$1`, k).Scan(&owner); err != nil || owner != userID {
			return false
		}
	}
	return true
}

func interestTopics(r *http.Request, a *app.App, userID string) map[string]bool {
	out := map[string]bool{}
	rows, err := a.DB.Query(r.Context(), `
		SELECT DISTINCT lower(replace(qt.name,' ','-')) FROM practice_answers pa
		JOIN practice_sessions ps ON ps.id=pa.session_id
		JOIN questions q ON q.id=pa.question_id JOIN question_topics qt ON qt.id=q.topic_id
		WHERE ps.user_id=$1 AND ps.started_at >= now()-interval '30 days' LIMIT 30`, userID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var t string
		if rows.Scan(&t) == nil {
			out[t] = true
		}
	}
	return out
}

func thumbOf(key string) string {
	ext := key[strings.LastIndex(key, "."):]
	return strings.TrimSuffix(key, ext) + "_t" + ext
}

func getPost(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	items := loadPosts(r, a, actor.UserID, "p.id=$1 AND p.status='VISIBLE' AND p.deleted_at IS NULL", []any{r.PathValue("id")}, 1)
	if len(items) == 0 {
		response.Fail(w, 404, "POST_NOT_FOUND", "Postingan tidak ditemukan.")
		return
	}
	response.OK(w, items[0])
}

func feed(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	q := app.Query(r)
	tab := q["tab"]
	if tab != "following" {
		tab = "for-you"
	}
	limit := app.Limit(q, 20)
	cur := decodeCursor(q["cursor"])
	cacheKey := "feed:" + tab + ":" + q["cursor"] + ":" + itoa(limit) + ":" + actor.UserID
	var cached map[string]any
	if app.CacheGet(r.Context(), a, cacheKey, &cached) {
		var nextCursor *string
		if v, ok := cached["cursor"].(*string); ok {
			nextCursor = v
		}
		hasMore, _ := cached["hasMore"].(bool)
		response.OKWithMeta(w, cached["items"], response.Meta{Cursor: nextCursor, HasMore: hasMore})
		return
	}

	// V2: rekomendasi berbasis minat (materi yang baru dilatih + akun diikuti) pada halaman pertama
	if tab == "for-you" && cur == nil {
		topics := interestTopics(r, a, actor.UserID)
		followed := map[string]bool{}
		frows, _ := a.DB.Query(r.Context(), `SELECT following_id::text FROM follows WHERE follower_id=$1`, actor.UserID)
		if frows != nil {
			for frows.Next() {
				var uid string
				if frows.Scan(&uid) == nil {
					followed[uid] = true
				}
			}
			frows.Close()
		}
		cand := loadPosts(r, a, actor.UserID, `p.status='VISIBLE' AND p.deleted_at IS NULL
			AND p.user_id NOT IN (SELECT muted_id FROM mutes WHERE muter_id=$1)
			AND p.user_id NOT IN (SELECT CASE WHEN blocker_id=$1 THEN blocked_id ELSE blocker_id END FROM blocks WHERE blocker_id=$1 OR blocked_id=$1)`,
			[]any{actor.UserID}, 61)
		scoreOf := func(item map[string]any) float64 {
			s := 0.0
			if author, ok := item["author"].(map[string]any); ok {
				if uid, ok := author["id"].(string); ok && followed[uid] {
					s += 3
				}
			}
			if tags, ok := item["hashtags"].([]string); ok {
				for _, tag := range tags {
					if topics[strings.ToLower(tag)] {
						s += 2
					}
				}
			}
			if created, ok := item["createdAt"].(time.Time); ok {
				s -= math.Max(0, time.Since(created).Hours()/12)
			}
			return s
		}
		sort.SliceStable(cand, func(i, j int) bool { return scoreOf(cand[i]) > scoreOf(cand[j]) })
		if len(cand) > limit {
			cand = cand[:limit]
		}
		var nextCursor *string
		if len(cand) == limit {
			last := cand[len(cand)-1]
			if created, ok := last["createdAt"].(time.Time); ok {
				if id, ok := last["id"].(string); ok {
					c := encodeCursor(created, id)
					nextCursor = &c
				}
			}
		}
		app.CacheSet(r.Context(), a, cacheKey, map[string]any{"items": cand, "cursor": nextCursor, "hasMore": len(cand) == limit}, 20*time.Second)
		response.OKWithMeta(w, cand, response.Meta{Cursor: nextCursor, HasMore: len(cand) == limit})
		return
	}

	conds := []string{"p.status='VISIBLE'", "p.deleted_at IS NULL"}
	args := []any{}
	if tab == "following" {
		conds = append(conds, `p.user_id IN (SELECT following_id FROM follows WHERE follower_id=$1)
			AND p.user_id NOT IN (SELECT muted_id FROM mutes WHERE muter_id=$1)
			AND p.user_id NOT IN (SELECT CASE WHEN blocker_id=$1 THEN blocked_id ELSE blocker_id END FROM blocks WHERE blocker_id=$1 OR blocked_id=$1)`)
		args = append(args, actor.UserID)
	} else {
		conds = append(conds, `p.user_id NOT IN (SELECT muted_id FROM mutes WHERE muter_id=$1)
			AND p.user_id NOT IN (SELECT CASE WHEN blocker_id=$1 THEN blocked_id ELSE blocker_id END FROM blocks WHERE blocker_id=$1 OR blocked_id=$1)`)
		args = append(args, actor.UserID)
	}
	if cur != nil {
		args = append(args, cur.CreatedAt, cur.ID)
		n := len(args)
		conds = append(conds, "(p.created_at, p.id) < ($"+itoa(n-1)+"::timestamptz, $"+itoa(n)+"::uuid)")
	}
	items := loadPosts(r, a, actor.UserID, strings.Join(conds, " AND "), args, limit+1)
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	var nextCursor *string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		if created, ok := last["createdAt"].(time.Time); ok {
			if id, ok := last["id"].(string); ok {
				c := encodeCursor(created, id)
				nextCursor = &c
			}
		}
	}
	app.CacheSet(r.Context(), a, cacheKey, map[string]any{"items": items, "cursor": nextCursor, "hasMore": hasMore}, 20*time.Second)
	response.OKWithMeta(w, items, response.Meta{Cursor: nextCursor, HasMore: hasMore})
}

func loadPosts(r *http.Request, a *app.App, viewerID, where string, args []any, limit int) []map[string]any {
	args = append(args, limit)
	q := `SELECT p.id, p.user_id, p.body, p.created_at, p.like_count, p.comment_count, p.repost_count, p.repost_of_id,
		u.username, u.display_name, u.avatar_key
		FROM posts p JOIN users u ON u.id=p.user_id WHERE ` + where + ` ORDER BY p.created_at DESC, p.id DESC LIMIT $` + itoa(len(args))
	rows, err := a.DB.Query(r.Context(), q, args...)
	if err != nil {
		log.Printf("loadPosts query: %v", err)
		return []map[string]any{}
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, uid, body, username, display string
		var created time.Time
		var likeCount, commentCount, repostCount int
		var avatar *string
		var repostOf *string
		if rows.Scan(&id, &uid, &body, &created, &likeCount, &commentCount, &repostCount, &repostOf, &username, &display, &avatar) != nil {
			continue
		}
		item := map[string]any{
			"id": id, "body": body, "createdAt": created, "likeCount": likeCount, "commentCount": commentCount,
			"repostCount": repostCount,
			"author":      map[string]any{"id": uid, "username": username, "displayName": display, "avatarKey": avatar},
			"media":       []map[string]any{}, "hashtags": []string{}, "repostedFrom": nil,
		}
		// likedByMe / bookmarkedByMe
		var liked, bookmarked bool
		_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM post_likes WHERE post_id=$1 AND user_id=$2)`, id, viewerID).Scan(&liked)
		_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM post_bookmarks WHERE post_id=$1 AND user_id=$2)`, id, viewerID).Scan(&bookmarked)
		item["likedByMe"] = liked
		item["bookmarkedByMe"] = bookmarked

		// media
		mrows, _ := a.DB.Query(r.Context(), `SELECT storage_key, width, height FROM post_media WHERE post_id=$1 ORDER BY position`, id)
		media := []map[string]any{}
		if mrows != nil {
			for mrows.Next() {
				var key string
				var w, h int
				if mrows.Scan(&key, &w, &h) == nil {
					media = append(media, map[string]any{"storageKey": key, "thumbKey": thumbOf(key), "width": w, "height": h})
				}
			}
			mrows.Close()
		}
		item["media"] = media

		// hashtags
		hrows, _ := a.DB.Query(r.Context(), `SELECT h.name FROM post_hashtags ph JOIN hashtags h ON h.id=ph.hashtag_id WHERE ph.post_id=$1`, id)
		tags := []string{}
		if hrows != nil {
			for hrows.Next() {
				var t string
				if hrows.Scan(&t) == nil {
					tags = append(tags, t)
				}
			}
			hrows.Close()
		}
		item["hashtags"] = tags

		// repost asli
		if repostOf != nil && *repostOf != "" {
			var oid, obody, ousername, odisplay string
			var ocreated time.Time
			var oavatar *string
			err := a.DB.QueryRow(r.Context(), `SELECT p.id,p.body,p.created_at,u.username,u.display_name,u.avatar_key
				FROM posts p JOIN users u ON u.id=p.user_id WHERE p.id=$1`, *repostOf).
				Scan(&oid, &obody, &ocreated, &ousername, &odisplay, &oavatar)
			if err == nil {
				item["repostedFrom"] = map[string]any{"id": oid, "body": obody, "createdAt": ocreated,
					"author": map[string]any{"id": *repostOf, "username": ousername, "displayName": odisplay, "avatarKey": oavatar},
					"media":  []map[string]any{}, "hashtags": []string{}}
			}
		}
		items = append(items, item)
	}
	return items
}

func createPost(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		Body      string   `json:"body"`
		MediaKeys []string `json:"mediaKeys"`
	}
	if err := app.Decode(r, &in); err != nil || strings.TrimSpace(in.Body) == "" || len(in.Body) > 500 || len(in.MediaKeys) > 4 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Postingan 1–500 karakter, maksimal 4 gambar.")
		return
	}
	if len(in.MediaKeys) > 0 && !validOwnedKeys(r, a, actor.UserID, in.MediaKeys) {
		response.Fail(w, 403, "INVALID_MEDIA", "Gambar tidak valid atau bukan milik Anda.")
		return
	}
	body := strings.TrimSpace(in.Body)
	tags := extractHashtags(body)
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal membuat postingan.")
		return
	}
	defer tx.Rollback(r.Context())
	id := newID()
	if _, err := tx.Exec(r.Context(), `INSERT INTO posts (id, user_id, body) VALUES ($1,$2,$3)`, id, actor.UserID, body); err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal membuat postingan.")
		return
	}
	for i, key := range in.MediaKeys {
		_, _ = tx.Exec(r.Context(), `INSERT INTO post_media (post_id, storage_key, mime_type, width, height, size_bytes, position)
			VALUES ($1,$2,'image/webp',1080,1080,0,$3)`, id, key, i)
	}
	for _, tag := range tags {
		_, _ = tx.Exec(r.Context(), `INSERT INTO hashtags (name, slug) VALUES ($1,$1) ON CONFLICT (name) DO NOTHING`, tag)
		_, _ = tx.Exec(r.Context(), `INSERT INTO post_hashtags (post_id, hashtag_id)
			SELECT $1, id FROM hashtags WHERE name=$2 ON CONFLICT DO NOTHING`, id, tag)
		if a.Redis != nil {
			_ = a.Redis.ZIncrBy(r.Context(), "nasibwni:trending", 1, tag).Err()
		}
	}
	_ = tx.Commit(r.Context())
	payload, _ := json.Marshal(map[string]any{})
	_ = a.Queue.Enqueue(r.Context(), queue.Job{Type: queue.JobTrending, Payload: payload}, 2*time.Minute)
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.Created(w, map[string]any{"id": id, "body": body, "hashtags": tags})
}

func updatePost(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	postID := r.PathValue("id")
	var in struct {
		Body      *string   `json:"body"`
		MediaKeys *[]string `json:"mediaKeys"`
	}
	if err := app.Decode(r, &in); err != nil || (in.Body == nil && in.MediaKeys == nil) {
		response.Fail(w, 422, "VALIDATION_ERROR", "Tidak ada perubahan yang dikirim.")
		return
	}
	if in.Body != nil && (len(strings.TrimSpace(*in.Body)) == 0 || len(*in.Body) > 500) {
		response.Fail(w, 422, "VALIDATION_ERROR", "Postingan 1–500 karakter.")
		return
	}
	if in.MediaKeys != nil && len(*in.MediaKeys) > 4 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Maksimal 4 gambar.")
		return
	}
	if in.MediaKeys != nil && !validOwnedKeys(r, a, actor.UserID, *in.MediaKeys) {
		response.Fail(w, 403, "INVALID_MEDIA", "Gambar tidak valid atau bukan milik Anda.")
		return
	}
	var owner string
	err := a.DB.QueryRow(r.Context(), `SELECT user_id FROM posts WHERE id=$1 AND status='VISIBLE' AND deleted_at IS NULL`, postID).Scan(&owner)
	if err != nil || owner != actor.UserID {
		response.Fail(w, 403, "FORBIDDEN", "Anda tidak dapat mengedit postingan ini.")
		return
	}
	body := ""
	if in.Body != nil {
		body = strings.TrimSpace(*in.Body)
	} else {
		_ = a.DB.QueryRow(r.Context(), `SELECT body FROM posts WHERE id=$1`, postID).Scan(&body)
	}
	tx, _ := a.DB.Begin(r.Context())
	_, _ = tx.Exec(r.Context(), `UPDATE posts SET body=$1, updated_at=now() WHERE id=$2`, body, postID)
	if in.MediaKeys != nil {
		_, _ = tx.Exec(r.Context(), `DELETE FROM post_media WHERE post_id=$1`, postID)
		for i, key := range *in.MediaKeys {
			_, _ = tx.Exec(r.Context(), `INSERT INTO post_media (post_id, storage_key, mime_type, width, height, size_bytes, position)
				VALUES ($1,$2,'image/webp',1080,1080,0,$3)`, postID, key, i)
		}
	}
	_, _ = tx.Exec(r.Context(), `DELETE FROM post_hashtags WHERE post_id=$1`, postID)
	for _, tag := range extractHashtags(body) {
		_, _ = tx.Exec(r.Context(), `INSERT INTO hashtags (name, slug) VALUES ($1,$1) ON CONFLICT (name) DO NOTHING`, tag)
		_, _ = tx.Exec(r.Context(), `INSERT INTO post_hashtags (post_id, hashtag_id)
			SELECT $1, id FROM hashtags WHERE name=$2 ON CONFLICT DO NOTHING`, postID, tag)
		if a.Redis != nil {
			_ = a.Redis.ZIncrBy(r.Context(), "nasibwni:trending", 1, tag).Err()
		}
	}
	_ = tx.Commit(r.Context())
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.OK(w, map[string]any{"id": postID, "body": body, "hashtags": extractHashtags(body)})
}

func deletePost(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	id := r.PathValue("id")
	tag, err := a.DB.Exec(r.Context(), `UPDATE posts SET deleted_at=now(), status='REMOVED' WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL`, id, actor.UserID)
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 404, "POST_NOT_FOUND", "Postingan tidak ditemukan.")
		return
	}
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.OK(w, map[string]bool{"deleted": true})
}

func uploads(w http.ResponseWriter, r *http.Request, a *app.App) {
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Payload unggahan tidak valid.")
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 || len(files) > 4 {
		response.Fail(w, 422, "INVALID_FILE_COUNT", "Unggah 1–4 gambar.")
		return
	}
	saved := []map[string]any{}
	for _, fh := range files {
		if fh.Size > 5*1024*1024 {
			response.Fail(w, 413, "IMAGE_TOO_LARGE", "Ukuran gambar maksimal 5 MB.")
			return
		}
		f, err := fh.Open()
		if err != nil {
			continue
		}
		data, _ := io.ReadAll(io.LimitReader(f, 5*1024*1024+1))
		f.Close()
		img, err := a.Storage.Save(data)
		if err != nil {
			response.Fail(w, 422, "INVALID_IMAGE", err.Error())
			return
		}
		actor, _ := app.Actor(r)
		_, _ = a.DB.Exec(r.Context(), `INSERT INTO uploaded_assets (storage_key, user_id, mime_type, size_bytes) VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING`,
			img.Key, actor.UserID, img.MimeType, img.SizeBytes)
		saved = append(saved, map[string]any{"storageKey": img.Key, "thumbKey": img.ThumbKey, "mimeType": img.MimeType, "width": img.Width, "height": img.Height})
	}
	response.Created(w, saved)
}

func like(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	postID := r.PathValue("id")
	var owner string
	err := a.DB.QueryRow(r.Context(), `SELECT user_id FROM posts WHERE id=$1 AND status='VISIBLE' AND deleted_at IS NULL`, postID).Scan(&owner)
	if err != nil {
		response.Fail(w, 404, "POST_NOT_FOUND", "Postingan tidak ditemukan.")
		return
	}
	tx, _ := a.DB.Begin(r.Context())
	var exists bool
	_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM post_likes WHERE post_id=$1 AND user_id=$2)`, postID, actor.UserID).Scan(&exists)
	liked := !exists
	if exists {
		_, _ = tx.Exec(r.Context(), `DELETE FROM post_likes WHERE post_id=$1 AND user_id=$2`, postID, actor.UserID)
		_, _ = tx.Exec(r.Context(), `UPDATE posts SET like_count=GREATEST(0,like_count-1) WHERE id=$1`, postID)
		_, _ = tx.Exec(r.Context(), `DELETE FROM notifications WHERE user_id=$1 AND actor_id=$2 AND type='POST_LIKE' AND subject_id=$3`, owner, actor.UserID, postID)
	} else {
		_, _ = tx.Exec(r.Context(), `INSERT INTO post_likes (post_id, user_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, postID, actor.UserID)
		_, _ = tx.Exec(r.Context(), `UPDATE posts SET like_count=like_count+1 WHERE id=$1`, postID)
		if owner != actor.UserID {
			_, _ = tx.Exec(r.Context(), `INSERT INTO notifications (user_id, actor_id, type, subject_type, subject_id)
				VALUES ($1,$2,'POST_LIKE','POST',$3)`, owner, actor.UserID, postID)
		}
	}
	_ = tx.Commit(r.Context())
	if liked && owner != actor.UserID {
		app.PublishNotification(r.Context(), a, owner, map[string]any{"type": "POST_LIKE", "actorId": actor.UserID})
	}
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.OK(w, map[string]bool{"liked": liked})
}

func repost(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	originalID := r.PathValue("id")
	var owner, body string
	err := a.DB.QueryRow(r.Context(), `SELECT user_id, body FROM posts WHERE id=$1 AND status='VISIBLE' AND deleted_at IS NULL`, originalID).Scan(&owner, &body)
	if err != nil {
		response.Fail(w, 404, "POST_NOT_FOUND", "Postingan tidak ditemukan.")
		return
	}
	var in struct {
		Quote string `json:"quote"`
	}
	_ = app.Decode(r, &in)
	if len(in.Quote) > 500 {
		response.Fail(w, 422, "QUOTE_TOO_LONG", "Kutipan maksimal 500 karakter.")
		return
	}
	tx, _ := a.DB.Begin(r.Context())
	var exists bool
	_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM posts WHERE user_id=$1 AND repost_of_id=$2 AND status='VISIBLE')`, actor.UserID, originalID).Scan(&exists)
	reposted := !exists
	if exists {
		_, _ = tx.Exec(r.Context(), `UPDATE posts SET deleted_at=now(), status='REMOVED' WHERE user_id=$1 AND repost_of_id=$2`, actor.UserID, originalID)
		_, _ = tx.Exec(r.Context(), `UPDATE posts SET repost_count=GREATEST(0,repost_count-1) WHERE id=$1`, originalID)
	} else {
		id := newID()
		_, _ = tx.Exec(r.Context(), `INSERT INTO posts (id, user_id, body, repost_of_id) VALUES ($1,$2,$3,$4)`, id, actor.UserID, in.Quote, originalID)
		_, _ = tx.Exec(r.Context(), `UPDATE posts SET repost_count=repost_count+1 WHERE id=$1`, originalID)
		if owner != actor.UserID {
			_, _ = tx.Exec(r.Context(), `INSERT INTO notifications (user_id, actor_id, type, subject_type, subject_id)
				VALUES ($1,$2,'POST_REPOST','POST',$3)`, owner, actor.UserID, id)
		}
	}
	_ = tx.Commit(r.Context())
	if reposted && owner != actor.UserID {
		app.PublishNotification(r.Context(), a, owner, map[string]any{"type": "POST_REPOST", "actorId": actor.UserID})
	}
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.OK(w, map[string]bool{"reposted": reposted})
	_ = body
}

func bookmark(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	postID := r.PathValue("id")
	var exists bool
	_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM post_bookmarks WHERE post_id=$1 AND user_id=$2)`, postID, actor.UserID).Scan(&exists)
	if exists {
		_, _ = a.DB.Exec(r.Context(), `DELETE FROM post_bookmarks WHERE post_id=$1 AND user_id=$2`, postID, actor.UserID)
	} else {
		_, _ = a.DB.Exec(r.Context(), `INSERT INTO post_bookmarks (post_id, user_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, postID, actor.UserID)
	}
	response.OK(w, map[string]bool{"bookmarked": !exists})
}

func report(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		Reason string `json:"reason"`
		Detail string `json:"detail"`
	}
	if err := app.Decode(r, &in); err != nil || len(in.Reason) < 3 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Alasan laporan minimal 3 karakter.")
		return
	}
	_, err := a.DB.Exec(r.Context(), `INSERT INTO reports (reporter_id, target_type, target_id, reason, detail) VALUES ($1,'POST',$2,$3,$4)`,
		actor.UserID, r.PathValue("id"), in.Reason, in.Detail)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal mengirim laporan.")
		return
	}
	response.Created(w, map[string]bool{"reported": true})
}

func listComments(w http.ResponseWriter, r *http.Request, a *app.App) {
	rows, err := a.DB.Query(r.Context(), `SELECT id, body, created_at, parent_comment_id, user_id, u.username, u.display_name, u.avatar_key
		FROM comments c JOIN users u ON u.id=c.user_id
		WHERE c.post_id=$1 AND c.status='VISIBLE' AND c.deleted_at IS NULL ORDER BY c.created_at ASC LIMIT 50`, r.PathValue("id"))
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat komentar.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, body, uid, username, display string
		var created time.Time
		var parent *string
		var avatar *string
		if rows.Scan(&id, &body, &created, &parent, &uid, &username, &display, &avatar) == nil {
			items = append(items, map[string]any{"id": id, "body": body, "createdAt": created, "parentCommentId": parent,
				"user": map[string]any{"id": uid, "username": username, "displayName": display, "avatarKey": avatar}})
		}
	}
	response.OK(w, items)
}

func createComment(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	postID := r.PathValue("id")
	var in struct {
		Body            string  `json:"body"`
		ParentCommentID *string `json:"parentCommentId"`
	}
	if err := app.Decode(r, &in); err != nil || strings.TrimSpace(in.Body) == "" || len(in.Body) > 500 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Komentar 1–500 karakter.")
		return
	}
	var owner string
	err := a.DB.QueryRow(r.Context(), `SELECT user_id FROM posts WHERE id=$1 AND status='VISIBLE'`, postID).Scan(&owner)
	if err != nil {
		response.Fail(w, 404, "POST_NOT_FOUND", "Postingan tidak ditemukan.")
		return
	}
	recipient := owner
	notifType := "POST_COMMENT"
	if in.ParentCommentID != nil && *in.ParentCommentID != "" {
		var parentOwner string
		err := a.DB.QueryRow(r.Context(), `SELECT user_id FROM comments WHERE id=$1 AND post_id=$2 AND status='VISIBLE'`, *in.ParentCommentID, postID).Scan(&parentOwner)
		if err != nil {
			response.Fail(w, 404, "COMMENT_NOT_FOUND", "Komentar induk tidak ditemukan.")
			return
		}
		// V2: izinkan utas hingga 5 level (hitung leluhur)
		cur := *in.ParentCommentID
		depth := 1
		for depth < 5 {
			var next *string
			if a.DB.QueryRow(r.Context(), `SELECT parent_comment_id FROM comments WHERE id=$1`, cur).Scan(&next) != nil || next == nil || *next == "" {
				break
			}
			depth++
			cur = *next
			if depth >= 5 {
				response.Fail(w, 422, "MAX_REPLY_DEPTH", "Kedalaman balasan maksimal 5 level.")
				return
			}
		}
		recipient = parentOwner
		notifType = "COMMENT_REPLY"
	}
	id := newID()
	tx, _ := a.DB.Begin(r.Context())
	_, _ = tx.Exec(r.Context(), `INSERT INTO comments (id, post_id, user_id, parent_comment_id, body) VALUES ($1,$2,$3,$4,$5)`,
		id, postID, actor.UserID, in.ParentCommentID, strings.TrimSpace(in.Body))
	_, _ = tx.Exec(r.Context(), `UPDATE posts SET comment_count=comment_count+1 WHERE id=$1`, postID)
	if recipient != actor.UserID {
		_, _ = tx.Exec(r.Context(), `INSERT INTO notifications (user_id, actor_id, type, subject_type, subject_id) VALUES ($1,$2,$3,'COMMENT',$4)`,
			recipient, actor.UserID, notifType, id)
	}
	_ = tx.Commit(r.Context())
	if recipient != actor.UserID {
		app.PublishNotification(r.Context(), a, recipient, map[string]any{"type": notifType, "actorId": actor.UserID})
	}
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.Created(w, map[string]any{"id": id, "body": strings.TrimSpace(in.Body), "createdAt": time.Now(), "parentCommentId": in.ParentCommentID,
		"user": map[string]any{"id": actor.UserID}})
}

func updateComment(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		Body string `json:"body"`
	}
	if err := app.Decode(r, &in); err != nil || strings.TrimSpace(in.Body) == "" || len(in.Body) > 500 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Komentar 1–500 karakter.")
		return
	}
	tag, err := a.DB.Exec(r.Context(), `UPDATE comments SET body=$1, updated_at=now() WHERE id=$2 AND user_id=$3 AND status='VISIBLE' AND deleted_at IS NULL`,
		strings.TrimSpace(in.Body), r.PathValue("id"), actor.UserID)
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 403, "FORBIDDEN", "Komentar tidak ditemukan atau bukan milik Anda.")
		return
	}
	response.OK(w, map[string]bool{"updated": true})
}

func deleteComment(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	cid := r.PathValue("id")
	var owner, postID string
	err := a.DB.QueryRow(r.Context(), `SELECT user_id, post_id FROM comments WHERE id=$1 AND deleted_at IS NULL`, cid).Scan(&owner, &postID)
	if err != nil {
		response.Fail(w, 404, "COMMENT_NOT_FOUND", "Komentar tidak ditemukan.")
		return
	}
	isMod := actor.Role == "MODERATOR" || actor.Role == "ADMIN" || actor.Role == "SUPER_ADMIN"
	if owner != actor.UserID && !isMod {
		response.Fail(w, 403, "FORBIDDEN", "Anda tidak dapat menghapus komentar ini.")
		return
	}
	tx, _ := a.DB.Begin(r.Context())
	_, _ = tx.Exec(r.Context(), `UPDATE comments SET deleted_at=now(), status='REMOVED' WHERE id=$1`, cid)
	_, _ = tx.Exec(r.Context(), `UPDATE posts SET comment_count=GREATEST(0,comment_count-1) WHERE id=$1`, postID)
	_ = tx.Commit(r.Context())
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.OK(w, map[string]bool{"deleted": true})
}

func trending(w http.ResponseWriter, r *http.Request, a *app.App) {
	var cached []map[string]any
	if app.CacheGet(r.Context(), a, "trending:v1", &cached) {
		response.OK(w, cached)
		return
	}
	items := []map[string]any{}
	if a.Redis != nil {
		zs, err := a.Redis.ZRevRangeWithScores(r.Context(), "nasibwni:trending", 0, 9).Result()
		if err == nil {
			for _, z := range zs {
				items = append(items, map[string]any{"hashtag": z.Member, "score": int(z.Score)})
			}
		}
	}
	if len(items) == 0 {
		rows, err := a.DB.Query(r.Context(), `SELECT h.name, count(*)::int AS score FROM post_hashtags ph
			JOIN posts p ON p.id=ph.post_id JOIN hashtags h ON h.id=ph.hashtag_id
			WHERE p.status='VISIBLE' AND p.deleted_at IS NULL AND p.created_at >= now()-interval '24 hours'
			GROUP BY h.name ORDER BY score DESC LIMIT 10`)
		if err == nil {
			for rows.Next() {
				var name string
				var score int
				if rows.Scan(&name, &score) == nil {
					items = append(items, map[string]any{"hashtag": name, "score": score})
				}
			}
			rows.Close()
		}
	}
	app.CacheSet(r.Context(), a, "trending:v1", items, 300*time.Second)
	response.OK(w, items)
}

func hashtagPosts(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	name := strings.ToLower(strings.TrimPrefix(r.PathValue("name"), "#"))
	items := loadPosts(r, a, actor.UserID, `p.status='VISIBLE' AND p.deleted_at IS NULL
		AND EXISTS (SELECT 1 FROM post_hashtags ph JOIN hashtags h ON h.id=ph.hashtag_id WHERE ph.post_id=p.id AND h.name=$1)`, []any{name}, 30)
	response.OK(w, map[string]any{"hashtag": name, "posts": items})
}

func search(w http.ResponseWriter, r *http.Request, a *app.App) {
	q := strings.TrimSpace(app.Query(r)["q"])
	if len(q) < 2 {
		response.OK(w, map[string]any{"posts": []any{}, "users": []any{}, "hashtags": []any{}})
		return
	}
	actor, ok := app.Actor(r)
	viewer := ""
	if ok {
		viewer = actor.UserID
	}
	posts := loadPosts(r, a, viewer, `p.status='VISIBLE' AND p.deleted_at IS NULL AND p.body ILIKE $1`, []any{"%" + q + "%"}, 10)
	urows, _ := a.DB.Query(r.Context(), `SELECT id, username, display_name, bio, avatar_key FROM users
		WHERE deleted_at IS NULL AND is_suspended=false AND (username ILIKE $1 OR display_name ILIKE $1) LIMIT 10`, "%"+q+"%")
	users := []map[string]any{}
	if urows != nil {
		for urows.Next() {
			var id, username, display string
			var bio, avatar *string
			if urows.Scan(&id, &username, &display, &bio, &avatar) == nil {
				users = append(users, map[string]any{"id": id, "username": username, "displayName": display, "bio": bio, "avatarKey": avatar})
			}
		}
		urows.Close()
	}
	hrows, _ := a.DB.Query(r.Context(), `SELECT name, slug FROM hashtags WHERE name ILIKE $1 LIMIT 8`, "%"+q+"%")
	tags := []map[string]string{}
	if hrows != nil {
		for hrows.Next() {
			var name, slug string
			if hrows.Scan(&name, &slug) == nil {
				tags = append(tags, map[string]string{"name": name, "slug": slug})
			}
		}
		hrows.Close()
	}
	response.OK(w, map[string]any{"posts": posts, "users": users, "hashtags": tags})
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

func ptr(s *string) *string { return s }

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t
}
