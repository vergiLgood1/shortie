package config_test

import (
	"testing"

	"github.com/vergiLgood1/shortie/api/internal/config"
)

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("IP_SALT", "salt")
	t.Setenv("BASE_URL", "http://localhost:8080")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() error = nil, want error for missing DATABASE_URL")
	}
}

func TestLoadRequiresIPSalt(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/shortie")
	t.Setenv("IP_SALT", "")
	t.Setenv("BASE_URL", "http://localhost:8080")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() error = nil, want error for missing IP_SALT")
	}
}

func TestLoadDefaultsPortAndParsesMigrateFlag(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/shortie")
	t.Setenv("IP_SALT", "salt")
	t.Setenv("BASE_URL", "http://localhost:8080")
	t.Setenv("ORIGIN_SECRET", "")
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

func TestLoadRequiresBaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/shortie")
	t.Setenv("IP_SALT", "salt")
	t.Setenv("BASE_URL", "")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() error = nil, want error for missing BASE_URL")
	}
}

func TestLoadRejectsRelativeBaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/shortie")
	t.Setenv("IP_SALT", "salt")
	t.Setenv("BASE_URL", "/not-absolute")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() error = nil, want error for a relative BASE_URL")
	}
}

func TestLoadRequiresOriginSecretOutsideLocalhost(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/shortie")
	t.Setenv("IP_SALT", "salt")
	t.Setenv("BASE_URL", "https://shorte.id")
	t.Setenv("ORIGIN_SECRET", "")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() error = nil, want error for missing ORIGIN_SECRET in production")
	}

	t.Setenv("ORIGIN_SECRET", "shared-secret")
	if _, err := config.Load(); err != nil {
		t.Fatalf("Load() with ORIGIN_SECRET error = %v", err)
	}
}

func TestMigrateURLPrefersDirectConnection(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pw@ep-x-pooler.neon.tech/shortie")
	t.Setenv("DATABASE_URL_DIRECT", "postgres://user:pw@ep-x.neon.tech/shortie")
	t.Setenv("IP_SALT", "salt")
	t.Setenv("BASE_URL", "http://localhost:8080")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := cfg.MigrateURL(), "postgres://user:pw@ep-x.neon.tech/shortie"; got != want {
		t.Fatalf("MigrateURL() = %q, want %q", got, want)
	}
}

func TestMigrateURLFallsBackToDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/shortie")
	t.Setenv("DATABASE_URL_DIRECT", "")
	t.Setenv("IP_SALT", "salt")
	t.Setenv("BASE_URL", "http://localhost:8080")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got, want := cfg.MigrateURL(), "postgres://localhost/shortie"; got != want {
		t.Fatalf("MigrateURL() = %q, want %q", got, want)
	}
}
