package database

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/yaabunayaa/lifelog/backend/internal/config"
)

func TestPoolConfigUsesProxySafeQueryMode(t *testing.T) {
	cfg := config.Config{
		DatabaseURL:       "postgres://localhost/lifelog",
		DBMaxConns:        5,
		DBMinConns:        1,
		DBMaxConnLifetime: 30 * time.Minute,
		DBMaxConnIdleTime: 5 * time.Minute,
	}

	poolConfig, err := newPoolConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if poolConfig.ConnConfig.DefaultQueryExecMode != pgx.QueryExecModeSimpleProtocol {
		t.Fatalf("query mode = %v, want simple protocol", poolConfig.ConnConfig.DefaultQueryExecMode)
	}
}
