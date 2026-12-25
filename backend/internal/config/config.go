package config

import "os"

type Config struct {
	Port        string
	AppURL      string
	DatabaseURL string
	RedisURL    string
	JWTSecret   string
	UploadDir   string
	SMTPHost    string
	SMTPPort    string
	SMTPUser    string
	SMTPPass    string
	SMTPFrom    string
	CORSOrigins string
	GoogleID     string
	GoogleSecret string
	DiscordID    string
	DiscordSecret string
	FacebookID   string
	FacebookSecret string
}

func Load() Config {
	return Config{
		Port:        env("PORT", "8080"),
		AppURL:      env("APP_URL", "http://localhost:3000"),
		DatabaseURL: env("DATABASE_URL", "postgres://nasibwni:nasibwni@postgres:5432/nasibwni"),
		RedisURL:    env("REDIS_URL", "redis://redis:6379/0"),
		JWTSecret:   env("JWT_SECRET", "dev-only-secret-change-in-production"),
		UploadDir:   env("UPLOAD_DIR", "/app/uploads"),
		SMTPHost:    os.Getenv("SMTP_HOST"),
		SMTPPort:    env("SMTP_PORT", "587"),
		SMTPUser:    os.Getenv("SMTP_USER"),
		SMTPPass:    os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:      env("SMTP_FROM", "nasibWNI <no-reply@nasibwni.id>"),
		CORSOrigins:   env("CORS_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000"),
		GoogleID:      os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleSecret:  os.Getenv("GOOGLE_CLIENT_SECRET"),
		DiscordID:     os.Getenv("DISCORD_CLIENT_ID"),
		DiscordSecret: os.Getenv("DISCORD_CLIENT_SECRET"),
		FacebookID:    os.Getenv("FACEBOOK_CLIENT_ID"),
		FacebookSecret: os.Getenv("FACEBOOK_CLIENT_SECRET"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
