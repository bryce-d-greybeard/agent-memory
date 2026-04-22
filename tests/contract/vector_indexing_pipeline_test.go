package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
	"agent-memory/internal/testkit"
)

func TestVectorIndexingPipelineBuildsDeterministicRow(t *testing.T) {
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
	cfg := retrieval.IndexingConfig{
		EmbeddingModel:    "text-embedding-3-large",
		EmbeddingProvider: "openai",
		EmbeddingVersion:  "2026-04-22",
		VectorDimension:   3072,
		IndexedAt:         "2026-04-22T18:35:00Z",
	}

	row, err := retrieval.BuildVectorIndexRow(record, segment, cfg)
	if err != nil {
		t.Fatalf("expected index row, got %v", err)
	}
	if row.EmbeddingID != "emb:seg-1:2026-04-22" {
		t.Fatalf("unexpected embedding id %q", row.EmbeddingID)
	}
	if row.ContentHash != retrieval.HashDerivedText(row.DerivedText) {
		t.Fatalf("unexpected content hash %q", row.ContentHash)
	}
	if err := row.Validate(); err != nil {
		t.Fatalf("expected valid vector row, got %v", err)
	}
}

func TestVectorIndexingPipelineRejectsMissingConfig(t *testing.T) {
	_, err := retrieval.BuildVectorIndexRow(canonical.Record{}, retrieval.Segment{}, retrieval.IndexingConfig{})
	if !errors.Is(err, retrieval.ErrMissingIndexingModel) {
		t.Fatalf("expected missing indexing model error, got %v", err)
	}
}
