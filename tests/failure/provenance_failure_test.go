package failure

import (
	"errors"
	"testing"

	"agent-memory/internal/api"
	"agent-memory/internal/canonical"
	"agent-memory/internal/provider"
	"agent-memory/internal/service"
)

func TestCanonicalWriteFailsWithoutProvenance(t *testing.T) {
	record := canonical.Record{
		Kind:     canonical.RecordMemoryContext,
		ID:       "r1",
		SourceID: "s1",
		Content:  "fact",
	}
	if !errors.Is(record.Validate(), canonical.ErrMissingProvenance) {
		t.Fatalf("expected canonical provenance failure")
	}

	err := provider.ValidateWriteRequest(provider.WriteRequest{
		Kind:    provider.ArtifactCanonical,
		Content: record.Content,
	})
	if !errors.Is(err, provider.ErrCanonicalNeedsProvenance) {
		t.Fatalf("expected provider provenance failure, got %v", err)
	}
}

func TestCanonicalWriteFailsWithoutTraceableProvenance(t *testing.T) {
	err := service.ValidateCanonicalWriteRequest(api.WriteCanonicalRecordRequest{
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "fact",
		Provenance: map[string]string{"source": "chat"},
	})
	if !errors.Is(err, canonical.ErrInvalidProvenance) {
		t.Fatalf("expected invalid provenance error, got %v", err)
	}
}
