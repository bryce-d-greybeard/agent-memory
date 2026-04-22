# Target Tree

This document defines the intended steady-state directory layout for the rewritten repository.
It is the tree the rewrite is trying to reach, not a description of whatever legacy code happens to exist today.

## Steady-State Tree

```text
agent-memory/
├── cmd/
│   ├── agent-memoryd/
│   └── agent-memoryctl/
├── docs/
│   ├── architecture/
│   ├── contracts/
│   ├── adrs/
│   └── migration/
├── internal/
│   ├── api/
│   ├── canonical/
│   ├── derived/
│   ├── provider/
│   ├── retrieval/
│   ├── service/
│   └── testkit/
├── plugins/
│   └── memory/
├── tests/
│   ├── contract/
│   ├── failure/
│   ├── integration/
│   └── regression/
├── references/
└── scripts/
```

## Directory Intent

### `cmd/`
Only thin entrypoints.
No business logic should accumulate here.

### `docs/`
Canonical written design, contracts, ADRs, and migration notes.

### `internal/api/`
Service-facing request/response and boundary types.

### `internal/canonical/`
Canonical note schemas, provenance enforcement, contradiction and supersession handling.

### `internal/derived/`
Non-canonical artifacts such as summaries, embeddings, chunk artifacts, and planner outputs.

### `internal/provider/`
Provider contract implementation at the memory-service layer.

### `internal/retrieval/`
Groups, entities, chunks, ranking, and planner-stage retrieval logic.

### `internal/service/`
Top-level orchestration of memory-service behavior.

### `internal/testkit/`
Shared support for contract, failure, regression, and integration tests.

### `plugins/memory/`
Memory plugins that target the memory-service contract above the kernel.

### `tests/`
Proof, not decoration.

## Exclusions

The following are not target responsibilities of this repository:
- kernel supervision ownership
- low-level plugin executable ABI ownership
- restart manager ownership
- heartbeat substrate ownership
- kernel auth handshake ownership

If those remain central here, the rewrite failed.
