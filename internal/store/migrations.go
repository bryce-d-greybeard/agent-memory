package store

import "errors"

var ErrMissingInitialMigration = errors.New("store requires initial schema migration")

// MigrationSet describes the migration files required to bootstrap embedded Postgres.
type MigrationSet struct {
	Files []string
}

func (m MigrationSet) Validate() error {
	for _, name := range m.Files {
		if name == "0001_initial_schema.sql" {
			return nil
		}
	}
	return ErrMissingInitialMigration
}
