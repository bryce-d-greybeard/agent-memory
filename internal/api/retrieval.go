package api

// RetrievalQuery is the service-facing retrieval request.
type RetrievalQuery struct {
	Text     string
	Provider string
	Limit    int
}

// RetrievalHit is the service-facing retrieval result.
type RetrievalHit struct {
	Kind            string
	CanonicalRecordID string
	SourceID        string
	Summary         string
	Score           float64
}

// RetrievalResponse contains validated retrieval hits.
type RetrievalResponse struct {
	Hits []RetrievalHit
}
