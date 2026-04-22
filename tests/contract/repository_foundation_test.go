package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
	"agent-memory/internal/store"
	"agent-memory/internal/testkit"
)

func TestRepositoryFoundationRequiresValidStoreConfig(t *testing.T) {
	_, err := store.NewRepository(store.Config{})
	if !errors.Is(err, store.ErrMissingRepositoryConfig) {
		t.Fatalf("expected missing repository config error, got %v", err)
	}
}

func TestRepositoryFoundationAcceptsValidatedRecord(t *testing.T) {
	repo, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}

	record := canonical.Record{
		ID:         "rec-1",
		Kind:       canonical.RecordMemoryContext,
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "context payload",
		Provenance: testkit.CanonicalProvenance(),
	}
	if err := repo.PrepareRecord(record); err != nil {
		t.Fatalf("expected valid record preparation, got %v", err)
	}
}

func TestRepositoryFoundationRejectsInvalidSegment(t *testing.T) {
	repo, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}

	err = repo.PrepareSegment(retrieval.Segment{ID: "seg-1"})
	if !errors.Is(err, retrieval.ErrMissingRecordID) {
		t.Fatalf("expected missing record id error, got %v", err)
	}
}

func TestRepositoryFoundationAcceptsValidatedGroup(t *testing.T) {
	repo, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}

	group := retrieval.Group{ID: "group-1", Label: "project alpha", Kind: "project"}
	if err := repo.PrepareGroup(group); err != nil {
		t.Fatalf("expected valid group preparation, got %v", err)
	}
}
