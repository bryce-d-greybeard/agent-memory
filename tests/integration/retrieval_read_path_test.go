package integration

import (
	"errors"
	"testing"

	"agent-memory/internal/retrieval"
	"agent-memory/internal/service"
)

func TestRetrievalReadPathRejectsUnbackedResult(t *testing.T) {
	_, err := service.BuildRetrievalResponse([]retrieval.Result{{
		Kind: retrieval.CanonicalHit,
	}})

	if !errors.Is(err, retrieval.ErrMissingBackreference) {
		t.Fatalf("expected missing backreference error, got %v", err)
	}
}

func TestRetrievalReadPathPreservesValidatedResultMetadata(t *testing.T) {
	response, err := service.BuildRetrievalResponse([]retrieval.Result{{
		Kind:            retrieval.SummaryHit,
		CanonicalNoteID: "n1",
		Summary:         "derived summary",
		Score:           0.91,
	}})
	if err != nil {
		t.Fatalf("expected valid retrieval response, got %v", err)
	}
	if len(response.Hits) != 1 {
		t.Fatalf("expected one retrieval hit, got %d", len(response.Hits))
	}
	hit := response.Hits[0]
	if hit.Kind != "summary-hit" || hit.CanonicalNoteID != "n1" || hit.Summary != "derived summary" {
		t.Fatalf("unexpected retrieval hit %#v", hit)
	}
}
