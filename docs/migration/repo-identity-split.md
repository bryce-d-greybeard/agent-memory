# Repo Identity Split

## Decision Already Made

The substrate split already happened.

- `plugin-kernel` is the substrate repository.
- `agent-memory` is the memory-service repository to be built on top of it.

This document is no longer about debating that split.
It is about enforcing the consequences of that split.

## Consequence

`agent-memory` should stop carrying itself like a mixed substrate-and-memory repository.
It should act like a service-layer repository immediately.

## Required Cleanup Direction

- architecture docs must assume kernel exists elsewhere
- migration docs must map legacy mixed code to memory-service targets or removal
- new implementation must target canonical, provider, retrieval, derived, service, and API layers
- substrate-era code in this repo is transitional and should not attract new responsibility

## Failure Condition

The rewrite fails if `agent-memory` keeps re-litigating or reabsorbing substrate concerns that already belong to `plugin-kernel`.
