# Branch and Directory Map

This document says what kinds of filesystem changes are allowed in each branch phase.

## design-architecture

Primary directories:
- `rewrite/`
- `docs/architecture/`
- `docs/contracts/`
- `docs/adrs/`
- `docs/migration/`
- `references/`

Allowed work:
- architecture docs
- feature specs
- ADRs
- migration plans
- target tree definition
- interface and contract drafts

Not allowed as the main payload:
- production implementation
- deep runtime logic changes

## feature/<name>

Primary directories:
- `rewrite/specs/`
- `docs/contracts/`
- target `internal/...` directories as scaffolding only
- target `tests/...` directories as failing tests or placeholders

Allowed work:
- feature spec
- package creation
- interface stubs
- test skeletons
- acceptance checklist

Not allowed:
- full implementation
- broad unrelated refactors

## development

Primary directories:
- `internal/`
- `cmd/`
- `plugins/`
- implementation-linked `docs/`

Allowed work:
- implementation
- integration
- migrations required by the feature
- contract conformance work

## test

Primary directories:
- `tests/`
- `internal/testkit/`
- minimal code changes required for correctness under test

Allowed work:
- regression coverage
- failure-path tests
- fixture hardening
- stabilization

Not allowed:
- architectural redesign hidden as test work
- opportunistic new features

## main

Contains only work that already survived the earlier phases.

## Directory Creation Order

Create the new tree in this order:
1. `docs/architecture/`
2. `docs/contracts/`
3. `docs/adrs/`
4. `docs/migration/`
5. `tests/contract/`
6. `tests/failure/`
7. `tests/integration/`
8. `tests/regression/`
9. `internal/canonical/`
10. `internal/provider/`
11. `internal/retrieval/`
12. `internal/derived/`
13. `internal/service/`
14. `internal/api/`
15. `internal/testkit/`

## Rule

If a proposed change cannot clearly name both:
- the branch phase it belongs to, and
- the directory layer it belongs to,

then the change is underspecified and should not be merged.
