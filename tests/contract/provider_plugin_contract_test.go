package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/provider"
)

func TestProviderContractRejectsCanonicalWriteWithoutProvenance(t *testing.T) {
	err := provider.ValidateWriteRequest(provider.WriteRequest{
		Kind:    provider.ArtifactCanonical,
		Content: "fact",
	})

	if !errors.Is(err, provider.ErrCanonicalNeedsProvenance) {
		t.Fatalf("expected provenance error, got %v", err)
	}
}

func TestProviderContractDoesNotTreatVectorLocatorAsTruth(t *testing.T) {
	err := provider.ValidateWriteRequest(provider.WriteRequest{
		Kind:       provider.ArtifactVector,
		Content:    "embedding-ref",
		Provenance: map[string]string{"source": "test"},
	})

	if !errors.Is(err, provider.ErrVectorNotTruth) {
		t.Fatalf("expected vector-not-truth error, got %v", err)
	}
}

func TestProviderContractRequiresRecordIDForAcceptedWrite(t *testing.T) {
	err := provider.ValidateWriteResponse(provider.WriteResponse{Accepted: true})
	if !errors.Is(err, provider.ErrMissingProviderRecordID) {
		t.Fatalf("expected missing record id error, got %v", err)
	}
}
