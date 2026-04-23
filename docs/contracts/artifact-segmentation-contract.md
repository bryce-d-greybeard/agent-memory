# Artifact Segmentation Contract

## Purpose

Long artifact-derived views such as OCR output, transcripts, or large captions must be segmented into deterministic retrieval units.

Do not leave them as one giant blob.
That makes retrieval worse and hides chunk-boundary semantics.

## Code-Level Contract

- `internal/retrieval/artifact_segments.go` via `BuildArtifactSegments(...)`

## Inputs

Required inputs:
- validated `ArtifactView`
- `SegmenterConfig`

## Output

The output is a deterministic sequence of `Segment` objects tied back to the owning canonical record through `ArtifactView.RecordID`.

Segment ids are derived from:
- artifact view id
- ordinal window

## Rules

- segmentation is derived, not canonical truth
- artifact view content is the source text
- overlap behavior must be explicit
- token start/end must be stable for the same input and config
- downstream indexing must continue to point back to canonical record and artifact lineage

## Retrieval Use

Artifact-derived segments may feed:
- derived text rendering
- vector indexing
- grouped retrieval
- final canonical rehydration

## Non-Goals

This contract does not define:
- tokenizer vendor choice
- time-aligned audio segmentation
- region-aware image segmentation
