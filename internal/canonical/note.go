package canonical

import "errors"

// NoteID is the stable identifier for one canonical note.
type NoteID string

// SourceID identifies the upstream source that produced or justified a note.
type SourceID string

var (
	ErrMissingProvenance = errors.New("canonical note requires provenance")
	ErrMissingSourceID   = errors.New("canonical note requires source id")
	ErrMissingContent    = errors.New("canonical note requires content")
)

// Note represents the canonical truth unit for the rewritten memory service.
type Note struct {
	ID          NoteID
	SourceID    SourceID
	SourceType  string
	Content     string
	Provenance  map[string]string
	CreatedAt   string
	UpdatedAt   string
	Supersedes  []NoteID
	Contradicts []NoteID
}

// Validate enforces minimum truth-layer requirements.
func (n Note) Validate() error {
	if n.Content == "" {
		return ErrMissingContent
	}
	if n.SourceID == "" {
		return ErrMissingSourceID
	}
	if len(n.Provenance) == 0 {
		return ErrMissingProvenance
	}
	return nil
}
