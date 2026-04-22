package service

import (
	"agent-memory/internal/api"
	"agent-memory/internal/provider"
)

// WriteCanonicalNoteToProvider resolves a provider route and executes a canonical write through the registered provider writer.
func WriteCanonicalNoteToProvider(router provider.Router, registry provider.Registry, providerName string, req api.WriteCanonicalNoteRequest) (api.WriteCanonicalNoteResponse, error) {
	target, err := ResolveProviderRoute(router, providerName)
	if err != nil {
		return api.WriteCanonicalNoteResponse{}, err
	}

	writer, err := registry.ResolveWriter(target)
	if err != nil {
		return api.WriteCanonicalNoteResponse{}, err
	}

	return WriteCanonicalNote(writer, req)
}
