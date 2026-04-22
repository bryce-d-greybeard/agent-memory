package api

// WriteCanonicalRecordRequest is the service-facing request for a canonical record write.
type WriteCanonicalRecordRequest struct {
	SourceID   string
	SourceType string
	Content    string
	Provenance map[string]string
}

// WriteCanonicalRecordResponse is the service-facing response for a canonical record write.
type WriteCanonicalRecordResponse struct {
	Accepted bool
	Reason   string
}
