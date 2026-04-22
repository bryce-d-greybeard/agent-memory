package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/retrieval"
)

func TestVectorIndexRowAcceptsCanonicalMetadataShape(t *testing.T) {
	row := retrieval.VectorIndexRow{
		EmbeddingID:       "emb-1",
		SegmentID:         "seg-1",
		RecordID:          "rec-1",
		EmbeddingModel:    "text-embedding-3-large",
		EmbeddingProvider: "openai",
		EmbeddingVersion:  "2026-04-22",
		VectorDimension:   3072,
		ContentHash:       "sha256:abc",
		DerivedText:       "kind:decision\nsource_type:chat\nsegment_scope:derived\nship the narrower design",
		IndexedAt:         "2026-04-22T18:32:00Z",
	}
	if err := row.Validate(); err != nil {
		t.Fatalf("expected valid vector index row, got %v", err)
	}
}

func TestVectorIndexRowRejectsMissingModelVersionHashOrDimension(t *testing.T) {
	row := retrieval.VectorIndexRow{
		EmbeddingID:     "emb-1",
		SegmentID:       "seg-1",
		RecordID:        "rec-1",
		EmbeddingModel:  "text-embedding-3-large",
		VectorDimension: 3072,
	}
	if !errors.Is(row.Validate(), retrieval.ErrMissingEmbeddingVersion) {
		t.Fatalf("expected missing embedding version error, got %v", row.Validate())
	}

	row.EmbeddingVersion = "2026-04-22"
	if !errors.Is(row.Validate(), retrieval.ErrMissingContentHash) {
		t.Fatalf("expected missing content hash error, got %v", row.Validate())
	}

	row.ContentHash = "sha256:abc"
	row.VectorDimension = 0
	if !errors.Is(row.Validate(), retrieval.ErrInvalidVectorDimension) {
		t.Fatalf("expected invalid dimension error, got %v", row.Validate())
	}
}
