package config

import (
	"testing"
	"time"
)

func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"PORT", "DATABASE_URL", "APP_ENV", "COOKIE_NAME", "COOKIE_SECURE", "SESSION_TTL", "LOG_LEVEL"} {
		t.Setenv(k, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want 8080", cfg.Port)
	}
	if cfg.AppEnv != "dev" {
		t.Errorf("AppEnv = %q, want dev", cfg.AppEnv)
	}
	if cfg.CookieName != "fd_session" {
		t.Errorf("CookieName = %q, want fd_session", cfg.CookieName)
	}
	if cfg.CookieSecure {
		t.Errorf("CookieSecure = true, want false")
	}
	if cfg.SessionTTL != 720*time.Hour {
		t.Errorf("SessionTTL = %v, want 720h", cfg.SessionTTL)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want info", cfg.LogLevel)
	}
	if cfg.DatabaseURL != "postgres://u:p@localhost:5432/db" {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	clearConfigEnv(t)
	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want error for missing DATABASE_URL")
	}
}

func TestLoadRejectsInsecureProd(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db")

	t.Setenv("APP_ENV", "production")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("COOKIE_NAME", "__Host-fd_session")
	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want error for insecure cookie in production")
	}

	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("COOKIE_NAME", "fd_session")
	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want error for cookie name without __Host- in production")
	}

	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("COOKIE_NAME", "__Host-fd_session")
	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v, want nil for valid production config", err)
	}
}
