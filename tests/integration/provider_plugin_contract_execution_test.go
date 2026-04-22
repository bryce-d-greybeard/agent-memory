package integration

import (
	"errors"
	"testing"

	"agent-memory/internal/provider"
	"agent-memory/internal/service"
	"agent-memory/internal/testkit"
)

type badWriter struct{}

func (badWriter) Write(req provider.WriteRequest) (provider.WriteResponse, error) {
	return provider.WriteResponse{Accepted: true}, nil
}

func TestProviderPluginExecutionRejectsUnregisteredResolvedTarget(t *testing.T) {
	router := testkit.ProviderRouter()
	registry := provider.NewRegistry(nil)

	_, err := service.WriteCanonicalRecordToProvider(router, registry, "local-memory", testkit.CanonicalWriteRequest())
	if !errors.Is(err, provider.ErrProviderNotRegistered) {
		t.Fatalf("expected provider not registered error, got %v", err)
	}
}

func TestProviderPluginExecutionRejectsDishonestAcceptedResponse(t *testing.T) {
	router := testkit.ProviderRouter()
	registry := provider.NewRegistry(map[string]provider.Writer{
		"plugin://local-memory": badWriter{},
	})

	_, err := service.WriteCanonicalRecordToProvider(router, registry, "local-memory", testkit.CanonicalWriteRequest())
	if !errors.Is(err, provider.ErrMissingProviderRecordID) {
		t.Fatalf("expected missing record id error, got %v", err)
	}
}

func TestProviderPluginExecutionRoutesAndWritesCanonicalRecord(t *testing.T) {
	recorder := &provider.Recorder{}
	router := testkit.ProviderRouter()
	registry := testkit.ProviderRegistry(recorder)

	response, err := service.WriteCanonicalRecordToProvider(router, registry, "local-memory", testkit.CanonicalWriteRequest())
	if err != nil {
		t.Fatalf("expected provider write success, got %v", err)
	}
	if !response.Accepted {
		t.Fatalf("expected accepted response, got %#v", response)
	}
	if len(recorder.Requests) != 1 {
		t.Fatalf("expected one provider write, got %d", len(recorder.Requests))
	}
	if recorder.Requests[0].Kind != provider.ArtifactCanonical {
		t.Fatalf("expected canonical write request, got %#v", recorder.Requests[0])
	}
	if recorder.Requests[0].SourceID != "s1" || recorder.Requests[0].SourceType != "chat" {
		t.Fatalf("expected source metadata to survive provider boundary, got %#v", recorder.Requests[0])
	}
}
