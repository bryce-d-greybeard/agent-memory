package integration

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
	"agent-memory/internal/store"
	"agent-memory/internal/testkit"
)

func TestRepositoryOperationsInsertAndLoadRecord(t *testing.T) {
	repo, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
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
	if loaded.Content != "lossless record payload" {
		t.Fatalf("unexpected record %#v", loaded)
	}
}

func TestRepositoryOperationsRejectSegmentsForMissingRecord(t *testing.T) {
	repo, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}

	err = repo.InsertSegments("missing", []retrieval.Segment{{
		ID:       "seg-1",
		RecordID: "missing",
		Content:  "chunk",
	}})
	if !errors.Is(err, store.ErrRecordNotFound) {
		t.Fatalf("expected record not found error, got %v", err)
	}
}

func TestRepositoryOperationsInsertAndLoadSegments(t *testing.T) {
	repo, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}

	record := canonical.Record{
		ID:         "rec-1",
		Kind:       canonical.RecordCorpus,
		SourceID:   "s1",
		SourceType: "file",
		Content:    "lossless corpus payload",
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

	loaded, err := repo.LoadSegments("rec-1")
	if err != nil {
		t.Fatalf("expected segment load, got %v", err)
	}
	if len(loaded) != 2 || loaded[1].TokenStart != 896 {
		t.Fatalf("unexpected loaded segments %#v", loaded)
	}
}
