package integration

import (
	"errors"
	"strings"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
	"agent-memory/internal/store"
	"agent-memory/internal/testkit"
)

func TestRepositoryOperationsInsertAndLoadRecord(t *testing.T) {
	base, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}
	exec := &testkit.RecordingExecutor{
		QueryOneFn: func(cmd store.ExecCommand) (map[string]any, error) {
			if !strings.Contains(cmd.SQL, "SELECT record_id") {
				t.Fatalf("unexpected query %q", cmd.SQL)
			}
			return map[string]any{
				"record_id":         "rec-1",
				"record_kind":       "memory-context",
				"source_id":         "s1",
				"source_type":       "chat",
				"content":           "lossless record payload",
				"provenance_origin": "fixture",
				"provenance_trace":  "contract-test",
				"created_at":        "",
				"updated_at":        "",
			}, nil
		},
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
	if len(exec.Execs) != 1 || !strings.Contains(exec.Execs[0].SQL, "INSERT INTO canonical_records") {
		t.Fatalf("expected canonical record insert SQL, got %#v", exec.Execs)
	}

	loaded, err := repo.LoadRecord("rec-1")
	if err != nil {
		t.Fatalf("expected record load, got %v", err)
	}
	if loaded.Content != "lossless record payload" {
		t.Fatalf("unexpected record %#v", loaded)
	}
}

func TestRepositoryOperationsRejectSegmentsForMissingRecordBackreference(t *testing.T) {
	base, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}
	repo, err := base.WithExecutor(&testkit.RecordingExecutor{})
	if err != nil {
		t.Fatalf("expected executor binding, got %v", err)
	}

	err = repo.InsertSegments("rec-1", []retrieval.Segment{{
		ID:       "seg-1",
		RecordID: "wrong",
		Content:  "chunk",
	}})
	if !errors.Is(err, retrieval.ErrMissingRecordID) {
		t.Fatalf("expected missing record id error, got %v", err)
	}
}

func TestRepositoryOperationsInsertAndLoadSegments(t *testing.T) {
	base, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}
	exec := &testkit.RecordingExecutor{
		QueryManyFn: func(cmd store.ExecCommand) ([]map[string]any, error) {
			if !strings.Contains(cmd.SQL, "SELECT segment_id") {
				t.Fatalf("unexpected query %q", cmd.SQL)
			}
			return []map[string]any{
				{"segment_id": "seg-1", "record_id": "rec-1", "ordinal": 0, "token_start": 0, "token_end": 1024, "content": "first chunk"},
				{"segment_id": "seg-2", "record_id": "rec-1", "ordinal": 1, "token_start": 896, "token_end": 1920, "content": "second chunk"},
			}, nil
		},
	}
	repo, err := base.WithExecutor(exec)
	if err != nil {
		t.Fatalf("expected executor binding, got %v", err)
	}

	segments := []retrieval.Segment{
		{ID: "seg-1", RecordID: "rec-1", Ordinal: 0, TokenStart: 0, TokenEnd: 1024, Content: "first chunk"},
		{ID: "seg-2", RecordID: "rec-1", Ordinal: 1, TokenStart: 896, TokenEnd: 1920, Content: "second chunk"},
	}
	if err := repo.InsertSegments("rec-1", segments); err != nil {
		t.Fatalf("expected segment insert, got %v", err)
	}
	if len(exec.Execs) != 2 || !strings.Contains(exec.Execs[0].SQL, "INSERT INTO derived_segments") {
		t.Fatalf("expected derived segment insert SQL, got %#v", exec.Execs)
	}

	loaded, err := repo.LoadSegments("rec-1")
	if err != nil {
		t.Fatalf("expected segment load, got %v", err)
	}
	if len(loaded) != 2 || loaded[1].TokenStart != 896 {
		t.Fatalf("unexpected loaded segments %#v", loaded)
	}
}
