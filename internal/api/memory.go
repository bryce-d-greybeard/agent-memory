package api

// WriteCanonicalNoteRequest is the service-facing request for a canonical note write.
type WriteCanonicalNoteRequest struct {
	SourceID   string
	SourceType string
	Content    string
	Provenance map[string]string
}

// WriteCanonicalNoteResponse is the service-facing response for a canonical note write.
type WriteCanonicalNoteResponse struct {
	Accepted bool
	Reason   string
}
