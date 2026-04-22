# Memory Service Charter

`agent-memory` is the higher-level memory-service repository built on top of the existing substrate in:

- `/tank/development/plugin-kernel`

This repository does not own substrate design anymore.
That decision is already made.

## Purpose

This repository exists to define and implement the memory-service layer for agents.

It should own:
- canonical record model
- provenance rules
- retrieval contracts
- memory-service APIs
- provider contracts above the kernel
- storage and indexing rules
- service-level tests and failure behavior

## What It Does Not Own

This repository does not own:
- plugin executable supervision
- heartbeat substrate
- restart manager semantics
- executable plugin ABI ownership
- kernel auth handshake ownership
- low-level RPC transport ownership

Those belong to `plugin-kernel`.

## Core Rule

Treat `plugin-kernel` as an existing dependency, not an open architectural question.
Do not drag substrate redesign back into this repository.

## Memory-Service Problem

The memory-service layer must answer these questions clearly:
- what is the canonical truth unit?
- how is provenance preserved?
- what can be summarized, embedded, chunked, or ranked without becoming truth?
- how do memory providers interact with canonical storage and retrieval?
- what service APIs expose memory behavior to agents and operators?
- how does coarse-to-fine retrieval refine broad vector recall into more exact search decisions without lying about certainty?

## Storage and Retrieval Foundation

The storage target for this repository is:
- embedded PostgreSQL for canonical storage and service-owned schema
- pgvector for vector-assisted retrieval support

pgvector is not canonical truth.
It is a locator and ranking aid.

The retrieval direction is coarse-to-fine:
1. broad candidate recall
2. candidate expansion and neighborhood walk
3. refined scoring and narrowing
4. final service-visible result set with explicit truth labeling

The intended refinement behavior is closer to A* style guided search than a flat top-k vector dump.
That means retrieval design should preserve room for:
- frontier expansion
- heuristic re-ranking
- backreference-aware narrowing
- explicit distinction between canonical hits, derived summaries, and planner follow-ups

## Layer Model

1. canonical truth layer backed by embedded PostgreSQL
2. derived artifact layer, including summaries and embeddings
3. retrieval layer, including pgvector-assisted coarse recall and refined guided search
4. provider/service integration layer
5. service API layer

## Rewrite Standard

All rewrite work in this repository should be judged against one question:

> Does this help build the memory-service layer above the existing substrate?

If not, it probably does not belong here.
