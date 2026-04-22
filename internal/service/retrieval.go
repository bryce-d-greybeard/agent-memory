package service

import (
	"agent-memory/internal/api"
	"agent-memory/internal/retrieval"
)

// BuildRetrievalResponse validates retrieval hits before exposing them through the service API.
func BuildRetrievalResponse(results []retrieval.Result) (api.RetrievalResponse, error) {
	response := api.RetrievalResponse{Hits: make([]api.RetrievalHit, 0, len(results))}
	for _, result := range results {
		if err := result.Validate(); err != nil {
			return api.RetrievalResponse{}, err
		}
		response.Hits = append(response.Hits, api.RetrievalHit{
			Kind:            string(result.Kind),
			CanonicalRecordID: result.CanonicalRecordID,
			SourceID:        result.SourceID,
			Summary:         result.Summary,
			Score:           result.Score,
		})
	}
	return response, nil
}

// ValidateGroupCandidates validates coarse-to-fine retrieval grouping candidates.
func ValidateGroupCandidates(candidates []retrieval.GroupCandidate) error {
	for _, candidate := range candidates {
		if err := candidate.ValidateCandidate(); err != nil {
			return err
		}
	}
	return nil
}
