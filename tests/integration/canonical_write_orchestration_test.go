package integration

import (
	"errors"
	"testing"

	"agent-memory/internal/canonical"
	"agent-memory/internal/provider"
	"agent-memory/internal/service"
	"agent-memory/internal/testkit"
)

func TestCanonicalWriteOrchestrationRejectsInvalidRequestBeforeProvider(t *testing.T) {
	recorder := &provider.Recorder{}
	invalid := testkit.CanonicalWriteRequest()
	invalid.Provenance = nil

	_, err := service.WriteCanonicalRecord(recorder, invalid)
	if !errors.Is(err, canonical.ErrMissingProvenance) {
		t.Fatalf("expected missing provenance error, got %v", err)
	}
	if len(recorder.Requests) != 0 {
		t.Fatalf("expected no provider writes, got %d", len(recorder.Requests))
	}
}

func TestCanonicalWriteOrchestrationSendsCanonicalProviderWrite(t *testing.T) {
	recorder := &provider.Recorder{}

	response, err := service.WriteCanonicalRecord(recorder, testkit.CanonicalWriteRequest())
	if err != nil {
		t.Fatalf("expected successful canonical write, got %v", err)
	}
	if !response.Accepted {
		t.Fatalf("expected accepted response, got %#v", response)
	}
	if len(recorder.Requests) != 1 {
		t.Fatalf("expected one provider write, got %d", len(recorder.Requests))
	}
	if recorder.Requests[0].Kind != provider.ArtifactCanonical {
		t.Fatalf("expected canonical artifact write, got %#v", recorder.Requests[0])
	}
}
