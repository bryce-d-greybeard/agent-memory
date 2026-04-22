# Rewrite Architecture

This rewrite is not just a code rewrite.
It is a branch-structure and directory-structure rewrite intended to make the project mechanically understandable.

## Rewrite Objective

Make the repository layout match the actual problem decomposition:
- kernel substrate concerns stay out of the memory-service tree
- memory-service contracts become explicit
- canonical truth, retrieval, and derived artifacts stop bleeding into each other
- branch promotion mirrors design -> framing -> implementation -> proof -> canon

## Branch Model

Long-lived branches:
- `design-architecture`
- `development`
- `test`
- `main`

Per-feature branches:
- `feature/<name>`

## Branch Responsibilities

### design-architecture
Owns:
- architecture docs
- ADRs
- feature specs
- acceptance criteria
- directory and module layout decisions
- migration sequencing

### feature/<name>
Owns one feature frame only:
- feature spec
- acceptance checklist
- failing tests or test skeleton
- scaffolding directories, interfaces, placeholder packages

### development
Owns implementation and integration.

### test
Owns proof, regression coverage, failure validation, and stabilization.

### main
Owns only accepted, verified canon.

## Promotion Rule

`design-architecture -> feature/<name> -> development -> test -> main`

If a change cannot move through that flow cleanly, the feature is too broad or the structure is wrong.

## Directory Rewrite Goal

The directory tree must expose the layer model directly.
A reader should be able to tell where a change belongs without reading 5 files first.

## Target Top-Level Layout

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
├── rewrite/
│   ├── specs/
│   └── adrs/
├── internal/
│   ├── service/
│   ├── canonical/
│   ├── retrieval/
│   ├── provider/
│   ├── derived/
│   ├── api/
│   └── testkit/
├── plugins/
│   └── memory/
├── tests/
│   ├── contract/
│   ├── integration/
│   ├── failure/
│   └── regression/
├── references/
└── scripts/
```

## Layer Meanings

### `internal/service/`
Top-level orchestration for the memory service.
Coordinates storage, retrieval, provider routing, and service APIs.
This is service logic, not kernel supervision.

### `internal/canonical/`
Canonical record model and truth-layer rules.
Schemas, validation, provenance requirements, supersession logic, contradiction representation.

### `internal/retrieval/`
Retrieval logic only.
Groups, entities, chunks, ranking, and planner-stage orchestration.
Must not own canonical truth.

### `internal/provider/`
Memory-service-facing provider contract implementations and adapters.
This is where plugins are interpreted at the service layer.
Not the kernel ABI.

### `internal/derived/`
Derived artifacts only:
- summaries
- embeddings
- chunk artifacts
- planner outputs
Anything here must point back to canonical IDs.

### `internal/api/`
Service-facing APIs and request/response types.
Administrative and client-facing contracts above the kernel.

### `internal/testkit/`
Shared harness utilities for contract, integration, and failure-path tests.

## What Gets Removed From This Tree

Kernel substrate concerns do not belong in the long-term agent-memory tree:
- process supervision
- restart manager
- kernel heartbeat enforcement
- executable startup ABI ownership
- kernel auth handshake ownership

If those remain here long-term, the rewrite failed.

## Transitional Rule

During transition, legacy substrate code may still exist in this repository.
That code is not the target architecture.
The target architecture is the post-split memory-service tree above.

## Feature-to-Directory Mapping

### `feature/repo-identity-split`
Touches:
- `README.md`
- `docs/architecture/`
- `rewrite/`

### `feature/kernel-api-contract`
Touches:
- `docs/contracts/`
- `docs/migration/`
- references to `plugin-kernel`

### `feature/memory-service-charter`
Touches:
- `docs/architecture/`
- `rewrite/specs/`

### `feature/provider-plugin-contract`
Touches:
- `docs/contracts/`
- `internal/provider/` scaffolding
- `tests/contract/` scaffolding

### `feature/canonical-record-model`
Touches:
- `internal/canonical/`
- `docs/contracts/`
- `tests/contract/`

### `feature/retrieval-contract`
Touches:
- `internal/retrieval/`
- `internal/derived/`
- `tests/contract/`
- `tests/failure/`

### `feature/test-harness-foundation`
Touches:
- `internal/testkit/`
- `tests/contract/`
- `tests/integration/`
- `tests/failure/`
- `tests/regression/`

## Rewrite Success Condition

The rewrite succeeds when:
1. branch flow matches actual work phases
2. directory layout matches actual architecture
3. canonical truth, retrieval, and derived artifacts are physically separated
4. kernel concerns no longer masquerade as memory-service concerns
5. tests reflect the written contracts instead of reverse-engineering runtime accidents
