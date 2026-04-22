package store

import "errors"

var (
	ErrMissingRecordTable  = errors.New("schema requires canonical record table")
	ErrMissingSegmentTable = errors.New("schema requires derived segment table")
)

// Table describes one persistence table in the embedded Postgres schema.
type Table struct {
	Name string
}

// Schema describes the minimum canonical-plus-derived persistence layout.
type Schema struct {
	RecordTable  Table
	SegmentTable Table
}

func (s Schema) Validate() error {
	if s.RecordTable.Name == "" {
		return ErrMissingRecordTable
	}
	if s.SegmentTable.Name == "" {
		return ErrMissingSegmentTable
	}
	return nil
}
