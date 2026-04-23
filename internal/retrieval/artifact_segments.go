package retrieval

import (
	"fmt"
	"strings"
)

// BuildArtifactSegments derives deterministic retrieval segments from artifact-view text.
func BuildArtifactSegments(view ArtifactView, cfg SegmenterConfig) ([]Segment, error) {
	if err := view.Validate(); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	words := strings.Fields(view.Content)
	if len(words) == 0 {
		return nil, ErrMissingArtifactViewContent
	}

	segments := []Segment{}
	start := 0
	ordinal := 0
	for start < len(words) {
		nextStart, nextEnd := NextWindow(start, cfg.TargetTokens, cfg.OverlapTokens)
		if nextEnd > len(words) {
			nextEnd = len(words)
		}
		segments = append(segments, Segment{
			ID:         fmt.Sprintf("%s-seg-%d", view.ID, ordinal),
			RecordID:   string(view.RecordID),
			Ordinal:    ordinal,
			TokenStart: nextStart,
			TokenEnd:   nextEnd,
			Content:    strings.Join(words[nextStart:nextEnd], " "),
		})
		if nextEnd == len(words) {
			break
		}
		start = AdvanceWindow(start, cfg.TargetTokens, cfg.OverlapTokens)
		ordinal++
	}
	return segments, nil
}
