# Feature Spec: canonical-record-model

## Problem

The rewrite needs one canonical memory unit.
Without that, storage, retrieval, indexing, and plugin contracts all float on hand-waving.

## Goal

Define the canonical record model for the memory-service layer.
The record model must be lossless enough to preserve source meaning, provenance, and later retrieval flexibility.

## Design Constraints

- summary-first storage is forbidden
- canonical records must preserve exact source or exact extracted fact representation
- provenance is mandatory
- derived artifacts must point back to canonical record IDs
- vector search is a locator layer only

## Required Fields

Each canonical record must define, at minimum:
- stable note ID
- source ID
- source type
- captured content or exact fact payload
- provenance metadata
- timestamps
- relation hooks or link metadata
- supersession state if replaced

## Open Questions To Resolve In This Feature

- exact note granularity
- whether note variants are separate note types or metadata on one type
- how contradictions are represented
- how supersedes/support relationships are encoded
- how much normalization happens at write time versus retrieval time

## Deliverables

- canonical record schema
- note type taxonomy
- provenance requirements
- relation model draft
- examples

## Acceptance Criteria

- the record model is sufficient to support later chunking and retrieval without losing canonical truth
- summaries and embeddings clearly depend on canonical records rather than replacing them
- contradictions and supersession are represented explicitly instead of being silently overwritten

## Scaffolding

- schema draft
- example note instances
- relation examples: support, contradiction, supersedes, same-topic, same-source

## Test Frame

- schema validation tests
- provenance-required tests
- supersession and contradiction representation tests
- derived artifact foreign-key/reference tests
