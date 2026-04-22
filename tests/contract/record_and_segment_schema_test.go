package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/retrieval"
	"agent-memory/internal/store"
)

func TestRecordAndSegmentSchemaRequiresCanonicalRecordTable(t *testing.T) {
	err := (store.Schema{}).Validate()
	if !errors.Is(err, store.ErrMissingRecordTable) {
		t.Fatalf("expected missing record table error, got %v", err)
	}
}

func TestRecordAndSegmentSchemaRequiresDerivedSegmentTable(t *testing.T) {
	err := (store.Schema{RecordTable: store.Table{Name: "canonical_records"}}).Validate()
	if !errors.Is(err, store.ErrMissingSegmentTable) {
		t.Fatalf("expected missing segment table error, got %v", err)
	}
}

func TestDerivedSegmentRequiresCanonicalBackreference(t *testing.T) {
	err := (retrieval.Segment{ID: "seg-1", Content: "chunk"}).Validate()
	if !errors.Is(err, retrieval.ErrMissingRecordID) {
		t.Fatalf("expected missing record id error, got %v", err)
	}
}

func TestDerivedSegmentAcceptsLosslessBackreference(t *testing.T) {
	segment := retrieval.Segment{
		ID:         "seg-1",
		RecordID:   "rec-1",
		Ordinal:    0,
		TokenStart: 0,
		TokenEnd:   1024,
		Content:    "exact chunk text",
	}
	if err := segment.Validate(); err != nil {
		t.Fatalf("expected valid segment, got %v", err)
	}
}
