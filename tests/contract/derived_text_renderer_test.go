package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
	"agent-memory/internal/testkit"
)

func TestDerivedTextRendererBuildsDeterministicEmbeddingInput(t *testing.T) {
	record := canonical.Record{
		ID:         "rec-1",
		Kind:       canonical.RecordDecision,
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "full canonical body",
		Provenance: testkit.CanonicalProvenance(),
	}
	segment := retrieval.Segment{
		ID:         "seg-1",
		RecordID:   "rec-1",
		Ordinal:    0,
		TokenStart: 0,
		TokenEnd:   256,
		Content:    "ship the narrower design",
	}

	rendered, err := retrieval.RenderDerivedText(record, segment)
	if err != nil {
		t.Fatalf("expected rendered text, got %v", err)
	}

	expected := "kind:decision\nsource_type:chat\nsegment_scope:derived\nship the narrower design"
	if rendered.Body != expected {
		t.Fatalf("unexpected rendered body %q", rendered.Body)
	}
}

func TestDerivedTextRendererRejectsMissingRecord(t *testing.T) {
	_, err := retrieval.RenderDerivedText(canonical.Record{}, retrieval.Segment{
		ID:         "seg-1",
		RecordID:   "rec-1",
		Ordinal:    0,
		TokenStart: 0,
		TokenEnd:   1,
		Content:    "x",
	})
	if !errors.Is(err, retrieval.ErrMissingRenderRecord) {
		t.Fatalf("expected missing record error, got %v", err)
	}
}

func TestDerivedTextRendererRejectsInvalidSegment(t *testing.T) {
	record := canonical.Record{
		ID:         "rec-1",
		Kind:       canonical.RecordDecision,
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "full canonical body",
		Provenance: testkit.CanonicalProvenance(),
	}
	_, err := retrieval.RenderDerivedText(record, retrieval.Segment{ID: "seg-1"})
	if !errors.Is(err, retrieval.ErrMissingRenderSegment) {
		t.Fatalf("expected missing segment error, got %v", err)
	}
}
