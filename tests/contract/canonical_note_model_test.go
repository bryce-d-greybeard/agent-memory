package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/testkit"
)

func TestCanonicalNoteModelRequiresProvenance(t *testing.T) {
	note := canonical.Note{
		Kind:     canonical.NoteFact,
		ID:       "n1",
		SourceID: "s1",
		Content:  "fact",
	}

	err := note.Validate()
	if !errors.Is(err, canonical.ErrMissingProvenance) {
		t.Fatalf("expected missing provenance error, got %v", err)
	}
}

func TestCanonicalNoteModelRequiresStructuredProvenance(t *testing.T) {
	note := canonical.Note{
		Kind:     canonical.NoteFact,
		ID:       "n1",
		SourceID: "s1",
		Content:  "fact",
		Provenance: canonical.Provenance{
			Origin: "chat",
		},
	}

	err := note.Validate()
	if !errors.Is(err, canonical.ErrInvalidProvenance) {
		t.Fatalf("expected invalid provenance error, got %v", err)
	}
}

func TestCanonicalNoteModelRejectsConflictingLineage(t *testing.T) {
	note := canonical.Note{
		Kind:        canonical.NoteDecision,
		ID:          "n2",
		SourceID:    "s1",
		Content:     "replacement fact",
		Provenance:  testkit.CanonicalProvenance(),
		Supersedes:  []canonical.NoteID{"n1"},
		Contradicts: []canonical.NoteID{"n1"},
	}

	err := note.Validate()
	if !errors.Is(err, canonical.ErrConflictingLineage) {
		t.Fatalf("expected conflicting lineage error, got %v", err)
	}
}

func TestCanonicalNoteModelRepresentsSupersessionExplicitly(t *testing.T) {
	note := canonical.Note{
		Kind:       canonical.NoteDecision,
		ID:         "n2",
		SourceID:   "s1",
		Content:    "replacement fact",
		Provenance: testkit.CanonicalProvenance(),
		Supersedes: []canonical.NoteID{"n1"},
	}

	if err := note.Validate(); err != nil {
		t.Fatalf("expected valid note, got %v", err)
	}
	if len(note.Supersedes) != 1 || note.Supersedes[0] != "n1" {
		t.Fatalf("expected explicit supersession, got %#v", note.Supersedes)
	}
}
