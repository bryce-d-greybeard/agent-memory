# Artifact Contract

## Purpose

Artifacts represent canonical non-text attachments associated with canonical records.

Examples:
- images
- audio files
- video files
- PDFs
- arbitrary blobs with stable provenance

Artifacts are canonical objects.
Derived OCR, captions, transcripts, tags, or embeddings are not.

## Canonical Fields

Minimum artifact metadata:
- `artifact_id`
- `record_id`
- `media_type`
- `storage_ref`
- `content_hash`

Strongly recommended metadata:
- `width`
- `height`
- `size_bytes`
- `source_name`

Code-level contract:
- `internal/canonical/artifact.go` via `Artifact.Validate()`

## Truth Boundary

The artifact is the truth for the attached media object.

Derived outputs may include:
- OCR text
- caption text
- transcript text
- vision tags
- region descriptions
- multimodal embeddings

Those derived views must always point back to the artifact and its owning canonical record.
They must never replace the canonical artifact metadata.

## Retrieval Use

Artifacts participate in retrieval through derived views.

Examples:
- OCR text becomes derived segments
- caption text becomes derived segments
- transcript text becomes derived segments
- multimodal descriptors may become vector-index rows

The canonical artifact remains authoritative for:
- identity
- storage location
- media type
- content hash
- attachment lineage

## Non-Goals

This contract does not yet define:
- binary storage backend implementation
- blob retention policy
- region-level geometry schema
- multimodal embedding vendor choice
