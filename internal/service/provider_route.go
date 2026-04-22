package service

import "agent-memory/internal/provider"

// ResolveProviderRoute resolves a provider name through the service-layer router.
func ResolveProviderRoute(router provider.Router, providerName string) (string, error) {
	return router.Resolve(providerName)
}
