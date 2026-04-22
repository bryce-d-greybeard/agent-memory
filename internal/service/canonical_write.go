package service

import (
	"agent-memory/internal/api"
	"agent-memory/internal/provider"
)

// CanonicalWriter is the provider-facing boundary for canonical writes.
type CanonicalWriter interface {
	Write(req provider.WriteRequest) (provider.WriteResponse, error)
}

// WriteCanonicalNote validates and forwards a canonical note write through the provider boundary.
func WriteCanonicalNote(writer CanonicalWriter, req api.WriteCanonicalNoteRequest) (api.WriteCanonicalNoteResponse, error) {
	if err := ValidateCanonicalWriteRequest(req); err != nil {
		return api.WriteCanonicalNoteResponse{}, err
	}

	resp, err := writer.Write(provider.WriteRequest{
		Kind:       provider.ArtifactCanonical,
		Content:    req.Content,
		Provenance: req.Provenance,
		SourceID:   req.SourceID,
		SourceType: req.SourceType,
	})
	if err != nil {
		return api.WriteCanonicalNoteResponse{}, err
	}
	if err := provider.ValidateWriteResponse(resp); err != nil {
		return api.WriteCanonicalNoteResponse{}, err
	}

	return api.WriteCanonicalNoteResponse{
		Accepted: resp.Accepted,
		Reason:   resp.Reason,
	}, nil
}
