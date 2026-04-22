# Feature Spec: retrieval-contract

## Problem

Retrieval is easy to corrupt with fake elegance.
Without a hard contract, people will let summaries, embeddings, and planner outputs quietly replace canonical truth.
That would poison the whole system.

## Goal

Define the retrieval contract for the memory-service layer so retrieval stays honest about:
- where results come from
- what is canonical versus derived
- how provenance is preserved
- what planners and vector indexes are allowed to do

## Core Rule

Retrieval does not create truth.
Retrieval finds, ranks, groups, and prepares canonical or derived artifacts that already exist.

## Retrieval Layers

The retrieval stack should evolve in this order:
1. groups
2. entities
3. chunks
4. optional planner stage

### Groups
A group is a coarse retrieval bucket for related material.
It exists to narrow search space, not to become a truth object by itself.

### Entities
Entities are stable semantic anchors that connect related notes, facts, or chunks.
They help retrieval cluster meaning without replacing canonical records.

### Chunks
Chunks are retrieval-oriented slices derived from canonical records or source material.
Chunks are not canonical truth unless a canonical record type is explicitly chunk-native.

### Planner Stage
A planner may be added later as a second-stage retrieval optimizer.
It may choose or sequence retrieval actions.
It may not replace first-pass retrieval or redefine truth layers.

## Required Rules

1. Canonical notes remain the source of truth.
2. Embeddings and vector indexes are locator layers only.
3. Retrieval results must preserve backreferences to canonical record IDs or source IDs.
4. Summaries must be marked as derived artifacts.
5. Ranking must not erase provenance.
6. Planner output must remain inspectable and non-canonical.
7. Retrieval must distinguish:
   - exact canonical hit
   - derived chunk hit
   - summary hit
   - planner-suggested follow-up

## Deliverables

- retrieval contract document
- retrieval result shape
- layer definitions
- provenance/backreference rules
- ranking and planner constraints
- contract test list

## Acceptance Criteria

- a caller can tell whether a result is canonical or derived
- every retrieval result points back to canonical truth or exact source provenance
- vector search cannot be mistaken for canonical storage
- planner stages are constrained to retrieval orchestration, not truth mutation

## Scaffolding

- retrieval result schema draft
- examples for group, entity, and chunk retrieval
- examples of canonical vs derived result labeling
- planner-stage constraint notes

## Test Frame

- reject retrieval results without canonical record IDs or exact source backreferences
- reject result shapes that blur canonical and derived artifacts
- reject planner outputs that attempt to write or redefine truth
- verify that summary hits are explicitly labeled derived
