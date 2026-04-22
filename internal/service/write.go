package service

import (
	"agent-memory/internal/api"
	"agent-memory/internal/canonical"
)

// ValidateCanonicalWriteRequest converts and validates a service-layer canonical write request.
func ValidateCanonicalWriteRequest(req api.WriteCanonicalNoteRequest) error {
	note := canonical.Note{
		Kind:       canonical.NoteFact,
		SourceID:   canonical.SourceID(req.SourceID),
		SourceType: req.SourceType,
		Content:    req.Content,
		Provenance: canonical.Provenance{
			Origin: req.Provenance["source"],
			Trace:  req.Provenance["trace"],
		},
	}
	return note.Validate()
}
