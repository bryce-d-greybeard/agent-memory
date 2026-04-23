package retrieval

import (
	"errors"

	"agent-memory/internal/canonical"
)

var (
	ErrMissingArtifactViewID         = errors.New("artifact view requires id")
	ErrMissingArtifactViewArtifactID = errors.New("artifact view requires artifact id")
	ErrMissingArtifactViewRecordID   = errors.New("artifact view requires record id")
	ErrMissingArtifactViewKind       = errors.New("artifact view requires kind")
	ErrMissingArtifactViewContent    = errors.New("artifact view requires content")
)

type ArtifactViewKind string

const (
	ArtifactViewOCR        ArtifactViewKind = "ocr"
	ArtifactViewCaption    ArtifactViewKind = "caption"
	ArtifactViewTranscript ArtifactViewKind = "transcript"
	ArtifactViewVisionTags ArtifactViewKind = "vision-tags"
)

// ArtifactView is a derived retrieval-facing interpretation of a canonical artifact.
type ArtifactView struct {
	ID          string
	ArtifactID  string
	RecordID    canonical.RecordID
	Kind        ArtifactViewKind
	Content     string
	SourceModel string
}

func (v ArtifactView) Validate() error {
	if v.ID == "" {
		return ErrMissingArtifactViewID
	}
	if v.ArtifactID == "" {
		return ErrMissingArtifactViewArtifactID
	}
	if v.RecordID == "" {
		return ErrMissingArtifactViewRecordID
	}
	if v.Kind == "" {
		return ErrMissingArtifactViewKind
	}
	if v.Content == "" {
		return ErrMissingArtifactViewContent
	}
	return nil
}
