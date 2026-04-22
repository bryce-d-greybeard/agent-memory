package provider

import "errors"

var ErrUnknownProvider = errors.New("unknown provider")

// Router resolves service-level provider names to implementation targets.
type Router struct {
	providers map[string]string
}

// NewRouter constructs a provider router from a name-to-target map.
func NewRouter(providers map[string]string) Router {
	copyMap := make(map[string]string, len(providers))
	for name, target := range providers {
		copyMap[name] = target
	}
	return Router{providers: copyMap}
}

// Resolve returns the configured target for a provider name.
func (r Router) Resolve(name string) (string, error) {
	target, ok := r.providers[name]
	if !ok || target == "" {
		return "", ErrUnknownProvider
	}
	return target, nil
}
