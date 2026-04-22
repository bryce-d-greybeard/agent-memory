package canonical

import "errors"

// NoteID is the stable identifier for one canonical note.
type NoteID string

// SourceID identifies the upstream source that produced or justified a note.
type SourceID string

// NoteKind distinguishes fact-like truth units from other canonical records.
type NoteKind string

const (
	NoteFact        NoteKind = "fact"
	NoteObservation NoteKind = "observation"
	NoteDecision    NoteKind = "decision"
)

var (
	ErrMissingProvenance   = errors.New("canonical note requires provenance")
	ErrMissingSourceID     = errors.New("canonical note requires source id")
	ErrMissingContent      = errors.New("canonical note requires content")
	ErrMissingNoteKind     = errors.New("canonical note requires kind")
	ErrInvalidProvenance   = errors.New("canonical note requires trace and origin provenance")
	ErrConflictingLineage  = errors.New("canonical note cannot both supersede and contradict the same note")
)

// Provenance captures minimum source-trace information required to justify canonical truth.
type Provenance struct {
	Origin string
	Trace  string
}

// Note represents the canonical truth unit for the rewritten memory service.
type Note struct {
	ID          NoteID
	Kind        NoteKind
	SourceID    SourceID
	SourceType  string
	Content     string
	Provenance  Provenance
	CreatedAt   string
	UpdatedAt   string
	Supersedes  []NoteID
	Contradicts []NoteID
}

// Validate enforces minimum truth-layer requirements.
func (n Note) Validate() error {
	if n.Kind == "" {
		return ErrMissingNoteKind
	}
	if n.Content == "" {
		return ErrMissingContent
	}
	if n.SourceID == "" {
		return ErrMissingSourceID
	}
	if n.Provenance == (Provenance{}) {
		return ErrMissingProvenance
	}
	if n.Provenance.Origin == "" || n.Provenance.Trace == "" {
		return ErrInvalidProvenance
	}

	contradictions := make(map[NoteID]struct{}, len(n.Contradicts))
	for _, id := range n.Contradicts {
		contradictions[id] = struct{}{}
	}
	for _, id := range n.Supersedes {
		if _, exists := contradictions[id]; exists {
			return ErrConflictingLineage
		}
	}
	return nil
}
