package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/retrieval"
)

func TestRetrievalContractRequiresCanonicalBackreferenceOrSource(t *testing.T) {
	result := retrieval.Result{Kind: retrieval.CanonicalHit}

	err := result.Validate()
	if !errors.Is(err, retrieval.ErrMissingBackreference) {
		t.Fatalf("expected missing backreference error, got %v", err)
	}
}

func TestRetrievalContractLabelsSummaryHitsAsDerived(t *testing.T) {
	result := retrieval.Result{
		Kind:     retrieval.CanonicalHit,
		SourceID: "s1",
		Summary:  "derived summary",
	}

	err := result.Validate()
	if !errors.Is(err, retrieval.ErrSummaryMustBeDerived) {
		t.Fatalf("expected summary classification error, got %v", err)
	}
}
