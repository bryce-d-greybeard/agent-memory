package store

import "errors"

var ErrMissingDSN = errors.New("embedded postgres store requires dsn")

// Capability describes optional store/runtime features that may or may not exist in the current embedded bundle.
type Capability string

const (
	CapabilityPgvector Capability = "pgvector"
)

// Config describes the embedded Postgres foundation for canonical and derived storage.
type Config struct {
	DSN            string
	Schema         string
	MigrationsPath string
	Capabilities   map[Capability]bool
}

func (c Config) Validate() error {
	if c.DSN == "" {
		return ErrMissingDSN
	}
	return nil
}

func (c Config) HasCapability(cap Capability) bool {
	if c.Capabilities == nil {
		return false
	}
	return c.Capabilities[cap]
}
