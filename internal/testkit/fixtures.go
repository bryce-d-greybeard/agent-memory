package testkit

// ProvenanceFixture returns a minimal provenance map for contract tests.
func ProvenanceFixture() map[string]string {
	return map[string]string{
		"source": "fixture",
		"trace":  "contract-test",
	}
}
