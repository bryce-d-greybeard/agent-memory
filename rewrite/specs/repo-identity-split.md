# Feature Spec: repo-identity-split

## Problem

The repository identity is dishonest.
The code and docs describe a plugin supervision substrate, while the repository name and some framing imply a higher-level memory system.
That confusion guarantees bad boundaries.

## Goal

Make the repository state and ownership explicit:
- what belongs to plugin substrate
- what belongs to higher-level memory service
- what is frozen v0 substrate
- what moves to follow-on memory work

## Deliverables

- top-level README rewrite
- explicit repo status statement
- architecture overview showing substrate vs service split
- cleanup of stale or contradictory root-level claims

## Acceptance Criteria

- a new reader can tell in under 2 minutes whether this repo is kernel, memory service, or transition scaffolding
- root docs no longer describe substrate and service as one problem
- the rewrite plan names the next repo or module boundary clearly

## Scaffolding

- root README sections for status, scope, and next stage
- architecture diagram or text equivalent
- migration note if plugin-kernel is the canonical substrate repo

## Test Frame

- doc review checklist
- link integrity check for moved references
