package contract

import (
	"testing"

	"agent-memory/internal/retrieval"
)

func TestArtifactSegmentationBuildsDeterministicSegments(t *testing.T) {
	view := retrieval.ArtifactView{
		ID:         "view-1",
		ArtifactID: "art-1",
		RecordID:   "rec-1",
		Kind:       retrieval.ArtifactViewOCR,
		Content:    "one two three four five six seven eight nine ten eleven twelve",
	}
	segments, err := retrieval.BuildArtifactSegments(view, retrieval.SegmenterConfig{TargetTokens: 5, OverlapTokens: 2})
	if err != nil {
		t.Fatalf("expected artifact segments, got %v", err)
	}
	if len(segments) != 4 {
		t.Fatalf("expected 4 segments, got %d", len(segments))
	}
	if segments[0].Content != "one two three four five" {
		t.Fatalf("unexpected first segment %q", segments[0].Content)
	}
	if segments[1].TokenStart != 3 || segments[1].Content != "four five six seven eight" {
		t.Fatalf("unexpected overlapping segment %#v", segments[1])
	}
}

func TestArtifactSegmentationRejectsEmptyContent(t *testing.T) {
	_, err := retrieval.BuildArtifactSegments(retrieval.ArtifactView{ID: "view-1", ArtifactID: "art-1", RecordID: "rec-1", Kind: retrieval.ArtifactViewOCR}, retrieval.SegmenterConfig{TargetTokens: 5})
	if err == nil {
		t.Fatal("expected artifact segmentation error")
	}
}
