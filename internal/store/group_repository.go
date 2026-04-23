package store

import "agent-memory/internal/retrieval"

func (r Repository) InsertGroup(group retrieval.Group) error {
	if err := r.PrepareGroup(group); err != nil {
		return err
	}
	if r.Executor == nil {
		return ErrMissingExecutor
	}
	return r.Executor.Exec(ExecCommand{
		SQL:  "INSERT INTO retrieval_groups (group_id, label, group_kind, centroid_ref) VALUES (?, ?, ?, ?)",
		Args: []any{group.ID, group.Label, group.Kind, group.CentroidRef},
	})
}

func (r Repository) InsertGroupMembership(membership retrieval.GroupMembership) error {
	if err := membership.Validate(); err != nil {
		return err
	}
	if r.Executor == nil {
		return ErrMissingExecutor
	}
	return r.Executor.Exec(ExecCommand{
		SQL:  "INSERT INTO group_memberships (group_id, record_id, role) VALUES (?, ?, ?)",
		Args: []any{membership.GroupID, membership.RecordID, membership.Role},
	})
}

func (r Repository) LoadGroup(groupID string) (retrieval.Group, error) {
	if r.Executor == nil {
		return retrieval.Group{}, ErrMissingExecutor
	}
	row, err := r.Executor.QueryOne(ExecCommand{
		SQL:  "SELECT group_id, label, group_kind, centroid_ref FROM retrieval_groups WHERE group_id = ?",
		Args: []any{groupID},
	})
	if err != nil {
		return retrieval.Group{}, err
	}
	if row == nil {
		return retrieval.Group{}, ErrRecordNotFound
	}
	return retrieval.Group{
		ID:          row["group_id"].(string),
		Label:       row["label"].(string),
		Kind:        row["group_kind"].(string),
		CentroidRef: row["centroid_ref"].(string),
	}, nil
}

func (r Repository) LoadGroupMemberships(groupID string) ([]retrieval.GroupMembership, error) {
	if r.Executor == nil {
		return nil, ErrMissingExecutor
	}
	rows, err := r.Executor.QueryMany(ExecCommand{
		SQL:  "SELECT group_id, record_id, role FROM group_memberships WHERE group_id = ? ORDER BY record_id ASC",
		Args: []any{groupID},
	})
	if err != nil {
		return nil, err
	}
	memberships := make([]retrieval.GroupMembership, 0, len(rows))
	for _, row := range rows {
		memberships = append(memberships, retrieval.GroupMembership{
			GroupID:  row["group_id"].(string),
			RecordID: row["record_id"].(string),
			Role:     row["role"].(string),
		})
	}
	return memberships, nil
}
