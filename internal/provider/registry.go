package provider

import "errors"

var ErrProviderNotRegistered = errors.New("provider not registered")

// Writer is the provider-side write capability used by the service layer.
type Writer interface {
	Write(req WriteRequest) (WriteResponse, error)
}

// Registry maps resolved provider targets to provider writers.
type Registry struct {
	writers map[string]Writer
}

// NewRegistry constructs a provider registry.
func NewRegistry(writers map[string]Writer) Registry {
	copyMap := make(map[string]Writer, len(writers))
	for name, writer := range writers {
		copyMap[name] = writer
	}
	return Registry{writers: copyMap}
}

// ResolveWriter returns the registered writer for a resolved target.
func (r Registry) ResolveWriter(target string) (Writer, error) {
	writer, ok := r.writers[target]
	if !ok || writer == nil {
		return nil, ErrProviderNotRegistered
	}
	return writer, nil
}
