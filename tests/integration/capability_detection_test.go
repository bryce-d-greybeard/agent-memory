package integration

import (
	"context"
	"os"
	"testing"

	"agent-memory/internal/store"
)

func TestEmbeddedPostgresExecutorDetectsPgvectorCapability(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("embedded postgres initdb cannot run as root")
	}
	ctx := context.Background()
	exec, err := store.NewPostgresExecutor(ctx, store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected embedded postgres executor, got %v", err)
	}
	defer func() { _ = exec.Close(ctx) }()

	if exec.HasCapability(store.CapabilityPgvector) {
		t.Fatal("expected pgvector capability to be false in current embedded bundle")
	}
}
