package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
)

func TestArtifactContractAcceptsCanonicalImageMetadata(t *testing.T) {
	artifact := canonical.Artifact{
		ID:          "art-1",
		RecordID:    "rec-1",
		MediaType:   "image/png",
		StorageRef:  "s3://bucket/object.png",
		ContentHash: "sha256:abc",
		Width:       1024,
		Height:      768,
		SizeBytes:   123456,
		SourceName:  "whiteboard.png",
	}
	if err := artifact.Validate(); err != nil {
		t.Fatalf("expected valid artifact, got %v", err)
	}
}

func TestArtifactContractRejectsMissingCanonicalFields(t *testing.T) {
	artifact := canonical.Artifact{}
	if !errors.Is(artifact.Validate(), canonical.ErrMissingArtifactID) {
		t.Fatalf("expected missing artifact id error, got %v", artifact.Validate())
	}

	artifact.ID = "art-1"
	if !errors.Is(artifact.Validate(), canonical.ErrMissingArtifactRecordID) {
		t.Fatalf("expected missing record id error, got %v", artifact.Validate())
	}

	artifact.RecordID = "rec-1"
	if !errors.Is(artifact.Validate(), canonical.ErrMissingArtifactMediaType) {
		t.Fatalf("expected missing media type error, got %v", artifact.Validate())
	}

	artifact.MediaType = "image/png"
	if !errors.Is(artifact.Validate(), canonical.ErrMissingArtifactStorageRef) {
		t.Fatalf("expected missing storage ref error, got %v", artifact.Validate())
	}

	artifact.StorageRef = "file:///tmp/object.png"
	if !errors.Is(artifact.Validate(), canonical.ErrMissingArtifactHash) {
		t.Fatalf("expected missing content hash error, got %v", artifact.Validate())
	}
}
