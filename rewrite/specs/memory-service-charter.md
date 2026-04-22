# Feature Spec: memory-service-charter

## Problem

"Memory" is currently overloaded.
Substrate concerns and memory-service concerns are being described as if they are the same layer.
They are not.

## Goal

Define the actual memory-service problem above the kernel:
- what gets stored
- what stays canonical
- what retrieval must preserve
- what a memory plugin is responsible for

## Deliverables

- memory-service charter
- terminology glossary
- layer model: substrate, storage, retrieval, plugins, clients
- explicit exclusions from kernel scope

## Acceptance Criteria

- memory-service responsibilities are separated from kernel supervision responsibilities
- canonical truth rules are explicit
- vector/retrieval layers are demoted to locator/planning roles, not truth roles

## Scaffolding

- charter doc
- terminology section
- layer diagram or text equivalent

## Test Frame

- review checklist to reject summary-first storage or vector-as-truth designs
