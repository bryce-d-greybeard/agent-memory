# Feature Spec: test-harness-foundation

## Problem

A rewrite like this will drift into fiction unless the contracts are executable.
Specs without a harness become prose that implementation quietly ignores.

## Goal

Define the foundational test harness for both:
- plugin-kernel-facing plugin contract tests
- memory-service-facing provider and data-contract tests

The harness must make architectural cheating expensive.

## Scope

This feature defines the testing foundation only.
It does not implement the entire system.
It defines the structure that later features must plug into.

## Required Test Surfaces

### 1. Contract Tests
Tests derived directly from the written specs:
- kernel API contract
- provider plugin contract
- canonical record model
- retrieval contract

### 2. Failure Tests
Tests for:
- canonical write failure
- missing provenance
- stale generation or stale runtime identity
- partial retrieval failure
- plugin timeout and restart behavior

### 3. Classification Tests
Tests that ensure the system distinguishes:
- canonical artifact
- derived artifact
- vector locator artifact
- summary artifact
- planner output

### 4. Regression Tests
Every bug that changes a contract boundary gets a regression test.

## Required Rules

1. Contract tests must be traceable back to spec sections.
2. No feature merges to `main` without the relevant contract tests.
3. Failure-path tests are first-class, not optional garnish.
4. A passing test suite must not rely on summaries or embeddings being treated as truth.
5. Test fixtures must preserve provenance realism.

## Deliverables

- test harness layout
- naming convention for contract tests
- mapping format from spec section -> test case
- fixture strategy
- failure injection strategy

## Acceptance Criteria

- every major rewrite spec can point to a contract test location
- provenance violations fail loudly
- canonical-vs-derived boundary violations fail loudly
- plugin/kernel identity failures can be reproduced in harness tests

## Scaffolding

- proposed directory layout for contract tests
- spec-to-test mapping template
- fixture classes or fixture shape notes
- failure injection checklist

## Test Frame

- placeholder contract suites for each current rewrite spec
- failing examples for provenance omission
- failing examples for summary-as-truth behavior
- failing examples for retrieval results missing canonical backreferences
