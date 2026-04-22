package service

import (
	"agent-memory/internal/api"
	"agent-memory/internal/provider"
)

// CanonicalWriter is the provider-facing boundary for canonical writes.
type CanonicalWriter interface {
	Write(req provider.WriteRequest) (provider.WriteResponse, error)
}

// WriteCanonicalRecord validates and forwards a canonical record write through the provider boundary.
func WriteCanonicalRecord(writer CanonicalWriter, req api.WriteCanonicalRecordRequest) (api.WriteCanonicalRecordResponse, error) {
	if err := ValidateCanonicalWriteRequest(req); err != nil {
		return api.WriteCanonicalRecordResponse{}, err
	}

	resp, err := writer.Write(provider.WriteRequest{
		Kind:       provider.ArtifactCanonical,
		Content:    req.Content,
		Provenance: req.Provenance,
		SourceID:   req.SourceID,
		SourceType: req.SourceType,
	})
	if err != nil {
		return api.WriteCanonicalRecordResponse{}, err
	}
	if err := provider.ValidateWriteResponse(resp); err != nil {
		return api.WriteCanonicalRecordResponse{}, err
	}

	return api.WriteCanonicalRecordResponse{
		Accepted: resp.Accepted,
		Reason:   resp.Reason,
	}, nil
}
