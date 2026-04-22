# Rewrite Workflow

This rewrite uses a fixed promotion flow instead of ad hoc branching.

## Branches

Long-lived branches:
- `design-architecture`
- `development`
- `test`
- `main`

Per-feature branches:
- `feature/<name>`

## Promotion Flow

`design-architecture -> feature/<name> -> development -> test -> main`

## Branch Meanings

### design-architecture
Owns problem definition, architecture, ADRs, contracts, sequencing, and acceptance criteria.
Do not land production implementation here.

### feature/<name>
Owns one feature frame only:
- spec
- failing tests or test skeleton
- scaffolding and interfaces
- explicit acceptance checklist

Do not turn feature branches into implementation branches.

### development
Owns implementation and required integration work.
Only merge feature branches here when the feature frame exists and is reviewable.

### test
Owns proof:
- regression tests
- integration validation
- failure-path validation
- stabilization

Do not redesign the feature here.

### main
Owns accepted, verified canon only.

## Hard Rules

1. One feature branch per feature.
2. Feature branches start from `design-architecture`.
3. `development` only accepts features with spec, tests, scaffolding, and acceptance criteria.
4. `test` is a gate, not a backlog.
5. `main` only merges from `test`.

## Rewrite Objective

Split plugin-kernel substrate concerns from higher-level memory-service concerns.
This repository should stop pretending those are the same problem.
