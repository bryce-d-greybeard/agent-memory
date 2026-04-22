package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/testkit"
)

func TestCanonicalRecordModelRequiresProvenance(t *testing.T) {
	record := canonical.Record{
		Kind:     canonical.RecordMemoryContext,
		ID:       "r1",
		SourceID: "s1",
		Content:  "fact",
	}

	err := record.Validate()
	if !errors.Is(err, canonical.ErrMissingProvenance) {
		t.Fatalf("expected missing provenance error, got %v", err)
	}
}

func TestCanonicalRecordModelRequiresStructuredProvenance(t *testing.T) {
	record := canonical.Record{
		Kind:     canonical.RecordAction,
		ID:       "r1",
		SourceID: "s1",
		Content:  "did something",
		Provenance: canonical.Provenance{
			Origin: "chat",
		},
	}

	err := record.Validate()
	if !errors.Is(err, canonical.ErrInvalidProvenance) {
		t.Fatalf("expected invalid provenance error, got %v", err)
	}
}

func TestCanonicalRecordModelRejectsConflictingLineage(t *testing.T) {
	record := canonical.Record{
		Kind:        canonical.RecordPostmortem,
		ID:          "r2",
		SourceID:    "s1",
		Content:     "this action failed because X",
		Provenance:  testkit.CanonicalProvenance(),
		Supersedes:  []canonical.RecordID{"r1"},
		Contradicts: []canonical.RecordID{"r1"},
	}

	err := record.Validate()
	if !errors.Is(err, canonical.ErrConflictingLineage) {
		t.Fatalf("expected conflicting lineage error, got %v", err)
	}
}

func TestCanonicalRecordModelSupportsTypedLosslessRecords(t *testing.T) {
	record := canonical.Record{
		Kind:       canonical.RecordAfterAction,
		ID:         "r2",
		SourceID:   "s1",
		Content:    "after action report",
		Provenance: testkit.CanonicalProvenance(),
		Metadata: map[string]string{
			"operation": "memory-sync",
			"outcome":   "success",
		},
	}

	if err := record.Validate(); err != nil {
		t.Fatalf("expected valid record, got %v", err)
	}
	if record.Kind != canonical.RecordAfterAction {
		t.Fatalf("expected after-action kind, got %q", record.Kind)
	}
	if record.Metadata["operation"] != "memory-sync" {
		t.Fatalf("expected metadata preservation, got %#v", record.Metadata)
	}
}
