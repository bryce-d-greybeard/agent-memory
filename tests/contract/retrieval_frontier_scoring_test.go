package contract

import (
	"errors"
	"math"
	"testing"

	"agent-memory/internal/retrieval"
)

func TestRetrievalFrontierScoringRequiresCandidateID(t *testing.T) {
	err := (retrieval.FrontierEntry{Stage: retrieval.StageGroupExpand}).Validate()
	if !errors.Is(err, retrieval.ErrMissingFrontierCandidate) {
		t.Fatalf("expected missing frontier candidate error, got %v", err)
	}
}

func TestRetrievalFrontierScoringComputesExplicitHeuristicSum(t *testing.T) {
	entry := retrieval.FrontierEntry{
		CandidateID:     "group-1",
		Stage:           retrieval.StageGroupExpand,
		VectorScore:     0.4,
		StructuralScore: 0.3,
		RecencyScore:    0.2,
	}

	total := retrieval.ComputeTotalScore(entry)
	if math.Abs(total-0.9) > 1e-9 {
		t.Fatalf("expected heuristic sum near 0.9, got %v", total)
	}
}
