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
	note := canonical.Note{
		Kind:     canonical.NoteFact,
		ID:       "n1",
		SourceID: "s1",
		Content:  "fact",
	}
	if !errors.Is(note.Validate(), canonical.ErrMissingProvenance) {
		t.Fatalf("expected canonical provenance failure")
	}

	err := provider.ValidateWriteRequest(provider.WriteRequest{
		Kind:    provider.ArtifactCanonical,
		Content: note.Content,
	})
	if !errors.Is(err, provider.ErrCanonicalNeedsProvenance) {
		t.Fatalf("expected provider provenance failure, got %v", err)
	}
}

func TestCanonicalWriteFailsWithoutTraceableProvenance(t *testing.T) {
	err := service.ValidateCanonicalWriteRequest(api.WriteCanonicalNoteRequest{
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "fact",
		Provenance: map[string]string{"source": "chat"},
	})
	if !errors.Is(err, canonical.ErrInvalidProvenance) {
		t.Fatalf("expected invalid provenance error, got %v", err)
	}
}
