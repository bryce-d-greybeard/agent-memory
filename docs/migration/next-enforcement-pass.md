# Next Enforcement Pass

The next serious phase should stop adding only placeholder structure and begin enforcing contracts.

## First Enforcement Targets

1. canonical record provenance requirement
2. provider rejection of canonical writes without provenance
3. retrieval result requirement for canonical backreference or exact source reference
4. explicit classification of summary artifacts as derived

## First Real Failing Tests To Add

### tests/contract/canonical_note_model_test.go
- fail when canonical record provenance is missing
- fail when supersession is silently overwritten instead of represented

### tests/contract/provider_plugin_contract_test.go
- fail when canonical writes are accepted without provenance
- fail when vector locator artifacts are treated as truth

### tests/contract/retrieval_contract_test.go
- fail when results have neither canonical record ID nor source reference
- fail when summary hits are not labeled derived

### tests/failure/provenance_failure_test.go
- fail on canonical write path with missing provenance

## Rule

Do not add more architecture prose before the first round of real failing contract tests lands.
