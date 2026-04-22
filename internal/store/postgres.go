package store

import "errors"

var ErrMissingDSN = errors.New("embedded postgres store requires dsn")

// Config describes the embedded Postgres foundation for canonical and derived storage.
type Config struct {
	DSN            string
	Schema         string
	MigrationsPath string
}

func (c Config) Validate() error {
	if c.DSN == "" {
		return ErrMissingDSN
	}
	return nil
}
