package testkit

import "agent-memory/internal/canonical"

// ProvenanceFixture returns minimal provenance details for contract tests.
func ProvenanceFixture() map[string]string {
	return map[string]string{
		"source": "fixture",
		"trace":  "contract-test",
	}
}

// CanonicalProvenance returns a strongly typed provenance fixture.
func CanonicalProvenance() canonical.Provenance {
	return canonical.Provenance{
		Origin: "fixture",
		Trace:  "contract-test",
	}
}
