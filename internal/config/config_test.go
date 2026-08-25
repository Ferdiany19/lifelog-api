package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/lifelog")
	t.Setenv("JWT_SECRET", "this-is-a-test-secret-with-at-least-32-characters")
	for _, key := range []string{"PORT", "JWT_EXPIRATION", "DB_MAX_CONNS", "DB_MIN_CONNS", "DB_MAX_CONN_LIFETIME", "DB_MAX_CONN_IDLE_TIME"} {
		_ = os.Unsetenv(key)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" || cfg.JWTExpiration != 24*time.Hour || cfg.DBMaxConns != 5 || cfg.DBMinConns != 1 || cfg.DBMaxConnLifetime != 30*time.Minute || cfg.DBMaxConnIdleTime != 5*time.Minute {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}
