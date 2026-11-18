package config_test

import (
	"testing"

	"github.com/diyoanggara/shortie/api/internal/config"
)

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("IP_SALT", "salt")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() error = nil, want error for missing DATABASE_URL")
	}
}

func TestLoadRequiresIPSalt(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/shortie")
	t.Setenv("IP_SALT", "")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() error = nil, want error for missing IP_SALT")
	}
}

func TestLoadDefaultsPortAndParsesMigrateFlag(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/shortie")
	t.Setenv("IP_SALT", "salt")
	t.Setenv("PORT", "")
	t.Setenv("MIGRATE_ON_START", "true")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("Port = %q, want 8080", cfg.Port)
	}
	if !cfg.MigrateOnStart {
		t.Fatal("MigrateOnStart = false, want true")
	}
}
