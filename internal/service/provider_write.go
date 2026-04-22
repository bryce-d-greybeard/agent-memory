package service

import (
	"agent-memory/internal/api"
	"agent-memory/internal/provider"
)

// WriteCanonicalRecordToProvider resolves a provider route and executes a canonical write through the registered provider writer.
func WriteCanonicalRecordToProvider(router provider.Router, registry provider.Registry, providerName string, req api.WriteCanonicalRecordRequest) (api.WriteCanonicalRecordResponse, error) {
	target, err := ResolveProviderRoute(router, providerName)
	if err != nil {
		return api.WriteCanonicalRecordResponse{}, err
	}

	writer, err := registry.ResolveWriter(target)
	if err != nil {
		return api.WriteCanonicalRecordResponse{}, err
	}

	return WriteCanonicalRecord(writer, req)
}
