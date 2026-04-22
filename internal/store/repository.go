package store

import (
	"errors"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
)

var ErrMissingRepositoryConfig = errors.New("repository requires valid store config")

// Repository is the first persistence-facing boundary for canonical and derived data.
type Repository struct {
	Config Config
}

func NewRepository(cfg Config) (Repository, error) {
	if err := cfg.Validate(); err != nil {
		return Repository{}, ErrMissingRepositoryConfig
	}
	return Repository{Config: cfg}, nil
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
