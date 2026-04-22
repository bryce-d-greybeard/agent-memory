package integration

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"agent-memory/internal/store"
)

func TestEmbeddedPostgresPgvectorAvailability(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("embedded postgres initdb cannot run as root")
	}
	ctx := context.Background()
	exec, err := store.NewPostgresExecutor(ctx, store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected embedded postgres executor, got %v", err)
	}
	defer func() { _ = exec.Close(ctx) }()

	if err := store.ApplyMigrations(exec, store.DefaultMigrationSet()); err != nil {
		t.Fatalf("expected migration apply, got %v", err)
	}

	err = exec.Exec(store.ExecCommand{SQL: "CREATE EXTENSION IF NOT EXISTS vector"})
	if err == nil {
		return
	}
	if !strings.Contains(err.Error(), "extension \"vector\" is not available") {
		t.Fatalf("expected pgvector availability probe result, got %v", err)
	}
	t.Skip("pgvector is not shipped in the current embedded Postgres bundle")
}

func TestMigrationSetStillValidWithoutPgvector(t *testing.T) {
	if err := store.DefaultMigrationSet().Validate(); err != nil {
		t.Fatalf("expected default migration set, got %v", err)
	}
	if errors.Is(store.DefaultMigrationSet().Validate(), store.ErrMissingInitialMigration) {
		t.Fatal("unexpected missing initial migration")
	}
}
