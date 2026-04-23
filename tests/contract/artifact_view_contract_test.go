package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/retrieval"
)

func TestArtifactViewContractAcceptsDerivedImageInterpretation(t *testing.T) {
	view := retrieval.ArtifactView{
		ID:          "view-1",
		ArtifactID:  "art-1",
		RecordID:    "rec-1",
		Kind:        retrieval.ArtifactViewCaption,
		Content:     "whiteboard diagram describing retrieval frontier scoring",
		SourceModel: "gpt-4.1-mini-vision",
	}
	if err := view.Validate(); err != nil {
		t.Fatalf("expected valid artifact view, got %v", err)
	}
}

func TestArtifactViewContractRejectsMissingCanonicalBackreferences(t *testing.T) {
	view := retrieval.ArtifactView{}
	if !errors.Is(view.Validate(), retrieval.ErrMissingArtifactViewID) {
		t.Fatalf("expected missing id error, got %v", view.Validate())
	}

	view.ID = "view-1"
	if !errors.Is(view.Validate(), retrieval.ErrMissingArtifactViewArtifactID) {
		t.Fatalf("expected missing artifact id error, got %v", view.Validate())
	}

	view.ArtifactID = "art-1"
	if !errors.Is(view.Validate(), retrieval.ErrMissingArtifactViewRecordID) {
		t.Fatalf("expected missing record id error, got %v", view.Validate())
	}

	view.RecordID = "rec-1"
	if !errors.Is(view.Validate(), retrieval.ErrMissingArtifactViewKind) {
		t.Fatalf("expected missing kind error, got %v", view.Validate())
	}

	view.Kind = retrieval.ArtifactViewOCR
	if !errors.Is(view.Validate(), retrieval.ErrMissingArtifactViewContent) {
		t.Fatalf("expected missing content error, got %v", view.Validate())
	}
}
