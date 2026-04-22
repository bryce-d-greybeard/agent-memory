package contract

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"agent-memory/internal/store"
)

func TestSQLSchemaFoundationRequiresInitialMigration(t *testing.T) {
	err := (store.MigrationSet{}).Validate()
	if !errors.Is(err, store.ErrMissingInitialMigration) {
		t.Fatalf("expected missing initial migration error, got %v", err)
	}
}

func TestSQLSchemaFoundationAcceptsInitialMigrationSet(t *testing.T) {
	migrations := store.MigrationSet{Files: []string{"0001_initial_schema.sql"}}
	if err := migrations.Validate(); err != nil {
		t.Fatalf("expected valid migration set, got %v", err)
	}
}

func TestSQLSchemaFoundationDefinesCanonicalAndDerivedTables(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	path := filepath.Join(repoRoot, "internal", "store", "migrations", "0001_initial_schema.sql")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected migration file, got %v", err)
	}
	sql := string(data)
	for _, table := range []string{
		"canonical_records",
		"derived_segments",
		"retrieval_groups",
		"group_memberships",
		"group_bridges",
	} {
		if !strings.Contains(sql, "CREATE TABLE "+table) {
			t.Fatalf("expected table %s in migration", table)
		}
	}
}
