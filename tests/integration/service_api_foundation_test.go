package integration

import (
	"errors"
	"testing"

	"agent-memory/internal/api"
	"agent-memory/internal/canonical"
	"agent-memory/internal/service"
	"agent-memory/internal/testkit"
)

func TestServiceAPIFoundationRejectsCanonicalWriteWithoutProvenance(t *testing.T) {
	req := api.WriteCanonicalRecordRequest{
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "fact",
	}

	err := service.ValidateCanonicalWriteRequest(req)
	if !errors.Is(err, canonical.ErrMissingProvenance) {
		t.Fatalf("expected missing provenance error, got %v", err)
	}
}

func TestServiceAPIFoundationAcceptsValidCanonicalWrite(t *testing.T) {
	req := api.WriteCanonicalRecordRequest{
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "fact",
		Provenance: testkit.ProvenanceFixture(),
	}

	if err := service.ValidateCanonicalWriteRequest(req); err != nil {
		t.Fatalf("expected valid request, got %v", err)
	}
}
