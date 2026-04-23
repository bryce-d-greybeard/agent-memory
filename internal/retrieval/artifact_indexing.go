package retrieval

import (
	"errors"
	"fmt"

	"agent-memory/internal/canonical"
)

var ErrArtifactViewRecordMismatch = errors.New("artifact view record id must match canonical record")

// BuildVectorIndexRowFromArtifactView turns a derived artifact view into a vector index row.
func BuildVectorIndexRowFromArtifactView(record canonical.Record, artifact canonical.Artifact, view ArtifactView, cfg IndexingConfig) (VectorIndexRow, error) {
	if err := artifact.Validate(); err != nil {
		return VectorIndexRow{}, err
	}
	if err := view.Validate(); err != nil {
		return VectorIndexRow{}, err
	}
	if view.RecordID != record.ID || artifact.RecordID != record.ID {
		return VectorIndexRow{}, ErrArtifactViewRecordMismatch
	}
	if err := cfg.Validate(); err != nil {
		return VectorIndexRow{}, err
	}

	derivedText := fmt.Sprintf("artifact_media_type:%s\nartifact_view_kind:%s\nartifact_scope:derived\n%s", artifact.MediaType, view.Kind, view.Content)
	row := VectorIndexRow{
		EmbeddingID:       "emb:" + view.ID + ":" + cfg.EmbeddingVersion,
		SegmentID:         view.ID,
		RecordID:          string(record.ID),
		EmbeddingModel:    cfg.EmbeddingModel,
		EmbeddingProvider: cfg.EmbeddingProvider,
		EmbeddingVersion:  cfg.EmbeddingVersion,
		VectorDimension:   cfg.VectorDimension,
		ContentHash:       HashDerivedText(derivedText),
		DerivedText:       derivedText,
		IndexedAt:         cfg.IndexedAt,
	}
	return row, row.Validate()
}
