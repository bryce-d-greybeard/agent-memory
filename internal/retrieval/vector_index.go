package retrieval

import "errors"

var (
	ErrMissingEmbeddingID      = errors.New("vector index row requires embedding id")
	ErrMissingEmbeddingSegment = errors.New("vector index row requires segment id")
	ErrMissingEmbeddingRecord  = errors.New("vector index row requires record id")
	ErrMissingEmbeddingModel   = errors.New("vector index row requires embedding model")
	ErrMissingEmbeddingVersion = errors.New("vector index row requires embedding version")
	ErrMissingContentHash      = errors.New("vector index row requires content hash")
	ErrInvalidVectorDimension  = errors.New("vector index row requires positive vector dimension")
)

// VectorIndexRow is the canonical metadata contract for one derived embedding row.
type VectorIndexRow struct {
	EmbeddingID       string
	SegmentID         string
	RecordID          string
	GroupID           string
	EmbeddingModel    string
	EmbeddingProvider string
	EmbeddingVersion  string
	VectorDimension   int
	ContentHash       string
	DerivedText       string
	IndexedAt         string
}

func (r VectorIndexRow) Validate() error {
	if r.EmbeddingID == "" {
		return ErrMissingEmbeddingID
	}
	if r.SegmentID == "" {
		return ErrMissingEmbeddingSegment
	}
	if r.RecordID == "" {
		return ErrMissingEmbeddingRecord
	}
	if r.EmbeddingModel == "" {
		return ErrMissingEmbeddingModel
	}
	if r.EmbeddingVersion == "" {
		return ErrMissingEmbeddingVersion
	}
	if r.ContentHash == "" {
		return ErrMissingContentHash
	}
	if r.VectorDimension <= 0 {
		return ErrInvalidVectorDimension
	}
	return nil
}
