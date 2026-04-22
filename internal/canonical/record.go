package canonical

import "errors"

// RecordID is the stable identifier for one canonical record.
type RecordID string

// SourceID identifies the upstream source that produced or justified a record.
type SourceID string

// RecordKind distinguishes canonical record families.
type RecordKind string

const (
	RecordMemoryContext RecordKind = "memory-context"
	RecordAction        RecordKind = "action"
	RecordAfterAction   RecordKind = "after-action"
	RecordPostmortem    RecordKind = "postmortem"
	RecordCorpus        RecordKind = "corpus"
	RecordDecision      RecordKind = "decision"
	RecordObservation   RecordKind = "observation"
	RecordArtifact      RecordKind = "artifact"
)

var (
	ErrMissingProvenance  = errors.New("canonical record requires provenance")
	ErrMissingSourceID    = errors.New("canonical record requires source id")
	ErrMissingContent     = errors.New("canonical record requires content")
	ErrMissingRecordKind  = errors.New("canonical record requires kind")
	ErrInvalidProvenance  = errors.New("canonical record requires trace and origin provenance")
	ErrConflictingLineage = errors.New("canonical record cannot both supersede and contradict the same record")
)

// Provenance captures minimum source-trace information required to justify canonical truth.
type Provenance struct {
	Origin string
	Trace  string
}

// Record represents one lossless canonical memory record.
type Record struct {
	ID          RecordID
	Kind        RecordKind
	SourceID    SourceID
	SourceType  string
	Content     string
	Provenance  Provenance
	CreatedAt   string
	UpdatedAt   string
	Supersedes  []RecordID
	Contradicts []RecordID
	Metadata    map[string]string
}

// Validate enforces minimum canonical record requirements.
func (r Record) Validate() error {
	if r.Kind == "" {
		return ErrMissingRecordKind
	}
	if r.Content == "" {
		return ErrMissingContent
	}
	if r.SourceID == "" {
		return ErrMissingSourceID
	}
	if r.Provenance == (Provenance{}) {
		return ErrMissingProvenance
	}
	if r.Provenance.Origin == "" || r.Provenance.Trace == "" {
		return ErrInvalidProvenance
	}

	contradictions := make(map[RecordID]struct{}, len(r.Contradicts))
	for _, id := range r.Contradicts {
		contradictions[id] = struct{}{}
	}
	for _, id := range r.Supersedes {
		if _, exists := contradictions[id]; exists {
			return ErrConflictingLineage
		}
	}
	return nil
}
