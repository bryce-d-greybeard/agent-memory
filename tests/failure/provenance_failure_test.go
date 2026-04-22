package failure

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/provider"
)

func TestCanonicalWriteFailsWithoutProvenance(t *testing.T) {
	note := canonical.Note{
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
