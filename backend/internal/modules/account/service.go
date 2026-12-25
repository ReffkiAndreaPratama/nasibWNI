package account

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/response"
)

func getMe(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var out struct {
		ID          string         `json:"id"`
		Email       string         `json:"email"`
		Username    string         `json:"username"`
		DisplayName string         `json:"display_name"`
		Bio         *string        `json:"bio"`
		AvatarKey   *string        `json:"avatar_key"`
		Role        string         `json:"role"`
		IsVerified  bool           `json:"is_verified"`
		CreatedAt   time.Time      `json:"created_at"`
		Posts       int            `json:"posts"`
		Followers   int            `json:"followers"`
		Following   int            `json:"following"`
		Count       map[string]int `json:"_count"`
	}
	err := a.DB.QueryRow(r.Context(), `
		SELECT u.id,u.email,u.username,u.display_name,u.bio,u.avatar_key,u.role::text,u.is_verified,u.created_at,
		  (SELECT count(*) FROM posts p WHERE p.user_id=u.id AND p.status='VISIBLE' AND p.deleted_at IS NULL),
		  (SELECT count(*) FROM follows f WHERE f.following_id=u.id),
		  (SELECT count(*) FROM follows f WHERE f.follower_id=u.id)
		FROM users u WHERE u.id=$1 AND u.deleted_at IS NULL`, actor.UserID).
		Scan(&out.ID, &out.Email, &out.Username, &out.DisplayName, &out.Bio, &out.AvatarKey, &out.Role, &out.IsVerified, &out.CreatedAt, &out.Posts, &out.Followers, &out.Following)
	if err != nil {
		response.Fail(w, 404, "USER_NOT_FOUND", "Pengguna tidak ditemukan.")
		return
	}
	out.Count = map[string]int{"posts": out.Posts, "followers": out.Followers, "following": out.Following}
	response.OK(w, out)
}

