package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
)

func TestCanonicalNoteModelRequiresProvenance(t *testing.T) {
	note := canonical.Note{
		ID:       "n1",
		SourceID: "s1",
		Content:  "fact",
	}

	err := note.Validate()
	if !errors.Is(err, canonical.ErrMissingProvenance) {
		t.Fatalf("expected missing provenance error, got %v", err)
	}
}

func TestCanonicalNoteModelRepresentsSupersessionExplicitly(t *testing.T) {
	note := canonical.Note{
		ID:         "n2",
		SourceID:   "s1",
		Content:    "replacement fact",
		Provenance: map[string]string{"source": "test"},
		Supersedes: []canonical.NoteID{"n1"},
	}

	if err := note.Validate(); err != nil {
		t.Fatalf("expected valid note, got %v", err)
	}
	if len(note.Supersedes) != 1 || note.Supersedes[0] != "n1" {
		t.Fatalf("expected explicit supersession, got %#v", note.Supersedes)
	}
}
