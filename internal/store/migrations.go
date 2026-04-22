package store

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrMissingInitialMigration = errors.New("store requires initial schema migration")

// MigrationSet describes the migration files required to bootstrap embedded Postgres.
type MigrationSet struct {
	Files []string
}

func (m MigrationSet) Validate() error {
	for _, name := range m.Files {
		if filepath.Base(name) == "0001_initial_schema.sql" {
			return nil
		}
	}
	return ErrMissingInitialMigration
}

func DefaultMigrationSet() MigrationSet {
	return MigrationSet{Files: []string{filepath.Join("internal", "store", "migrations", "0001_initial_schema.sql")}}
}

func LoadMigration(name string) (string, error) {
	path, err := resolvePath(name)
	if err != nil {
		return "", err
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func ApplyMigrations(exec Executor, migrations MigrationSet) error {
	if err := migrations.Validate(); err != nil {
		return err
	}
	for _, name := range migrations.Files {
		body, err := LoadMigration(name)
		if err != nil {
			return err
		}
		if err := exec.Exec(ExecCommand{SQL: body}); err != nil {
			return err
		}
	}
	return nil
}

func resolvePath(name string) (string, error) {
	candidates := []string{
		name,
		filepath.Join(".", name),
		filepath.Join("..", name),
		filepath.Join("..", "..", name),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", os.ErrNotExist
}
