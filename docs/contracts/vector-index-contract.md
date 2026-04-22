# Vector Index Contract

## Purpose

The vector index is a **derived retrieval aid**, not the canonical memory store.

Canonical truth remains in:
- `canonical_records`
- `derived_segments`
- retrieval grouping structures and their backreferences

The vector index exists only to accelerate candidate generation for coarse recall.
It must never become the truth boundary.

## Source of Embeddings

Embeddings are derived from **deterministic retrieval units**, not from free-floating summaries.

Primary embedding unit:
- derived segment

Optional future embedding units:
- group summary views
- bridge explanation views
- curated corpus projections

Do not embed whole canonical records as the default path.
That would be a lazy and lossy flattening of heterogeneous record structure.

## Input Text Shape

Each embedding input should be a compact, deterministic rendering of the derived unit.

Recommended format:
1. short structural prefix
2. optional record or retrieval metadata hints
3. segment text body

Initial renderer implementation target:
- `internal/retrieval/render.go` via `RenderDerivedText(...)`

Example:
- `kind:decision`
- `source_type:chat`
- `segment_scope:derived`
- actual segment content

Rules:
- do not dump large metadata blobs into embedding text
- do not inject decorative prompt prose
- do not turn retrieval text into a fake narrative summary unless the unit is explicitly a summary view
- keep the rendering deterministic for the same input version

## Storage Contract

Each vector row must retain enough identity and versioning to prove what it was derived from.

Minimum fields:
- `embedding_id`
- `segment_id`
- `record_id`
- `group_id` (nullable)
- `embedding_model`
- `embedding_provider`
- `embedding_version`
- `vector_dimension`
- `content_hash`
- `derived_text`
- `indexed_at`

Code-level contract:
- `internal/retrieval/vector_index.go` via `VectorIndexRow.Validate()`

If pgvector is available, store:
- `embedding vector`

If pgvector is unavailable, the metadata contract still stands even if vector persistence is deferred or routed elsewhere.

## Truth Boundary

The vector index is not authoritative for:
- final record content
- provenance
- mutation ordering
- user-visible memory truth
- exact retrieval output semantics

Every vector hit must rehydrate through canonical Postgres structures before final scoring and return.

## Query Flow

1. derive query text for embedding
2. embed query with a retrieval embedding model
3. search vector index for candidate derived units
4. recover `segment_id`, `record_id`, and optional group linkage
5. load canonical records and derived structures from canonical Postgres
6. refine with symbolic and structural signals
7. return canonical records or canonical-backed result views

The vector search nominates candidates.
The canonical store decides what is true.

## Model Discipline

Use a retrieval embedding model, not an arbitrary chat model pretending to be one.

Track at least:
- model name
- provider
- dimension
- version or snapshot id

When any of these change, reindexing policy must be explicit.

## Indexing Pipeline

Code-level pipeline entry point:
- `internal/retrieval/indexing.go` via `BuildVectorIndexRow(...)`

Pipeline steps:
1. render derived text deterministically
2. hash the rendered text
3. attach embedding model/provider/version metadata
4. derive a stable embedding id
5. emit a validated `VectorIndexRow`

This is the contract boundary between derived segment rendering and vector persistence.

## Reindexing and Staleness

The vector index must detect stale embeddings.

Required staleness inputs:
- `content_hash`
- embedding model id
- embedding version
- derived unit version

A vector row is stale if:
- the source derived text changed
- the segment boundaries changed
- the embedding model changed
- the embedding output version changed

## Retrieval Semantics

Vector similarity is only one signal.

Final retrieval may also use:
- group expansion
- frontier scoring
- provenance constraints
- exact-match features
- recency weighting
- type-aware weighting
- bridge traversal rules

Do not collapse the entire retrieval policy into cosine similarity.
That would be garbage.

## Failure Behavior

If vector capability is unavailable:
- do not lie
- do not silently pretend vector retrieval is active
- fall back to non-vector retrieval paths or explicit degraded mode
- preserve canonical retrieval correctness even when recall quality drops

## Non-Goals

This contract does not define:
- the final embedding model vendor
- the final pgvector deployment path
- approximate nearest neighbor index tuning
- distributed retrieval topology

Those are implementation choices.
The contract here is about truth boundaries, identity, and retrieval honesty.
