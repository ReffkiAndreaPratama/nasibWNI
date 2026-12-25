package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/pkg/jwt"
	"github.com/nasibwni/backend/internal/pkg/response"
)

type oauthProvider struct {
	AuthURL  string
	TokenURL string
	UserURL  string
	Scopes   string
	ClientID func(app.App) string
	Secret   func(app.App) string
}

var providers = map[string]oauthProvider{
	"google": {
		AuthURL: "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL: "https://oauth2.googleapis.com/token",
		UserURL: "https://www.googleapis.com/oauth2/v2/userinfo",
		Scopes: "openid email profile",
		ClientID: func(a app.App) string { return a.Cfg.GoogleID },
		Secret: func(a app.App) string { return a.Cfg.GoogleSecret },
	},
	"discord": {
		AuthURL: "https://discord.com/api/oauth2/authorize",
		TokenURL: "https://discord.com/api/oauth2/token",
		UserURL: "https://discord.com/api/users/@me",
		Scopes: "identify email",
		ClientID: func(a app.App) string { return a.Cfg.DiscordID },
		Secret: func(a app.App) string { return a.Cfg.DiscordSecret },
	},
	"facebook": {
		AuthURL: "https://www.facebook.com/v21.0/dialog/oauth",
		TokenURL: "https://graph.facebook.com/v21.0/oauth/access_token",
		UserURL: "https://graph.facebook.com/me?fields=id,name,email",
		Scopes: "email public_profile",
		ClientID: func(a app.App) string { return a.Cfg.FacebookID },
		Secret: func(a app.App) string { return a.Cfg.FacebookSecret },
	},
}

func frontendURL(a app.App) string {
	for _, o := range strings.Split(a.Cfg.CORSOrigins, ",") {
		if o = strings.TrimSpace(o); o != "" && !strings.Contains(o, "8080") {
			return o
		}
	}
	return a.Cfg.AppURL
}

func callbackURL(a app.App, provider string) string {
	return strings.TrimRight(a.Cfg.AppURL, "/") + "/api/v1/auth/oauth/" + provider + "/callback"
}

func listOAuthProviders(w http.ResponseWriter, a *app.App) {
	enabled := []string{}
	for name, p := range providers {
		if p.ClientID(*a) != "" && p.Secret(*a) != "" {
			enabled = append(enabled, name)
		}
	}
	response.OK(w, map[string]any{"providers": enabled, "baseUrl": strings.TrimRight(a.Cfg.AppURL, "/")})
}

