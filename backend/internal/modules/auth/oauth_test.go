package auth

import (
	"testing"

	"github.com/nasibwni/backend/internal/app"
	"github.com/nasibwni/backend/internal/config"
)

func TestDeriveUsername(t *testing.T) {
	u := deriveUsername("Rina.Andi+2026@gmail.com")
	if len(u) < 3 || len(u) > 20 {
		t.Fatalf("unexpected length: %q", u)
	}
	for _, c := range u {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
			t.Fatalf("invalid character in %q", u)
		}
	}
}

func TestFrontendURL(t *testing.T) {
	a := config.Config{AppURL: "http://127.0.0.1:8080", CORSOrigins: "http://localhost:3000,http://127.0.0.1:3000"}
	if got := frontendURL(app.App{Cfg: a}); got != "http://localhost:3000" {
		t.Fatalf("unexpected frontend URL: %s", got)
	}
	prod := config.Config{AppURL: "https://nasibwni.id", CORSOrigins: "https://nasibwni.id"}
	if got := frontendURL(app.App{Cfg: prod}); got != "https://nasibwni.id" {
		t.Fatalf("unexpected prod frontend URL: %s", got)
	}
}
