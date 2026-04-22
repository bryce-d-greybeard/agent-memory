package provider

import "errors"

// ArtifactKind classifies provider-facing artifacts.
type ArtifactKind string

const (
	ArtifactCanonical ArtifactKind = "canonical"
	ArtifactDerived   ArtifactKind = "derived"
	ArtifactSummary   ArtifactKind = "summary"
	ArtifactVector    ArtifactKind = "vector-locator"
)

var (
	ErrCanonicalNeedsProvenance = errors.New("canonical writes require provenance")
	ErrVectorNotTruth           = errors.New("vector locator artifacts cannot be treated as canonical truth")
	ErrMissingProviderRecordID  = errors.New("provider response requires record id when accepted")
)

// WriteRequest is the provider contract request for memory-service writes.
type WriteRequest struct {
	Kind       ArtifactKind
	Content    string
	Provenance map[string]string
	SourceID   string
	SourceType string
}

// WriteResponse is the provider contract response for memory-service writes.
type WriteResponse struct {
	Accepted bool
	Reason   string
	RecordID string
}

// ValidateWriteRequest enforces the current provider contract floor.
func ValidateWriteRequest(req WriteRequest) error {
	if req.Kind == ArtifactCanonical && len(req.Provenance) == 0 {
		return ErrCanonicalNeedsProvenance
	}
	if req.Kind == ArtifactVector {
		return ErrVectorNotTruth
	}
	return nil
}

// ValidateWriteResponse enforces minimum provider response honesty.
func ValidateWriteResponse(resp WriteResponse) error {
	if resp.Accepted && resp.RecordID == "" {
		return ErrMissingProviderRecordID
	}
	return nil
}
