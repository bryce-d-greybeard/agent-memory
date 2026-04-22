package retrieval

import "errors"

var ErrMissingFrontierCandidate = errors.New("frontier entry requires candidate id")

// FrontierEntry represents one candidate in coarse-to-fine guided retrieval.
type FrontierEntry struct {
	CandidateID     string
	Stage           Stage
	VectorScore     float64
	StructuralScore float64
	RecencyScore    float64
	TotalScore      float64
}

func (f FrontierEntry) Validate() error {
	if f.CandidateID == "" {
		return ErrMissingFrontierCandidate
	}
	if f.Stage == "" {
		return ErrMissingStage
	}
	return nil
}

// ComputeTotalScore produces a simple explicit heuristic sum.
func ComputeTotalScore(f FrontierEntry) float64 {
	return f.VectorScore + f.StructuralScore + f.RecencyScore
}
