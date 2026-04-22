package retrieval

import "errors"

var (
	ErrMissingSegmentID  = errors.New("segment requires id")
	ErrMissingRecordID   = errors.New("segment requires canonical record id")
	ErrMissingSegmentText = errors.New("segment requires content")
)

// Segment is a derived retrieval slice built from a canonical record.
type Segment struct {
	ID         string
	RecordID   string
	Ordinal    int
	TokenStart int
	TokenEnd   int
	Content    string
}

func (s Segment) Validate() error {
	if s.ID == "" {
		return ErrMissingSegmentID
	}
	if s.RecordID == "" {
		return ErrMissingRecordID
	}
	if s.Content == "" {
		return ErrMissingSegmentText
	}
	return nil
}
