package testkit

import (
	"agent-memory/internal/api"
	"agent-memory/internal/provider"
)

// CanonicalWriteRequest returns a minimal valid canonical write request for service tests.
func CanonicalWriteRequest() api.WriteCanonicalRecordRequest {
	return api.WriteCanonicalRecordRequest{
		SourceID:   "s1",
		SourceType: "chat",
		Content:    "fact",
		Provenance: ProvenanceFixture(),
	}
}

// ProviderRouter returns a router with one local-memory provider route.
func ProviderRouter() provider.Router {
	return provider.NewRouter(map[string]string{
		"local-memory": "plugin://local-memory",
	})
}

// ProviderRegistry returns a registry with the supplied recorder bound to the local-memory route.
func ProviderRegistry(recorder *provider.Recorder) provider.Registry {
	return provider.NewRegistry(map[string]provider.Writer{
		"plugin://local-memory": recorder,
	})
}
