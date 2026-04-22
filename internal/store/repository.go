package store

import (
	"errors"
	"fmt"

	"agent-memory/internal/canonical"
	"agent-memory/internal/retrieval"
)

var ErrMissingRepositoryConfig = errors.New("repository requires valid store config")
var ErrRecordNotFound = errors.New("record not found")
var ErrMissingExecutor = errors.New("repository requires sql executor")

// ExecCommand describes one SQL statement plus ordered arguments.
type ExecCommand struct {
	SQL  string
	Args []any
}

// Executor is the minimal SQL-facing boundary for repository operations.
type Executor interface {
	Exec(cmd ExecCommand) error
	QueryOne(cmd ExecCommand) (map[string]any, error)
	QueryMany(cmd ExecCommand) ([]map[string]any, error)
}

// Repository is the persistence-facing boundary for canonical and derived data.
type Repository struct {
	Config   Config
	Executor Executor
}

func NewRepository(cfg Config) (Repository, error) {
	if err := cfg.Validate(); err != nil {
		return Repository{}, ErrMissingRepositoryConfig
	}
	return Repository{Config: cfg}, nil
}

func (r Repository) WithExecutor(exec Executor) (Repository, error) {
	if exec == nil {
		return Repository{}, ErrMissingExecutor
	}
	r.Executor = exec
	return r, nil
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

func (r Repository) InsertRecord(record canonical.Record) error {
	if err := r.PrepareRecord(record); err != nil {
		return err
	}
	if r.Executor == nil {
		return ErrMissingExecutor
	}
	return r.Executor.Exec(ExecCommand{
		SQL: "INSERT INTO canonical_records (record_id, record_kind, source_id, source_type, content, provenance_origin, provenance_trace, metadata_json, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		Args: []any{record.ID, record.Kind, record.SourceID, record.SourceType, record.Content, record.Provenance.Origin, record.Provenance.Trace, "{}", record.CreatedAt, record.UpdatedAt},
	})
}

func (r Repository) InsertSegments(recordID string, segments []retrieval.Segment) error {
	if r.Executor == nil {
		return ErrMissingExecutor
	}
	for _, segment := range segments {
		if err := r.PrepareSegment(segment); err != nil {
			return err
		}
		if segment.RecordID != recordID {
			return retrieval.ErrMissingRecordID
		}
		if err := r.Executor.Exec(ExecCommand{
			SQL: "INSERT INTO derived_segments (segment_id, record_id, ordinal, token_start, token_end, content) VALUES (?, ?, ?, ?, ?, ?)",
			Args: []any{segment.ID, segment.RecordID, segment.Ordinal, segment.TokenStart, segment.TokenEnd, segment.Content},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r Repository) LoadRecord(recordID string) (canonical.Record, error) {
	if r.Executor == nil {
		return canonical.Record{}, ErrMissingExecutor
	}
	row, err := r.Executor.QueryOne(ExecCommand{
		SQL:  "SELECT record_id, record_kind, source_id, source_type, content, provenance_origin, provenance_trace, created_at, updated_at FROM canonical_records WHERE record_id = ?",
		Args: []any{recordID},
	})
	if err != nil {
		return canonical.Record{}, err
	}
	if row == nil {
		return canonical.Record{}, ErrRecordNotFound
	}
	return canonical.Record{
		ID:         canonical.RecordID(fmt.Sprint(row["record_id"])),
		Kind:       canonical.RecordKind(fmt.Sprint(row["record_kind"])),
		SourceID:   canonical.SourceID(fmt.Sprint(row["source_id"])),
		SourceType: fmt.Sprint(row["source_type"]),
		Content:    fmt.Sprint(row["content"]),
		Provenance: canonical.Provenance{Origin: fmt.Sprint(row["provenance_origin"]), Trace: fmt.Sprint(row["provenance_trace"])},
		CreatedAt:  fmt.Sprint(row["created_at"]),
		UpdatedAt:  fmt.Sprint(row["updated_at"]),
	}, nil
}

func (r Repository) LoadSegments(recordID string) ([]retrieval.Segment, error) {
	if r.Executor == nil {
		return nil, ErrMissingExecutor
	}
	rows, err := r.Executor.QueryMany(ExecCommand{
		SQL:  "SELECT segment_id, record_id, ordinal, token_start, token_end, content FROM derived_segments WHERE record_id = ? ORDER BY ordinal ASC",
		Args: []any{recordID},
	})
	if err != nil {
		return nil, err
	}
	segments := make([]retrieval.Segment, 0, len(rows))
	for _, row := range rows {
		segments = append(segments, retrieval.Segment{
			ID:         fmt.Sprint(row["segment_id"]),
			RecordID:   fmt.Sprint(row["record_id"]),
			Ordinal:    row["ordinal"].(int),
			TokenStart: row["token_start"].(int),
			TokenEnd:   row["token_end"].(int),
			Content:    fmt.Sprint(row["content"]),
		})
	}
	return segments, nil
}
