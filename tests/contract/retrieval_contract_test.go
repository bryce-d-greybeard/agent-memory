package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/retrieval"
)

func TestRetrievalContractRequiresCanonicalBackreferenceOrSource(t *testing.T) {
	result := retrieval.Result{Kind: retrieval.CanonicalHit, Stage: retrieval.StageFineRank}

	err := result.Validate()
	if !errors.Is(err, retrieval.ErrMissingBackreference) {
		t.Fatalf("expected missing backreference error, got %v", err)
	}
}

func TestRetrievalContractRequiresStage(t *testing.T) {
	result := retrieval.Result{Kind: retrieval.CanonicalHit, SourceID: "s1"}

	err := result.Validate()
	if !errors.Is(err, retrieval.ErrMissingStage) {
		t.Fatalf("expected missing stage error, got %v", err)
	}
}

func TestRetrievalContractLabelsSummaryHitsAsDerived(t *testing.T) {
	result := retrieval.Result{
		Kind:     retrieval.CanonicalHit,
		SourceID: "s1",
		Summary:  "derived summary",
		Stage:    retrieval.StageFineRank,
	}

	err := result.Validate()
	if !errors.Is(err, retrieval.ErrSummaryMustBeDerived) {
		t.Fatalf("expected summary classification error, got %v", err)
	}
}

func TestRetrievalGroupingContractRequiresGroupIDAndStage(t *testing.T) {
	candidate := retrieval.GroupCandidate{Label: "project alpha"}

	err := candidate.ValidateCandidate()
	if !errors.Is(err, retrieval.ErrMissingGroupID) {
		t.Fatalf("expected missing group id error, got %v", err)
	}
}