func patchMe(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		DisplayName         *string `json:"display_name"`
		Bio                 *string `json:"bio"`
		AvatarKey           *string `json:"avatar_key"`
		DailyQuestionTarget *int    `json:"daily_question_target"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data tidak valid.")
		return
	}
	if in.DisplayName != nil {
		if len(strings.TrimSpace(*in.DisplayName)) < 2 || len(*in.DisplayName) > 50 {
			response.Fail(w, 422, "VALIDATION_ERROR", "Nama tampilan 2–50 karakter.")
			return
		}
	}
	if in.Bio != nil && len(*in.Bio) > 160 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Bio maksimal 160 karakter.")
		return
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memperbarui profil.")
		return
	}
	defer tx.Rollback(r.Context())
	if in.DisplayName != nil {
		_, _ = tx.Exec(r.Context(), `UPDATE users SET display_name=$1, updated_at=now() WHERE id=$2`, strings.TrimSpace(*in.DisplayName), actor.UserID)
	}
	if in.Bio != nil {
		_, _ = tx.Exec(r.Context(), `UPDATE users SET bio=$1, updated_at=now() WHERE id=$2`, strings.TrimSpace(*in.Bio), actor.UserID)
	}
	if in.AvatarKey != nil {
		_, _ = tx.Exec(r.Context(), `UPDATE users SET avatar_key=$1, updated_at=now() WHERE id=$2`, *in.AvatarKey, actor.UserID)
	}
	if in.DailyQuestionTarget != nil {
		if *in.DailyQuestionTarget < 1 || *in.DailyQuestionTarget > 200 {
			response.Fail(w, 422, "VALIDATION_ERROR", "Target harian 1–200 soal.")
			return
		}
		_, _ = tx.Exec(r.Context(), `INSERT INTO user_goals (user_id, daily_question_target) VALUES ($1,$2)
			ON CONFLICT (user_id) DO UPDATE SET daily_question_target=EXCLUDED.daily_question_target, updated_at=now()`, actor.UserID, *in.DailyQuestionTarget)
	}
	_ = tx.Commit(r.Context())
	response.OK(w, map[string]bool{"updated": true})
}

func uploadAvatar(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	f, header, err := r.FormFile("file")
	if err != nil {
		response.Fail(w, 422, "INVALID_FILE", "Pilih satu berkas gambar.")
		return
	}
	defer f.Close()
	if header.Size > 2*1024*1024 {
		response.Fail(w, 413, "IMAGE_TOO_LARGE", "Foto profil maksimal 2 MB.")
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, 2*1024*1024+1))
	if err != nil {
		response.Fail(w, 422, "INVALID_FILE", "Gagal membaca berkas.")
		return
	}
	saved, err := a.Storage.Save(data)
	if err != nil {
		response.Fail(w, 422, "INVALID_IMAGE", err.Error())
		return
	}
	_, _ = a.DB.Exec(r.Context(), `INSERT INTO uploaded_assets (storage_key, user_id, mime_type, size_bytes) VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING`,
		saved.Key, actor.UserID, saved.MimeType, saved.SizeBytes)
	if _, err := a.DB.Exec(r.Context(), `UPDATE users SET avatar_key=$1, updated_at=now() WHERE id=$2`, saved.Key, actor.UserID); err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal menyimpan foto profil.")
		return
	}
	response.Created(w, map[string]string{"avatar_key": saved.Key})
}

var defaultPrefs = map[string]bool{
	"POST_LIKE": true, "POST_COMMENT": true, "COMMENT_REPLY": true,
	"USER_FOLLOW": true, "POST_REPOST": true, "ANNOUNCEMENT": true,
}

func getNotificationPrefs(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var raw []byte
	_ = a.DB.QueryRow(r.Context(), `SELECT notification_prefs FROM users WHERE id=$1`, actor.UserID).Scan(&raw)
	prefs := map[string]bool{}
	for k, v := range defaultPrefs {
		prefs[k] = v
	}
	_ = json.Unmarshal(raw, &prefs)
	response.OK(w, map[string]any{"prefs": prefs})
}

func patchNotificationPrefs(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	var in struct {
		Prefs map[string]bool `json:"prefs"`
	}
	if err := app.Decode(r, &in); err != nil || in.Prefs == nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Data preferensi tidak valid.")
		return
	}
	var raw []byte
	_ = a.DB.QueryRow(r.Context(), `SELECT notification_prefs FROM users WHERE id=$1`, actor.UserID).Scan(&raw)
	merged := map[string]bool{}
	for k, v := range defaultPrefs {
		merged[k] = v
	}
	_ = json.Unmarshal(raw, &merged)
	for k, v := range in.Prefs {
		if _, ok := defaultPrefs[k]; ok {
			merged[k] = v
		}
	}
	data, _ := json.Marshal(merged)
	if _, err := a.DB.Exec(r.Context(), `UPDATE users SET notification_prefs=$1 WHERE id=$2`, data, actor.UserID); err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal menyimpan preferensi.")
		return
	}
	response.OK(w, map[string]any{"prefs": merged})
}

func suggestions(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	rows, err := a.DB.Query(r.Context(), `
		SELECT id, username, display_name, bio, avatar_key,
		  (SELECT count(*) FROM follows f WHERE f.following_id=u.id) AS followers
		FROM users u
		WHERE u.deleted_at IS NULL AND u.is_suspended=false AND u.id<>$1
		  AND NOT EXISTS (SELECT 1 FROM follows f WHERE f.follower_id=$1 AND f.following_id=u.id)
		  AND NOT EXISTS (SELECT 1 FROM blocks b WHERE (b.blocker_id=$1 AND b.blocked_id=u.id) OR (b.blocker_id=u.id AND b.blocked_id=$1))
		ORDER BY u.created_at DESC LIMIT 5`, actor.UserID)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memuat saran.")
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, username, display string
		var bio, avatar *string
		var followers int
		if err := rows.Scan(&id, &username, &display, &bio, &avatar, &followers); err == nil {
			items = append(items, map[string]any{"id": id, "username": username, "display_name": display, "bio": bio, "avatar_key": avatar, "_count": map[string]int{"followers": followers}})
		}
	}
	response.OK(w, items)
}

func publicProfile(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	username := strings.ToLower(r.PathValue("username"))
	var id, display string
	var created time.Time
	var bio, avatar *string
	var postsCount, followers, following int
	err := a.DB.QueryRow(r.Context(), `
		SELECT id, display_name, bio, avatar_key, created_at,
		  (SELECT count(*) FROM posts p WHERE p.user_id=u.id AND p.status='VISIBLE' AND p.deleted_at IS NULL),
		  (SELECT count(*) FROM follows f WHERE f.following_id=u.id),
		  (SELECT count(*) FROM follows f WHERE f.follower_id=u.id)
		FROM users u WHERE username=$1 AND deleted_at IS NULL`, username).
		Scan(&id, &display, &bio, &avatar, &created, &postsCount, &followers, &following)
	if err != nil {
		response.Fail(w, 404, "USER_NOT_FOUND", "Pengguna tidak ditemukan.")
		return
	}
	var isFollowing, isBlocked, isMuted bool
	_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM follows WHERE follower_id=$1 AND following_id=$2)`, actor.UserID, id).Scan(&isFollowing)
	_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM blocks WHERE (blocker_id=$1 AND blocked_id=$2) OR (blocker_id=$2 AND blocked_id=$1))`, actor.UserID, id).Scan(&isBlocked)
	_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM mutes WHERE muter_id=$1 AND muted_id=$2)`, actor.UserID, id).Scan(&isMuted)

	posts := loadUserPosts(r, a, id, actor.UserID)
	response.OK(w, map[string]any{
		"id": id, "username": username, "display_name": display, "bio": bio, "avatar_key": avatar, "created_at": created,
		"_count": map[string]int{"posts": postsCount, "followers": followers, "following": following},
		"viewer": map[string]any{"following": isFollowing, "blocked": isBlocked, "muted": isMuted, "isSelf": actor.UserID == id},
		"posts":  posts,
	})
}

