package integration

import (
	"errors"
	"testing"

	"agent-memory/internal/retrieval"
	"agent-memory/internal/service"
)

func TestRetrievalReadPathRejectsUnbackedResult(t *testing.T) {
	_, err := service.BuildRetrievalResponse([]retrieval.Result{{
		Kind:  retrieval.CanonicalHit,
		Stage: retrieval.StageFineRank,
	}})

	if !errors.Is(err, retrieval.ErrMissingBackreference) {
		t.Fatalf("expected missing backreference error, got %v", err)
	}
}

func TestRetrievalReadPathPreservesValidatedResultMetadata(t *testing.T) {
	response, err := service.BuildRetrievalResponse([]retrieval.Result{{
		Kind:              retrieval.SummaryHit,
		CanonicalRecordID: "r1",
		Summary:           "derived summary",
		Score:             0.91,
		Stage:             retrieval.StageFineRank,
	}})
	if err != nil {
		t.Fatalf("expected valid retrieval response, got %v", err)
	}
	if len(response.Hits) != 1 {
		t.Fatalf("expected one retrieval hit, got %d", len(response.Hits))
	}
	hit := response.Hits[0]
	if hit.Kind != "summary-hit" || hit.CanonicalRecordID != "r1" || hit.Summary != "derived summary" {
		t.Fatalf("unexpected retrieval hit %#v", hit)
	}
}

func TestRetrievalReadPathValidatesGroupingCandidates(t *testing.T) {
	err := service.ValidateGroupCandidates([]retrieval.GroupCandidate{{
		GroupID: "group-1",
		Label:   "project alpha",
		Stage:   retrieval.StageCoarseRecall,
		Score:   0.8,
	}})
	if err != nil {
		t.Fatalf("expected valid grouping candidate, got %v", err)
	}
}
