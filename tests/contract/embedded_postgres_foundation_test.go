package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/store"
)

func TestEmbeddedPostgresFoundationRequiresDSN(t *testing.T) {
	err := (store.Config{}).Validate()
	if !errors.Is(err, store.ErrMissingDSN) {
		t.Fatalf("expected missing dsn error, got %v", err)
	}
}

func TestEmbeddedPostgresFoundationAcceptsConfig(t *testing.T) {
	cfg := store.Config{
		DSN:            "postgres://embedded",
		Schema:         "agent_memory",
		MigrationsPath: "internal/store/migrations",
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid store config, got %v", err)
	}
}
