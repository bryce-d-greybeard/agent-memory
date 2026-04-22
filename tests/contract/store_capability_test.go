package contract

import (
	"testing"

	"agent-memory/internal/store"
)

func TestStoreConfigDefaultsToNoOptionalCapabilities(t *testing.T) {
	cfg := store.Config{DSN: "postgres://embedded"}
	if cfg.HasCapability(store.CapabilityPgvector) {
		t.Fatal("expected pgvector capability to default false")
	}
}

func TestStoreConfigReportsPgvectorCapabilityWhenEnabled(t *testing.T) {
	cfg := store.Config{
		DSN: "postgres://embedded",
		Capabilities: map[store.Capability]bool{
			store.CapabilityPgvector: true,
		},
	}
	if !cfg.HasCapability(store.CapabilityPgvector) {
		t.Fatal("expected pgvector capability to be true")
	}
}
