package testkit

import "agent-memory/internal/store"

// RecordingExecutor captures SQL commands and serves canned query results for repository tests.
type RecordingExecutor struct {
	Execs      []store.ExecCommand
	QueryOneFn func(store.ExecCommand) (map[string]any, error)
	QueryManyFn func(store.ExecCommand) ([]map[string]any, error)
}

func (r *RecordingExecutor) Exec(cmd store.ExecCommand) error {
	r.Execs = append(r.Execs, cmd)
	return nil
}

func (r *RecordingExecutor) QueryOne(cmd store.ExecCommand) (map[string]any, error) {
	if r.QueryOneFn != nil {
		return r.QueryOneFn(cmd)
	}
	return nil, nil
}

func (r *RecordingExecutor) QueryMany(cmd store.ExecCommand) ([]map[string]any, error) {
	if r.QueryManyFn != nil {
		return r.QueryManyFn(cmd)
	}
	return nil, nil
}