func thumbOf(key string) string {
	idx := strings.LastIndex(key, ".")
	if idx <= 0 {
		return key + "_t"
	}
	return key[:idx] + "_t" + key[idx:]
}

func loadUserPosts(r *http.Request, a *app.App, userID, viewerID string) []map[string]any {
	var username, display string
	var avatar *string
	if err := a.DB.QueryRow(r.Context(), `SELECT username, display_name, avatar_key FROM users WHERE id=$1`, userID).
		Scan(&username, &display, &avatar); err != nil {
		return []map[string]any{}
	}
	rows, err := a.DB.Query(r.Context(), `SELECT id, body, created_at, like_count, comment_count, repost_count
		FROM posts WHERE user_id=$1 AND status='VISIBLE' AND deleted_at IS NULL ORDER BY created_at DESC, id DESC LIMIT 30`, userID)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, body string
		var created time.Time
		var likeCount, commentCount, repostCount int
		if rows.Scan(&id, &body, &created, &likeCount, &commentCount, &repostCount) != nil {
			continue
		}
		item := map[string]any{
			"id": id, "body": body, "createdAt": created, "likeCount": likeCount, "commentCount": commentCount,
			"repostCount": repostCount,
			"author":      map[string]any{"id": userID, "username": username, "displayName": display, "avatarKey": avatar},
			"media":       []map[string]any{}, "hashtags": []string{}, "repostedFrom": nil,
		}
		var liked, bookmarked bool
		_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM post_likes WHERE post_id=$1 AND user_id=$2)`, id, viewerID).Scan(&liked)
		_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM post_bookmarks WHERE post_id=$1 AND user_id=$2)`, id, viewerID).Scan(&bookmarked)
		item["likedByMe"] = liked
		item["bookmarkedByMe"] = bookmarked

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
		items = append(items, item)
	}
	return items
}

