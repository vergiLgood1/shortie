package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
)

// Config holds every environment value the service reads at startup.
type Config struct {
	Port              string
	BaseURL           string
	DatabaseURL       string
	DatabaseURLDirect string
	OriginSecret      string
	IPSalt            string
	ResendAPIKey      string
	FromEmail         string
	MigrateOnStart    bool
}

// Load reads the environment and fails fast when a required value is missing.
func Load() (Config, error) {
	cfg := Config{
		Port:              os.Getenv("PORT"),
		BaseURL:           os.Getenv("BASE_URL"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		DatabaseURLDirect: os.Getenv("DATABASE_URL_DIRECT"),
		OriginSecret:      os.Getenv("ORIGIN_SECRET"),
		IPSalt:            os.Getenv("IP_SALT"),
		ResendAPIKey:      os.Getenv("RESEND_API_KEY"),
		FromEmail:         os.Getenv("FROM_EMAIL"),
		MigrateOnStart:    os.Getenv("MIGRATE_ON_START") == "true",
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is required")
	}
	if cfg.IPSalt == "" {
		return Config{}, errors.New("config: IP_SALT is required")
	}

	base, err := url.Parse(cfg.BaseURL)
	if cfg.BaseURL == "" || err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
		return Config{}, errors.New("config: BASE_URL must be an absolute http or https url")
	}

	// Behind Cloudflare every request arrives from the same proxy address.
	// Without the shared secret RealIP cannot trust CF-Connecting-IP, so every
	// client would share one rate-limit bucket. Local development skips it.
	if cfg.OriginSecret == "" && !isLoopback(base.Hostname()) {
		return Config{}, fmt.Errorf("config: ORIGIN_SECRET is required when BASE_URL is %s", base.Host)
	}

	return cfg, nil
}

// MigrateURL is the connection schema changes use. A direct, non-pooled
// session is what Neon asks for: migrations cannot run across a transaction
// pooler. DATABASE_URL_DIRECT is optional and falls back to DATABASE_URL, so a
// local database or a plain Postgres needs no extra variable.
func (c Config) MigrateURL() string {
	if c.DatabaseURLDirect != "" {
		return c.DatabaseURLDirect
	}
	return c.DatabaseURL
}

// isLoopback reports whether host names this machine.
func isLoopback(host string) bool {
	switch host {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}
