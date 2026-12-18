package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port         string
	DatabaseURL  string
	AppEnv       string
	CookieName   string
	CookieSecure bool
	SessionTTL   time.Duration
	LogLevel     string
}

func Load() (Config, error) {
	cfg := Config{
		Port:       envOr("PORT", "8080"),
		AppEnv:     envOr("APP_ENV", "dev"),
		CookieName: envOr("COOKIE_NAME", "fd_session"),
		LogLevel:   envOr("LOG_LEVEL", "info"),
	}

	cfg.DatabaseURL = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL é obrigatória")
	}

	secureRaw := envOr("COOKIE_SECURE", "false")
	secure, err := strconv.ParseBool(secureRaw)
	if err != nil {
		return Config{}, fmt.Errorf("COOKIE_SECURE inválido: %q", secureRaw)
	}
	cfg.CookieSecure = secure

	ttlRaw := envOr("SESSION_TTL", "720h")
	ttl, err := time.ParseDuration(ttlRaw)
	if err != nil || ttl <= 0 {
		return Config{}, fmt.Errorf("SESSION_TTL inválido: %q", ttlRaw)
	}
	cfg.SessionTTL = ttl

	if cfg.AppEnv == "production" {
		if !cfg.CookieSecure {
			return Config{}, errors.New("COOKIE_SECURE deve ser true em produção")
		}
		if !strings.HasPrefix(cfg.CookieName, "__Host-") {
			return Config{}, errors.New("COOKIE_NAME deve ter prefixo __Host- em produção")
		}
	}

	return cfg, nil
}

func envOr(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}