func follow(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	target := r.PathValue("id")
	if !app.IsUUID(target) || target == actor.UserID {
		response.Fail(w, 422, "INVALID_TARGET", "Tidak dapat mengikuti akun ini.")
		return
	}
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memproses.")
		return
	}
	defer tx.Rollback(r.Context())
	var exists bool
	_ = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM follows WHERE follower_id=$1 AND following_id=$2)`, actor.UserID, target).Scan(&exists)
	following := !exists
	if exists {
		_, _ = tx.Exec(r.Context(), `DELETE FROM follows WHERE follower_id=$1 AND following_id=$2`, actor.UserID, target)
		_, _ = tx.Exec(r.Context(), `DELETE FROM notifications WHERE user_id=$1 AND actor_id=$2 AND type='USER_FOLLOW' AND subject_id=$2`, target, actor.UserID)
	} else {
		var count int
		_ = tx.QueryRow(r.Context(), `SELECT count(*) FROM follows WHERE follower_id=$1`, actor.UserID).Scan(&count)
		if count >= 500 {
			response.Fail(w, 429, "FOLLOW_LIMIT", "Batas maksimal mengikuti 500 akun.")
			return
		}
		if _, err := tx.Exec(r.Context(), `INSERT INTO follows (follower_id, following_id) VALUES ($1,$2)`, actor.UserID, target); err != nil {
			response.Fail(w, 409, "CONFLICT", "Tidak dapat mengikuti akun ini.")
			return
		}
		_, _ = tx.Exec(r.Context(), `INSERT INTO notifications (user_id, actor_id, type, subject_type, subject_id) VALUES ($1,$2,'USER_FOLLOW','USER',$2)`, target, actor.UserID)
	}
	_ = tx.Commit(r.Context())
	if following {
		app.PublishNotification(r.Context(), a, target, map[string]any{"type": "USER_FOLLOW", "actorId": actor.UserID})
	}
	response.OK(w, map[string]bool{"following": following})
}

func block(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	target := r.PathValue("id")
	if !app.IsUUID(target) || target == actor.UserID {
		response.Fail(w, 422, "INVALID_TARGET", "Tidak dapat memblokir akun ini.")
		return
	}
	var exists bool
	_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM blocks WHERE blocker_id=$1 AND blocked_id=$2)`, actor.UserID, target).Scan(&exists)
	if exists {
		_, _ = a.DB.Exec(r.Context(), `DELETE FROM blocks WHERE blocker_id=$1 AND blocked_id=$2`, actor.UserID, target)
	} else {
		tx, _ := a.DB.Begin(r.Context())
		_, _ = tx.Exec(r.Context(), `INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, actor.UserID, target)
		_, _ = tx.Exec(r.Context(), `DELETE FROM follows WHERE (follower_id=$1 AND following_id=$2) OR (follower_id=$2 AND following_id=$1)`, actor.UserID, target)
		_ = tx.Commit(r.Context())
	}
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.OK(w, map[string]bool{"blocked": !exists})
}

func mute(w http.ResponseWriter, r *http.Request, a *app.App) {
	actor, _ := app.Actor(r)
	target := r.PathValue("id")
	if !app.IsUUID(target) || target == actor.UserID {
		response.Fail(w, 422, "INVALID_TARGET", "Tidak dapat membisukan akun ini.")
		return
	}
	var exists bool
	_ = a.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM mutes WHERE muter_id=$1 AND muted_id=$2)`, actor.UserID, target).Scan(&exists)
	if exists {
		_, _ = a.DB.Exec(r.Context(), `DELETE FROM mutes WHERE muter_id=$1 AND muted_id=$2`, actor.UserID, target)
	} else {
		_, _ = a.DB.Exec(r.Context(), `INSERT INTO mutes (muter_id, muted_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, actor.UserID, target)
	}
	app.CacheClearPrefix(r.Context(), a, "feed:")
	response.OK(w, map[string]bool{"muted": !exists})
}
