package provider

// Recorder captures provider writes for service-level orchestration tests.
type Recorder struct {
	Requests []WriteRequest
}

// Write records a request after validating it.
func (r *Recorder) Write(req WriteRequest) (WriteResponse, error) {
	if err := ValidateWriteRequest(req); err != nil {
		return WriteResponse{}, err
	}
	r.Requests = append(r.Requests, req)
	return WriteResponse{Accepted: true, RecordID: "recorded-1"}, nil
}
