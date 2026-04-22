package integration

import (
	"context"
	"os"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
	"agent-memory/internal/store"
	"agent-memory/internal/testkit"
)

func TestPostgresExecutorAppliesCheckedInMigrationAndRoundTripsRecordAndSegments(t *testing.T) {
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

	segments := []retrieval.Segment{
		{ID: "seg-1", RecordID: "rec-1", Ordinal: 0, TokenStart: 0, TokenEnd: 1024, Content: "first chunk"},
		{ID: "seg-2", RecordID: "rec-1", Ordinal: 1, TokenStart: 896, TokenEnd: 1920, Content: "second chunk"},
	}
	if err := repo.InsertSegments("rec-1", segments); err != nil {
		t.Fatalf("expected segment insert, got %v", err)
	}

	loadedRecord, err := repo.LoadRecord("rec-1")
	if err != nil {
		t.Fatalf("expected record load, got %v", err)
	}
	if loadedRecord.Content != record.Content || loadedRecord.Kind != record.Kind {
		t.Fatalf("unexpected loaded record %#v", loadedRecord)
	}

	loadedSegments, err := repo.LoadSegments("rec-1")
	if err != nil {
		t.Fatalf("expected segment load, got %v", err)
	}
	if len(loadedSegments) != 2 || loadedSegments[1].TokenStart != 896 {
		t.Fatalf("unexpected loaded segments %#v", loadedSegments)
	}
}
