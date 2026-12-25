package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/jwt"
	"github.com/nasibwni/backend/internal/pkg/queue"
	"github.com/nasibwni/backend/internal/pkg/response"
	"golang.org/x/crypto/argon2"
)

var usernameRe = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

func hashPassword(p string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	// OWASP minimum: m=19 MiB, t=2, p=1 (hemat RAM VPS kecil)
	key := argon2.IDKey([]byte(p), salt, 2, 19456, 1, 32)
	return hex.EncodeToString(salt) + ":" + hex.EncodeToString(key)
}

func verifyPassword(stored, p string) bool {
	parts := strings.Split(stored, ":")
	if len(parts) != 2 {
		return false
	}
	salt, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(p), salt, 2, 19456, 1, uint32(len(want)))
	return subtleEqual(got, want)
}

func subtleEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}

func randomToken() (string, string) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	raw := hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(sum[:])
}

func setSessionCookie(w http.ResponseWriter, a *app.App, token string) {
	http.SetCookie(w, &http.Cookie{
		Name: "nasibwni_session", Value: token, Path: "/",
		MaxAge: 30 * 24 * 3600, HttpOnly: true,
		Secure: strings.HasPrefix(a.Cfg.AppURL, "https://"),
		SameSite: http.SameSiteLaxMode,
	})
}

func register(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct {
		Email       string `json:"email"`
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Format data tidak valid.")
		return
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Username = strings.ToLower(strings.TrimSpace(in.Username))
	if !strings.Contains(in.Email, "@") || !usernameRe.MatchString(in.Username) ||
		len(strings.TrimSpace(in.DisplayName)) < 2 || len(in.Password) < 10 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Periksa email, username (3–20 char a-z0-9_), nama, dan password (≥10 char).")
		return
	}

	var id string
	err := a.DB.QueryRow(r.Context(),
		`INSERT INTO users (email, username, display_name, password_hash) VALUES ($1,$2,$3,$4) RETURNING id`,
		in.Email, in.Username, strings.TrimSpace(in.DisplayName), hashPassword(in.Password)).Scan(&id)
	if err != nil {
		response.Fail(w, 409, "ACCOUNT_EXISTS", "Email atau username sudah terdaftar.")
		return
	}

	raw, hashed := randomToken()
	_, _ = a.DB.Exec(r.Context(),
		`INSERT INTO auth_tokens (user_id, type, token_hash, expires_at) VALUES ($1,'VERIFY_EMAIL',$2,now()+interval '24 hours')`,
		id, hashed)
	payload, _ := json.Marshal(map[string]string{
		"to": in.Email, "subject": "Verifikasi akun nasibWNI", "kind": "VERIFY_EMAIL", "token": raw,
	})
	_ = a.Queue.Enqueue(r.Context(), queue.Job{Type: queue.JobSendEmail, Payload: payload}, 0)

	token, err := jwt.Sign(a.Cfg.JWTSecret, id, "USER", 30*24*time.Hour)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal membuat sesi.")
		return
	}
	setSessionCookie(w, a, token)
	response.Created(w, map[string]any{"id": id, "email": in.Email, "username": in.Username, "display_name": in.DisplayName, "role": "USER"})
}

func login(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Format data tidak valid.")
		return
	}
	ident := strings.ToLower(strings.TrimSpace(in.Identifier))
	var id, hash, role string
	var suspended bool
	err := a.DB.QueryRow(r.Context(),
		`SELECT id, password_hash, role::text, is_suspended FROM users WHERE (email=$1 OR username=$1) AND deleted_at IS NULL`, ident).
		Scan(&id, &hash, &role, &suspended)
	if err != nil || suspended || !verifyPassword(hash, in.Password) {
		response.Fail(w, 401, "INVALID_CREDENTIALS", "Email/username atau password tidak sesuai.")
		return
	}
	token, err := jwt.Sign(a.Cfg.JWTSecret, id, role, 30*24*time.Hour)
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal membuat sesi.")
		return
	}
	setSessionCookie(w, a, token)
	response.OK(w, map[string]string{"id": id, "role": role})
}

func verify(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct{ Token string `json:"token"` }
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Token tidak valid.")
		return
	}
	sum := sha256.Sum256([]byte(in.Token))
	tag, err := a.DB.Exec(r.Context(),
		`UPDATE users SET is_verified=true WHERE id=(SELECT user_id FROM auth_tokens WHERE token_hash=$1 AND type='VERIFY_EMAIL' AND used_at IS NULL AND expires_at>now())`,
		hex.EncodeToString(sum[:]))
	if err != nil || tag.RowsAffected() == 0 {
		response.Fail(w, 400, "INVALID_TOKEN", "Token verifikasi tidak valid atau kedaluwarsa.")
		return
	}
	_, _ = a.DB.Exec(r.Context(), `UPDATE auth_tokens SET used_at=now() WHERE token_hash=$1`, hex.EncodeToString(sum[:]))
	response.OK(w, map[string]bool{"verified": true})
}

func forgotPassword(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct{ Email string `json:"email"` }
	if err := app.Decode(r, &in); err != nil {
		response.Fail(w, 422, "VALIDATION_ERROR", "Email tidak valid.")
		return
	}
	var id string
	err := a.DB.QueryRow(r.Context(), `SELECT id FROM users WHERE email=$1 AND deleted_at IS NULL`, strings.ToLower(in.Email)).Scan(&id)
	if err == nil {
		raw, hashed := randomToken()
		_, _ = a.DB.Exec(r.Context(),
			`INSERT INTO auth_tokens (user_id, type, token_hash, expires_at) VALUES ($1,'RESET_PASSWORD',$2,now()+interval '1 hour')`,
			id, hashed)
		payload, _ := json.Marshal(map[string]string{"to": in.Email, "subject": "Reset password nasibWNI", "kind": "RESET_PASSWORD", "token": raw})
		_ = a.Queue.Enqueue(r.Context(), queue.Job{Type: queue.JobSendEmail, Payload: payload}, 0)
	}
	response.OK(w, map[string]bool{"sent": true})
}

func resetPassword(w http.ResponseWriter, r *http.Request, a *app.App) {
	var in struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := app.Decode(r, &in); err != nil || len(in.Password) < 10 {
		response.Fail(w, 422, "VALIDATION_ERROR", "Password minimal 10 karakter.")
		return
	}
	sum := sha256.Sum256([]byte(in.Token))
	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memproses.")
		return
	}
	defer tx.Rollback(r.Context())
	var userID string
	err = tx.QueryRow(r.Context(),
		`SELECT user_id FROM auth_tokens WHERE token_hash=$1 AND type='RESET_PASSWORD' AND used_at IS NULL AND expires_at>now()`,
		hex.EncodeToString(sum[:])).Scan(&userID)
	if err != nil {
		response.Fail(w, 400, "INVALID_TOKEN", "Token reset tidak valid atau kedaluwarsa.")
		return
	}
	if _, err := tx.Exec(r.Context(), `UPDATE users SET password_hash=$1 WHERE id=$2`, hashPassword(in.Password), userID); err != nil {
		response.Fail(w, 500, "INTERNAL_ERROR", "Gagal memperbarui password.")
		return
	}
	_, _ = tx.Exec(r.Context(), `UPDATE auth_tokens SET used_at=now() WHERE token_hash=$1`, hex.EncodeToString(sum[:]))
	_ = tx.Commit(r.Context())
	response.OK(w, map[string]bool{"reset": true})
}
