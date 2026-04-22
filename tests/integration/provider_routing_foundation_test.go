package integration

import (
	"errors"
	"testing"

	"agent-memory/internal/provider"
	"agent-memory/internal/service"
)

func TestProviderRoutingFoundationResolvesConfiguredProvider(t *testing.T) {
	router := provider.NewRouter(map[string]string{
		"local-memory": "plugin://local-memory",
	})

	target, err := service.ResolveProviderRoute(router, "local-memory")
	if err != nil {
		t.Fatalf("expected configured provider to resolve, got %v", err)
	}
	if target != "plugin://local-memory" {
		t.Fatalf("unexpected route target %q", target)
	}
}

func TestProviderRoutingFoundationRejectsUnknownProvider(t *testing.T) {
	router := provider.NewRouter(map[string]string{
		"local-memory": "plugin://local-memory",
	})

	_, err := service.ResolveProviderRoute(router, "missing")
	if !errors.Is(err, provider.ErrUnknownProvider) {
		t.Fatalf("expected unknown provider error, got %v", err)
	}
}
