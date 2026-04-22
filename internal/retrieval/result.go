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

// Stage describes coarse-to-fine retrieval phases.
type Stage string

const (
	StageCoarseRecall Stage = "coarse-recall"
	StageGroupExpand  Stage = "group-expand"
	StageFineRank     Stage = "fine-rank"
)

var (
	ErrMissingBackreference = errors.New("retrieval result requires canonical record id or source id")
	ErrSummaryMustBeDerived = errors.New("summary hits must be labeled as summary-hit")
	ErrMissingGroupID       = errors.New("group candidate requires group id")
	ErrMissingStage         = errors.New("retrieval candidate requires stage")
)

// GroupCandidate is a derived retrieval grouping unit used during coarse-to-fine search.
type GroupCandidate struct {
	GroupID   string
	Label     string
	Stage     Stage
	Score     float64
	MemberIDs []string
}

// Result is a validated service-facing retrieval result shape.
type Result struct {
	Kind             ResultKind
	CanonicalRecordID string
	SourceID         string
	GroupID          string
	Summary          string
	Score            float64
	Stage            Stage
}

// ValidateCandidate enforces minimum grouping candidate structure.
func (c GroupCandidate) ValidateCandidate() error {
	if c.GroupID == "" {
		return ErrMissingGroupID
	}
	if c.Stage == "" {
		return ErrMissingStage
	}
	return nil
}

// Validate enforces the current retrieval contract floor.
func (r Result) Validate() error {
	if r.CanonicalRecordID == "" && r.SourceID == "" {
		return ErrMissingBackreference
	}
	if r.Stage == "" {
		return ErrMissingStage
	}
	if r.Summary != "" && r.Kind != SummaryHit {
		return ErrSummaryMustBeDerived
	}
	return nil
}
