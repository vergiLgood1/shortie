package config

import (
	"errors"
	"os"
)

// Config holds every environment value the service reads at startup.
type Config struct {
	Port           string
	BaseURL        string
	DatabaseURL    string
	OriginSecret   string
	IPSalt         string
	ResendAPIKey   string
	FromEmail      string
	MigrateOnStart bool
}

// Load reads the environment and fails fast when a required value is missing.
func Load() (Config, error) {
	cfg := Config{
		Port:           os.Getenv("PORT"),
		BaseURL:        os.Getenv("BASE_URL"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		OriginSecret:   os.Getenv("ORIGIN_SECRET"),
		IPSalt:         os.Getenv("IP_SALT"),
		ResendAPIKey:   os.Getenv("RESEND_API_KEY"),
		FromEmail:      os.Getenv("FROM_EMAIL"),
		MigrateOnStart: os.Getenv("MIGRATE_ON_START") == "true",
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

	return cfg, nil
}
