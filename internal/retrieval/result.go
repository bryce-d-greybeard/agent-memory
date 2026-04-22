package retrieval

import "errors"

// ResultKind classifies retrieval output without lying about truth level.
type ResultKind string

const (
	CanonicalHit ResultKind = "canonical-hit"
	DerivedHit   ResultKind = "derived-hit"
	SummaryHit   ResultKind = "summary-hit"
	PlannerHit   ResultKind = "planner-followup"
)

var (
	ErrMissingBackreference = errors.New("retrieval result requires canonical note id or source id")
	ErrSummaryMustBeDerived = errors.New("summary hits must be labeled as summary-hit")
)

// Result is a placeholder retrieval result shape.
type Result struct {
	Kind            ResultKind
	CanonicalNoteID string
	SourceID        string
	Summary         string
	Score           float64
}

// Validate enforces the current retrieval contract floor.
func (r Result) Validate() error {
	if r.CanonicalNoteID == "" && r.SourceID == "" {
		return ErrMissingBackreference
	}
	if r.Summary != "" && r.Kind != SummaryHit {
		return ErrSummaryMustBeDerived
	}
	return nil
}
