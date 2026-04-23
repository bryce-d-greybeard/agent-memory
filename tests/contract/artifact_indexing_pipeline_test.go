package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
	"agent-memory/internal/testkit"
)

func TestArtifactIndexingPipelineBuildsDeterministicVectorRow(t *testing.T) {
	record := canonical.Record{
		ID:         "rec-1",
		Kind:       canonical.RecordArtifact,
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "image attachment",
		Provenance: testkit.CanonicalProvenance(),
	}
	artifact := canonical.Artifact{
		ID:          "art-1",
		RecordID:    "rec-1",
		MediaType:   "image/png",
		StorageRef:  "s3://bucket/object.png",
		ContentHash: "sha256:image",
	}
	view := retrieval.ArtifactView{
		ID:         "view-1",
		ArtifactID: "art-1",
		RecordID:   "rec-1",
		Kind:       retrieval.ArtifactViewCaption,
		Content:    "whiteboard diagram describing retrieval frontier scoring",
	}
	cfg := retrieval.IndexingConfig{
		EmbeddingModel:    "text-embedding-3-large",
		EmbeddingProvider: "openai",
		EmbeddingVersion:  "2026-04-22",
		VectorDimension:   3072,
		IndexedAt:         "2026-04-22T19:23:00Z",
	}

	row, err := retrieval.BuildVectorIndexRowFromArtifactView(record, artifact, view, cfg)
	if err != nil {
		t.Fatalf("expected vector index row, got %v", err)
	}
	if row.EmbeddingID != "emb:view-1:2026-04-22" {
		t.Fatalf("unexpected embedding id %q", row.EmbeddingID)
	}
	if row.RecordID != "rec-1" {
		t.Fatalf("unexpected record id %q", row.RecordID)
	}
	if row.DerivedText != retrieval.RenderArtifactViewText(artifact, view) {
		t.Fatalf("unexpected derived text %q", row.DerivedText)
	}
	if row.ContentHash != retrieval.HashDerivedText(row.DerivedText) {
		t.Fatalf("unexpected content hash %q", row.ContentHash)
	}
}

func TestArtifactIndexingPipelineRejectsRecordMismatch(t *testing.T) {
	record := canonical.Record{ID: "rec-1", Kind: canonical.RecordArtifact, SourceID: "s1", SourceType: "chat", Content: "image", Provenance: testkit.CanonicalProvenance()}
	artifact := canonical.Artifact{ID: "art-1", RecordID: "rec-2", MediaType: "image/png", StorageRef: "file:///tmp/x.png", ContentHash: "sha256:x"}
	view := retrieval.ArtifactView{ID: "view-1", ArtifactID: "art-1", RecordID: "rec-1", Kind: retrieval.ArtifactViewCaption, Content: "caption"}
	cfg := retrieval.IndexingConfig{EmbeddingModel: "text-embedding-3-large", EmbeddingProvider: "openai", EmbeddingVersion: "2026-04-22", VectorDimension: 3072}

	_, err := retrieval.BuildVectorIndexRowFromArtifactView(record, artifact, view, cfg)
	if !errors.Is(err, retrieval.ErrArtifactViewRecordMismatch) {
		t.Fatalf("expected record mismatch error, got %v", err)
	}
}

func TestArtifactIndexingPipelineRejectsArtifactMismatch(t *testing.T) {
	record := canonical.Record{ID: "rec-1", Kind: canonical.RecordArtifact, SourceID: "s1", SourceType: "chat", Content: "image", Provenance: testkit.CanonicalProvenance()}
	artifact := canonical.Artifact{ID: "art-1", RecordID: "rec-1", MediaType: "image/png", StorageRef: "file:///tmp/x.png", ContentHash: "sha256:x"}
	view := retrieval.ArtifactView{ID: "view-1", ArtifactID: "art-2", RecordID: "rec-1", Kind: retrieval.ArtifactViewCaption, Content: "caption"}
	cfg := retrieval.IndexingConfig{EmbeddingModel: "text-embedding-3-large", EmbeddingProvider: "openai", EmbeddingVersion: "2026-04-22", VectorDimension: 3072}

	_, err := retrieval.BuildVectorIndexRowFromArtifactView(record, artifact, view, cfg)
	if !errors.Is(err, retrieval.ErrArtifactViewArtifactMismatch) {
		t.Fatalf("expected artifact mismatch error, got %v", err)
	}
}
