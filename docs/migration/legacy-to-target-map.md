# Legacy to Target Map

This document maps the mixed legacy repository to the target memory-service repository.

## Rule

`plugin-kernel` already exists.
So legacy substrate code in this repository is either:
- transitional until removed or extracted, or
- obsolete

It is not the future center of gravity here.

## Current -> Target Mapping

### `internal/kernel/`
Status:
- legacy substrate code that no longer defines the target architecture of this repository

Target:
- responsibilities belong in `plugin-kernel`
- this directory should be treated as removable or archival once migration pressure is gone

### `internal/auth/`
Status:
- legacy substrate-oriented auth helper

Target:
- substrate auth belongs in `plugin-kernel`
- keep only service-level auth concerns here if they are newly defined and explicitly service-facing

### `internal/eventlog/`
Status:
- substrate event logging support

Target:
- substrate lifecycle logging belongs in `plugin-kernel`
- future service audit/provenance logging should be a separate service-layer design, not a lazy reuse

### `internal/runtime/`
Status:
- substrate runtime support

Target:
- `plugin-kernel`

### `internal/testpluginapi/`
Status:
- substrate-era plugin test support

Target:
- `plugin-kernel` support or archive

### `cmd/agent-memoryd/`
Status:
- currently inherited from mixed design

Target:
- thin memory-service daemon entrypoint above the substrate

### `cmd/agent-memoryctl/`
Status:
- currently inherited from mixed design

Target:
- thin memory-service/admin CLI above the substrate

### `cmd/agent-memory-plugin-*`
Status:
- substrate-era test executables

Target:
- `plugin-kernel` examples/tests or archive

### `plugins/memory/`
Status:
- valid long-term location

Target:
- memory plugins targeting the memory-service contract above the substrate

### `internal/canonical/`
Target:
- canonical record schemas, provenance, contradiction, supersession

### `internal/derived/`
Target:
- summaries, embeddings, planner outputs, chunk artifacts

### `internal/retrieval/`
Target:
- groups, entities, chunks, ranking, planner-stage retrieval orchestration

### `internal/provider/`
Target:
- provider adapters and memory-service plugin contract handling

### `internal/service/`
Target:
- orchestration of memory-service logic

### `internal/api/`
Target:
- service-facing contracts and types

### `internal/testkit/`
Target:
- shared harness support for memory-service testing

## Migration Principle

In this repository:
- substrate code moves out or dies
- memory-service code moves in and becomes explicit
