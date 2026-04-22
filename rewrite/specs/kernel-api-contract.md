# Feature Spec: kernel-api-contract

## Problem

The kernel exists, but its contracts are scattered across implementation and spec files.
That makes change review dishonest and encourages behavior drift.

## Goal

Define one canonical contract for:
- executable startup
- auth handshake
- capability registration
- heartbeat
- generation semantics
- restart semantics
- admin control surface

## Deliverables

- canonical contract document
- contract test list
- explicit non-goals for v0 and v1
- compatibility statement

## Acceptance Criteria

- no kernel lifecycle rule exists only in code comments
- contract tests can be derived directly from the spec
- stale-generation behavior is explicitly specified

## Scaffolding

- contract doc skeleton
- contract test matrix
- ADR referencing transport choice and why it stays narrow

## Test Frame

- failing or placeholder contract tests for each lifecycle rule
