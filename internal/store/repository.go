package store

import (
	"errors"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
)

var ErrMissingRepositoryConfig = errors.New("repository requires valid store config")
var ErrRecordNotFound = errors.New("record not found")

// Repository is the first persistence-facing boundary for canonical and derived data.
type Repository struct {
	Config   Config
	records  map[string]canonical.Record
	segments map[string][]retrieval.Segment
}

func NewRepository(cfg Config) (Repository, error) {
	if err := cfg.Validate(); err != nil {
		return Repository{}, ErrMissingRepositoryConfig
	}
	return Repository{
		Config:   cfg,
		records:  map[string]canonical.Record{},
		segments: map[string][]retrieval.Segment{},
	}, nil
}

func (r Repository) PrepareRecord(record canonical.Record) error {
	return record.Validate()
}

func (r Repository) PrepareSegment(segment retrieval.Segment) error {
	return segment.Validate()
}

func (r Repository) PrepareGroup(group retrieval.Group) error {
	return group.Validate()
}

func (r *Repository) InsertRecord(record canonical.Record) error {
	if err := r.PrepareRecord(record); err != nil {
		return err
	}
	r.records[string(record.ID)] = record
	return nil
}

func (r *Repository) InsertSegments(recordID string, segments []retrieval.Segment) error {
	if _, ok := r.records[recordID]; !ok {
		return ErrRecordNotFound
	}
	for _, segment := range segments {
		if err := r.PrepareSegment(segment); err != nil {
			return err
		}
		if segment.RecordID != recordID {
			return retrieval.ErrMissingRecordID
		}
	}
	r.segments[recordID] = append([]retrieval.Segment(nil), segments...)
	return nil
}

func (r Repository) LoadRecord(recordID string) (canonical.Record, error) {
	record, ok := r.records[recordID]
	if !ok {
		return canonical.Record{}, ErrRecordNotFound
	}
	return record, nil
}

func (r Repository) LoadSegments(recordID string) ([]retrieval.Segment, error) {
	if _, ok := r.records[recordID]; !ok {
		return nil, ErrRecordNotFound
	}
	return append([]retrieval.Segment(nil), r.segments[recordID]...), nil
}
