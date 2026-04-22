package retrieval

import (
	"errors"
	"strings"

	"agent-memory/internal/canonical"
)

var ErrMissingRenderRecord = errors.New("render requires canonical record")
var ErrMissingRenderSegment = errors.New("render requires derived segment")

// RenderedText is the deterministic embedding input view for a derived retrieval unit.
type RenderedText struct {
	Body string
}

func RenderDerivedText(record canonical.Record, segment Segment) (RenderedText, error) {
	if record.ID == "" {
		return RenderedText{}, ErrMissingRenderRecord
	}
	if err := segment.Validate(); err != nil {
		return RenderedText{}, ErrMissingRenderSegment
	}
	lines := []string{
		"kind:" + string(record.Kind),
		"source_type:" + record.SourceType,
		"segment_scope:derived",
		segment.Content,
	}
	return RenderedText{Body: strings.Join(lines, "\n")}, nil
}
