# Artifact Views Contract

## Purpose

Artifact views are **derived retrieval-facing interpretations** of canonical artifacts.

Examples:
- OCR output from an image or PDF
- caption text from an image
- transcript text from audio or video
- vision tag extraction from an image

These are not canonical artifacts.
They are derived views that must always point back to the canonical artifact and owning record.

## Canonical Backreferences

Minimum fields:
- `view_id`
- `artifact_id`
- `record_id`
- `kind`
- `content`

Optional metadata:
- `source_model`

Code-level contract:
- `internal/retrieval/artifact_view.go` via `ArtifactView.Validate()`

## Truth Boundary

The canonical artifact remains authoritative for:
- artifact identity
- storage location
- media type
- content hash

Artifact views are authoritative only for their own derived content payload.
They must not be treated as the artifact itself.

## Artifact-to-Retrieval Pipeline

Code-level pipeline entry point:
- `internal/retrieval/artifact_indexing.go` via `BuildVectorIndexRowFromArtifactView(...)`

Pipeline steps:
1. validate canonical artifact
2. validate derived artifact view
3. confirm canonical record backreference alignment
4. confirm artifact-view backreference alignment
5. render deterministic artifact-derived text
6. hash the derived text
7. emit a validated `VectorIndexRow`

This is the media-side bridge into the retrieval and vector-indexing pipeline.

## Retrieval Use

Artifact views may feed:
- derived segments
- vector indexing
- grouped retrieval
- final canonical rehydration paths

Examples:
- OCR text may be segmented and embedded
- caption text may be embedded directly or segmented
- transcript text may become time-aware derived segments
- vision tags may become lightweight retrieval hints

## Rule

Do not collapse canonical artifact metadata and derived interpretation into one object.
That would destroy the truth boundary.

## Cleanup Notes

Code-level artifact-derived text rendering now lives in:
- `internal/retrieval/artifact_indexing.go` via `RenderArtifactViewText(...)`
