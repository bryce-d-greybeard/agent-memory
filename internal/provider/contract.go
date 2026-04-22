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
)

// WriteRequest is a placeholder provider contract request.
type WriteRequest struct {
	Kind       ArtifactKind
	Content    string
	Provenance map[string]string
}

// WriteResponse is a placeholder provider contract response.
type WriteResponse struct {
	Accepted bool
	Reason   string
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