func oauthStart(w http.ResponseWriter, r *http.Request, a *app.App) {
	provider := r.PathValue("provider")
	p, ok := providers[provider]
	if !ok || p.ClientID(*a) == "" || p.Secret(*a) == "" {
		response.Fail(w, 400, "OAUTH_NOT_CONFIGURED", "Provider OAuth belum dikonfigurasi.")
		return
	}
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	state := hex.EncodeToString(b)
	if a.Redis != nil {
		_ = a.Redis.Set(r.Context(), "oauth:state:"+state, provider, 10*time.Minute).Err()
	} else {
		http.SetCookie(w, &http.Cookie{Name: "oauth_state", Value: state, Path: "/", MaxAge: 600, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}

	params := url.Values{}
	params.Set("client_id", p.ClientID(*a))
	params.Set("redirect_uri", callbackURL(*a, provider))
	params.Set("response_type", "code")
	params.Set("scope", p.Scopes)
	params.Set("state", state)
	http.Redirect(w, r, p.AuthURL+"?"+params.Encode(), http.StatusFound)
}

func oauthCallback(w http.ResponseWriter, r *http.Request, a *app.App) {
	provider := r.PathValue("provider")
	p, ok := providers[provider]
	failRedirect := func(reason string) {
		http.Redirect(w, r, frontendURL(*a)+"/login?error="+url.QueryEscape(reason), http.StatusFound)
	}
	if !ok || p.ClientID(*a) == "" || p.Secret(*a) == "" {
		failRedirect("oauth_not_configured")
		return
	}
	state := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	if state == "" || code == "" {
		failRedirect("oauth_cancelled")
		return
	}
	var valid bool
	if a.Redis != nil {
		val, err := a.Redis.Get(r.Context(), "oauth:state:"+state).Result()
		valid = err == nil && val == provider
		_ = a.Redis.Del(r.Context(), "oauth:state:"+state).Err()
	} else {
		c, err := r.Cookie("oauth_state")
		valid = err == nil && c.Value == state
	}
	if !valid {
		failRedirect("invalid_state")
		return
	}

	form := url.Values{}
	form.Set("client_id", p.ClientID(*a))
	form.Set("client_secret", p.Secret(*a))
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", callbackURL(*a, provider))
	tokenResp, err := http.PostForm(p.TokenURL, form)
	if err != nil {
		failRedirect("token_exchange_failed")
		return
	}
	defer tokenResp.Body.Close()
	tokenBody, _ := io.ReadAll(io.LimitReader(tokenResp.Body, 1<<20))
	if tokenResp.StatusCode >= 400 {
		failRedirect("token_exchange_failed")
		return
	}
	var tokenData struct {
		AccessToken string `json:"access_token"`
	}
	if json.Unmarshal(tokenBody, &tokenData) != nil || tokenData.AccessToken == "" {
		failRedirect("no_access_token")
		return
	}

	req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, p.UserURL, nil)
	req.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)
	req.Header.Set("Accept", "application/json")
	userResp, err := http.DefaultClient.Do(req)
	if err != nil {
		failRedirect("profile_failed")
		return
	}
	defer userResp.Body.Close()
	userBody, _ := io.ReadAll(io.LimitReader(userResp.Body, 1<<20))
	if userResp.StatusCode >= 400 {
		failRedirect("profile_failed")
		return
	}
	var profile map[string]any
	if json.Unmarshal(userBody, &profile) != nil {
		failRedirect("profile_invalid")
		return
	}
	var providerID, email, name string
	switch provider {
	case "google":
		providerID, _ = profile["id"].(string)
		email, _ = profile["email"].(string)
		name, _ = profile["name"].(string)
	case "discord":
		providerID, _ = profile["id"].(string)
		email, _ = profile["email"].(string)
		name, _ = profile["global_name"].(string)
		if name == "" {
			name, _ = profile["username"].(string)
		}
	case "facebook":
		providerID, _ = profile["id"].(string)
		email, _ = profile["email"].(string)
		name, _ = profile["name"].(string)
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if providerID == "" || email == "" {
		failRedirect("email_required")
		return
	}
	if name == "" {
		name = strings.Split(email, "@")[0]
	}

	// Cari akun tertaut → akun email terverifikasi → buat baru
	var userID, role string
	err = a.DB.QueryRow(r.Context(), `SELECT user_id::text, u.role::text FROM oauth_accounts oa
		JOIN users u ON u.id=oa.user_id WHERE oa.provider=$1 AND oa.provider_user_id=$2`, provider, providerID).Scan(&userID, &role)
	if err != nil {
		var verified bool
		err = a.DB.QueryRow(r.Context(), `SELECT id::text, role::text, is_verified FROM users WHERE email=$1 AND deleted_at IS NULL`, email).Scan(&userID, &role, &verified)
		if err == nil && !verified {
			failRedirect("email_unverified_conflict")
			return
		}
		if err != nil {
			username := deriveUsername(email)
			display := truncate(name, 50)
			randomHash := hashPassword(randomTokenForPassword())
			err = a.DB.QueryRow(r.Context(), `INSERT INTO users (email, username, display_name, password_hash, role, is_verified)
				VALUES ($1,$2,$3,$4,'USER',true) RETURNING id::text`, email, username, display, randomHash).Scan(&userID)
			if err != nil {
				failRedirect("account_create_failed")
				return
			}
			role = "USER"
		}
		_, _ = a.DB.Exec(r.Context(), `INSERT INTO oauth_accounts (provider, provider_user_id, user_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, provider, providerID, userID)
	}
	var suspended bool
	_ = a.DB.QueryRow(r.Context(), `SELECT is_suspended FROM users WHERE id=$1`, userID).Scan(&suspended)
	if suspended {
		failRedirect("account_suspended")
		return
	}

	token, err := jwt.Sign(a.Cfg.JWTSecret, userID, role, 30*24*time.Hour)
	if err != nil {
		failRedirect("session_failed")
		return
	}
	setSessionCookie(w, a, token)
	http.Redirect(w, r, frontendURL(*a)+"/beranda", http.StatusFound)
}

var nonAlphaNum = regexp.MustCompile(`[^a-z0-9_]`)

func deriveUsername(email string) string {
	base := nonAlphaNum.ReplaceAllString(strings.ToLower(strings.Split(email, "@")[0]), "_")
	if len(base) < 3 {
		base = "user_" + base
	}
	if len(base) > 15 {
		base = base[:15]
	}
	suffix := hex.EncodeToString([]byte(email))[:4]
	return base + "_" + suffix
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}

func randomTokenForPassword() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
