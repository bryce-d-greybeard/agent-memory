# Feature Spec: provider-plugin-contract

## Problem

The system needs a clean contract for memory plugins built on top of the kernel.
Right now it is too easy to blur three different things:
- kernel executable ABI
- memory-service API
- storage/retrieval implementation details

That confusion guarantees bad plugins.

## Goal

Define the contract a memory plugin must satisfy above the kernel:
- what requests it accepts
- what canonical data it may read or write
- what provenance it must preserve
- what it may index versus what it may treat as truth
- how failures are surfaced

## Non-Goal

Do not redesign the kernel executable ABI here.
That belongs to `plugin-kernel`.

## Deliverables

- provider plugin contract document
- request and response shapes
- canonical data ownership rules
- provenance requirements
- failure model
- contract test list

## Required Rules

1. A memory plugin is not the source of truth unless explicitly designated as one by the memory-service layer.
2. Vector indexes, summaries, and embeddings are locator artifacts, not canonical truth.
3. Providers must preserve source provenance for every canonical fact they emit or store.
4. Providers must distinguish:
   - canonical write
   - derived artifact write
   - retrieval result
   - summary or synthesis
5. Plugin failure must not silently mutate canonical truth.

## Acceptance Criteria

- plugin-kernel ABI is referenced but not duplicated as service logic
- a reader can distinguish substrate contract from memory-service contract
- provenance and truth-layer rules are explicit
- contract tests can be written from the spec without reverse-engineering implementation

## Scaffolding

- provider contract skeleton
- examples of canonical vs derived writes
- failure table
- contract test matrix

## Test Frame

- reject plugin outputs with missing provenance for canonical writes
- reject providers that treat embeddings or summaries as truth records
- reject silent partial-success semantics on canonical write failure
