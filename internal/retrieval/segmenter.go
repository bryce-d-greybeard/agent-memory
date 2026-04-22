package retrieval

import "errors"

var (
	ErrInvalidTargetTokens = errors.New("segmenter requires positive target token count")
	ErrInvalidOverlap      = errors.New("segmenter overlap must be non-negative and smaller than target token count")
)

// SegmenterConfig defines deterministic segmentation rules for derived retrieval segments.
type SegmenterConfig struct {
	TargetTokens int
	OverlapTokens int
	TokenizerName string
}

func (c SegmenterConfig) Validate() error {
	if c.TargetTokens <= 0 {
		return ErrInvalidTargetTokens
	}
	if c.OverlapTokens < 0 || c.OverlapTokens >= c.TargetTokens {
		return ErrInvalidOverlap
	}
	return nil
}

// NextWindow computes the next deterministic token window.
func NextWindow(start, targetTokens, overlapTokens int) (nextStart, nextEnd int) {
	nextStart = start
	nextEnd = start + targetTokens
	return nextStart, nextEnd
}

// AdvanceWindow computes the next window start after overlap.
func AdvanceWindow(currentStart, targetTokens, overlapTokens int) int {
	return currentStart + targetTokens - overlapTokens
}
