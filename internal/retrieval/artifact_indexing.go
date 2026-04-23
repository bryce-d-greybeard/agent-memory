package retrieval

import (
	"errors"
	"fmt"

	"agent-memory/internal/canonical"
)

var (
	ErrArtifactViewRecordMismatch   = errors.New("artifact view record id must match canonical record")
	ErrArtifactViewArtifactMismatch = errors.New("artifact view artifact id must match canonical artifact")
)

// BuildVectorIndexRowFromArtifactView turns a derived artifact view into a vector index row.
func BuildVectorIndexRowFromArtifactView(record canonical.Record, artifact canonical.Artifact, view ArtifactView, cfg IndexingConfig) (VectorIndexRow, error) {
	if err := record.Validate(); err != nil {
		return VectorIndexRow{}, err
	}
	if err := artifact.Validate(); err != nil {
		return VectorIndexRow{}, err
	}
	if err := view.Validate(); err != nil {
		return VectorIndexRow{}, err
	}
	if artifact.RecordID != record.ID || view.RecordID != record.ID {
		return VectorIndexRow{}, ErrArtifactViewRecordMismatch
	}
	if view.ArtifactID != artifact.ID {
		return VectorIndexRow{}, ErrArtifactViewArtifactMismatch
	}
	if err := cfg.Validate(); err != nil {
		return VectorIndexRow{}, err
	}

	derivedText := RenderArtifactViewText(artifact, view)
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

func RenderArtifactViewText(artifact canonical.Artifact, view ArtifactView) string {
	return fmt.Sprintf("artifact_media_type:%s\nartifact_view_kind:%s\nartifact_scope:derived\n%s", artifact.MediaType, view.Kind, view.Content)
}
