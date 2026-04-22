package integration

import (
	"errors"
	"testing"

	"agent-memory/internal/api"
	"agent-memory/internal/provider"
	"agent-memory/internal/service"
)

func TestProviderPluginExecutionRejectsUnregisteredResolvedTarget(t *testing.T) {
	router := provider.NewRouter(map[string]string{
		"local-memory": "plugin://local-memory",
	})
	registry := provider.NewRegistry(nil)

	_, err := service.WriteCanonicalNoteToProvider(router, registry, "local-memory", api.WriteCanonicalNoteRequest{
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "fact",
		Provenance: map[string]string{"source": "test"},
	})
	if !errors.Is(err, provider.ErrProviderNotRegistered) {
		t.Fatalf("expected provider not registered error, got %v", err)
	}
}

func TestProviderPluginExecutionRoutesAndWritesCanonicalNote(t *testing.T) {
	recorder := &provider.Recorder{}
	router := provider.NewRouter(map[string]string{
		"local-memory": "plugin://local-memory",
	})
	registry := provider.NewRegistry(map[string]provider.Writer{
		"plugin://local-memory": recorder,
	})

	response, err := service.WriteCanonicalNoteToProvider(router, registry, "local-memory", api.WriteCanonicalNoteRequest{
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "fact",
		Provenance: map[string]string{"source": "test"},
	})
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
}
