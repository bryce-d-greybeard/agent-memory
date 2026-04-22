# Failure Injection Checklist

Test at least these failure classes:
- canonical write with missing provenance
- stale runtime identity or generation mismatch
- provider timeout
- partial retrieval result missing canonical backreference
- summary artifact mislabeled as canonical
- embedding locator treated as truth
