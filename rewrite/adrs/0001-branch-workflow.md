# ADR 0001: Rewrite Branch Workflow

## Status
Accepted

## Decision
The rewrite uses this promotion flow:

`design-architecture -> feature/<name> -> development -> test -> main`

## Rationale
We want design first, one feature at a time, implementation separated from verification, and a final protected canonical branch.

## Consequences

### Positive
- smaller reviewable units
- explicit feature framing before implementation
- clearer proof gate before main

### Negative
- more branch management overhead
- risk of branch theater if feature branches become implementation branches

## Constraints
- feature branches must contain spec, tests or test skeletons, scaffolding, and acceptance criteria
- main only merges from test
- test only hardens and proves; it does not redesign
