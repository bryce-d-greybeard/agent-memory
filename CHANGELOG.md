# Changelog

## 2026-04-22 14:22 CDT
- Summary: Added the first repository foundation slice so canonical records, derived segments, and retrieval groups have a real persistence boundary instead of only floating contracts.
- Commit: `2bc09d4` `feature: add repository foundation`

## 2026-04-22 14:36 CDT
- Summary: Added the first repository operations for record and segment insert/load behavior, still backed in-memory, to prove the boundary with real round-trip semantics before wiring the store.
- Commit: `08209c6` `feature: add first repository operations`

## 2026-04-22 14:39 CDT
- Summary: Replaced the fake in-memory repository shape with a SQL-facing executor boundary so the repository emits actual SQL-shaped commands for canonical records and derived segments.
- Commit: `b43d134` `feature: add sql-facing repository executor`

## 2026-04-22 14:42 CDT
- Summary: Added a real embedded Postgres executor, row collection support, module dependencies, and a live integration path so the repository can round-trip against an actual embedded database instead of a pure harness.
- Commit: `4cd297e` `feature: add embedded postgres executor`

## 2026-04-22 14:42 CDT
- Summary: Tightened the embedded Postgres integration test to skip honestly when the suite runs as root, because initdb refuses root execution and pretending otherwise would be garbage.
- Commit: `1e65183` `test: skip embedded postgres integration when running as root`

## 2026-04-22 18:03 CDT
- Summary: Replaced inline integration-test schema setup with checked-in migration application and extended the live embedded Postgres round-trip to derived segments, so the test now exercises the real migration path instead of ad hoc SQL.
- Commit: `d5bb1ab` `feature: apply checked-in migrations in embedded postgres tests`

## 2026-04-22 18:07 CDT
- Summary: Probed pgvector against the live embedded Postgres runtime and confirmed the shipped bundle does not include the vector extension, so retrieval architecture can target pgvector but the current embedded runtime cannot honestly claim extension availability.
- Commit: `2e3f49c` `test: document pgvector absence in embedded postgres`

## 2026-04-22 18:09 CDT
- Summary: Added explicit store capability gating for optional runtime features like pgvector, so code can ask the configuration what the embedded bundle actually supports instead of relying on undocumented assumptions.
- Commit: `6676ca4` `feature: add store capability gating`

## 2026-04-22 18:15 CDT
- Summary: Added automatic runtime capability detection to the embedded Postgres executor so optional features like pgvector are discovered from the live database instead of being left as manual folklore.
- Commit: `4217ec0` `feature: detect store capabilities from runtime`

## 2026-04-22 18:25 CDT
- Summary: Added an explicit vector-index contract that keeps embeddings tied to deterministic derived segments, records model/version/hash metadata, and preserves canonical Postgres as the truth boundary while vector search remains only a candidate-generation aid.
- Commit: `e72289c` `docs: add vector index contract`

## 2026-04-22 18:29 CDT
- Summary: Added a deterministic derived text renderer for embedding inputs so segment indexing now has an explicit code path for rendering kind/source/segment-scope headers plus segment content instead of relying on informal prompt prose.
- Commit: `2fc6f3d` `feature: add derived text renderer`

## 2026-04-22 18:32 CDT
- Summary: Added a code-level vector index row contract with validation for embedding identity, source backreferences, model/version metadata, content hash, and vector dimension so the retrieval index cannot quietly degrade into unversioned blob storage.
- Commit: `e34a0ca` `feature: add vector index schema contract`

## 2026-04-22 18:35 CDT
- Summary: Added a deterministic vector indexing pipeline contract that renders derived text, hashes it, attaches embedding model/provider/version metadata, and emits validated vector index rows so reindexing and staleness decisions have a real mechanism instead of guesswork.
- Commit: `e0c3cf9` `feature: add vector indexing pipeline contract`

## 2026-04-22 19:17 CDT
- Summary: Added a canonical artifact contract for media attachments so images and other blobs have an explicit truth-bearing metadata model with stable identity, storage reference, media type, and content hash instead of being flattened into text-only assumptions.
- Commit: `7781c2f` `feature: add artifact contract`

## 2026-04-22 19:21 CDT
- Summary: Added a derived artifact views contract for OCR, captions, transcripts, and vision-tag outputs so media interpretation stays explicitly derived, backreferenced to canonical artifacts, and usable by retrieval without erasing the artifact truth boundary.
- Commit: `f7e5357` `feature: add artifact view contract`

## 2026-04-22 19:23 CDT
- Summary: Added an artifact-to-retrieval indexing pipeline that validates canonical artifact and derived view alignment, renders deterministic media-derived text, hashes it, and emits validated vector index rows so media ingestion now closes the loop into retrieval.
- Commit: `f5caac3` `feature: add artifact indexing pipeline`

## 2026-04-22 19:35 CDT
- Summary: Reviewed and cleaned up the artifact slice by tightening backreference checks, requiring canonical record validation in the artifact indexing path, and splitting deterministic artifact-view text rendering into an explicit helper so media indexing is less sloppy and easier to reason about.
- Commit: `ba8f74e` `fix: tighten artifact indexing cleanup`

## 2026-04-22 19:39 CDT
- Summary: Added an artifact segmentation contract so long OCR, transcript, and caption payloads are deterministically chunked into retrieval segments with explicit overlap and stable offsets instead of being treated as one useless blob.
- Commit: `7fbbaa4` `feature: add artifact segmentation contract`

## 2026-04-22 19:46 CDT
- Summary: Added live embedded-Postgres group persistence operations and an integration round-trip for retrieval groups plus memberships, so grouped retrieval now has more than just schema and contract theater behind it.
- Commit: `ba8a87b` `feature: add group persistence round-trip`

## 2026-04-22 19:51 CDT
- Summary: Extended live embedded-Postgres group persistence to include group bridges and verified a full round-trip for groups, memberships, and bridges, so frontier-expansion structure now has real storage behavior instead of stopping at isolated groups.
- Commit: `8ed1131` `feature: add group bridge round-trip`

## 2026-04-22 20:09 CDT
- Summary: Added a first frontier persistence slice that builds frontier entries from stored groups and bridges under embedded Postgres, so coarse-to-fine expansion now has a real store-backed execution path instead of living purely as a scoring contract.
- Commit: `6158bbe` `feature: add frontier persistence slice`

## 2026-04-22 20:25 CDT
- Summary: Added a first frontier refinement slice that resolves stored group memberships into fine-rank candidate entries with explicit role-sensitive structural scoring, so coarse group expansion can now narrow toward record-level retrieval outputs.
- Commit: `d99cd79` `feature: add frontier refinement slice`
