package retrieval

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"agent-memory/internal/canonical"
)

var (
	ErrMissingIndexingModel    = errors.New("indexing requires embedding model")
	ErrMissingIndexingVersion  = errors.New("indexing requires embedding version")
	ErrMissingIndexingProvider = errors.New("indexing requires embedding provider")
)

// IndexingConfig describes the deterministic metadata needed to derive a vector index row.
type IndexingConfig struct {
	EmbeddingModel    string
	EmbeddingProvider string
	EmbeddingVersion  string
	VectorDimension   int
	IndexedAt         string
}

func (c IndexingConfig) Validate() error {
	if c.EmbeddingModel == "" {
		return ErrMissingIndexingModel
	}
	if c.EmbeddingProvider == "" {
		return ErrMissingIndexingProvider
	}
	if c.EmbeddingVersion == "" {
		return ErrMissingIndexingVersion
	}
	if c.VectorDimension <= 0 {
		return ErrInvalidVectorDimension
	}
	return nil
}

func BuildVectorIndexRow(record canonical.Record, segment Segment, cfg IndexingConfig) (VectorIndexRow, error) {
	if err := cfg.Validate(); err != nil {
		return VectorIndexRow{}, err
	}
	rendered, err := RenderDerivedText(record, segment)
	if err != nil {
		return VectorIndexRow{}, err
	}
	return VectorIndexRow{
		EmbeddingID:       "emb:" + segment.ID + ":" + cfg.EmbeddingVersion,
		SegmentID:         segment.ID,
		RecordID:          segment.RecordID,
		EmbeddingModel:    cfg.EmbeddingModel,
		EmbeddingProvider: cfg.EmbeddingProvider,
		EmbeddingVersion:  cfg.EmbeddingVersion,
		VectorDimension:   cfg.VectorDimension,
		ContentHash:       HashDerivedText(rendered.Body),
		DerivedText:       rendered.Body,
		IndexedAt:         cfg.IndexedAt,
	}, nil
}

func HashDerivedText(body string) string {
	sum := sha256.Sum256([]byte(body))
	return "sha256:" + hex.EncodeToString(sum[:])
}
