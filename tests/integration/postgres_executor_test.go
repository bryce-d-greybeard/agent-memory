package integration

import (
	"context"
	"os"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/store"
	"agent-memory/internal/testkit"
)

func TestPostgresExecutorCanRunMigrationAndRoundTripRecord(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("embedded postgres initdb cannot run as root")
	}
	ctx := context.Background()
	exec, err := store.NewPostgresExecutor(ctx, store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected embedded postgres executor, got %v", err)
	}
	defer func() { _ = exec.Close(ctx) }()

	migration := store.ExecCommand{SQL: `
CREATE TABLE canonical_records (
    record_id TEXT PRIMARY KEY,
    record_kind TEXT NOT NULL,
    source_id TEXT NOT NULL,
    source_type TEXT NOT NULL,
    content TEXT NOT NULL,
    provenance_origin TEXT NOT NULL,
    provenance_trace TEXT NOT NULL,
    metadata_json TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE derived_segments (
    segment_id TEXT PRIMARY KEY,
    record_id TEXT NOT NULL REFERENCES canonical_records(record_id),
    ordinal INTEGER NOT NULL,
    token_start INTEGER NOT NULL,
    token_end INTEGER NOT NULL,
    content TEXT NOT NULL
);`}
	if err := exec.Exec(migration); err != nil {
		t.Fatalf("expected migration exec, got %v", err)
	}

	base, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}
	repo, err := base.WithExecutor(exec)
	if err != nil {
		t.Fatalf("expected executor binding, got %v", err)
	}

	record := canonical.Record{
		ID:         "rec-1",
		Kind:       canonical.RecordMemoryContext,
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "lossless record payload",
		Provenance: testkit.CanonicalProvenance(),
	}
	if err := repo.InsertRecord(record); err != nil {
		t.Fatalf("expected record insert, got %v", err)
	}

	loaded, err := repo.LoadRecord("rec-1")
	if err != nil {
		t.Fatalf("expected record load, got %v", err)
	}
	if loaded.Content != record.Content || loaded.Kind != record.Kind {
		t.Fatalf("unexpected loaded record %#v", loaded)
	}
}
