# Rewrite Feature Map

The substrate already exists in `/tank/development/plugin-kernel`.
This rewrite is only about building the memory-service repository correctly on top of it.

## Track A: Repository Reorientation

1. `feature/repo-identity-split`
   - Make agent-memory speak as a service-layer repository.
   - Remove mixed substrate framing.

2. `feature/memory-service-charter`
   - Define the actual service problem above plugin-kernel.

## Track B: Core Memory Contracts

3. `feature/canonical-record-model`
   - Define the canonical truth unit.

4. `feature/provider-plugin-contract`
   - Define memory-service plugin contracts above the substrate.

5. `feature/retrieval-contract`
   - Define groups/entities/chunks retrieval behavior and truth boundaries.

6. `feature/test-harness-foundation`
   - Build contract/failure harness for the service layer.

## Track C: Service Implementation Layout

7. `feature/service-api-foundation`
   - Define service-facing request/response contracts and daemon control surfaces.

8. `feature/provider-routing-foundation`
   - Define how service-layer provider routing works above the substrate.

9. `feature/canonical-write-path`
   - Implement first real canonical record write path with provenance enforcement.

10. `feature/retrieval-read-path`
    - Implement first real retrieval path that preserves backreferences and result classification.

## Recommended Execution Order

1. repo-identity-split
2. memory-service-charter
3. canonical-record-model
4. provider-plugin-contract
5. retrieval-contract
6. test-harness-foundation
7. service-api-foundation
8. provider-routing-foundation
9. canonical-write-path
10. retrieval-read-path
