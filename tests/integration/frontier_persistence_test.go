package integration

import (
	"context"
	"os"
	"testing"

	"agent-memory/internal/retrieval"
	"agent-memory/internal/store"
)

func TestPostgresExecutorBuildsFrontierFromStoredGroupsAndBridges(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("embedded postgres initdb cannot run as root")
	}
	ctx := context.Background()
	exec, err := store.NewPostgresExecutor(ctx, store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected embedded postgres executor, got %v", err)
	}
	defer func() { _ = exec.Close(ctx) }()

	if err := store.ApplyMigrations(exec, store.DefaultMigrationSet()); err != nil {
		t.Fatalf("expected migration apply, got %v", err)
	}

	base, err := store.NewRepository(store.Config{DSN: "postgres://embedded"})
	if err != nil {
		t.Fatalf("expected repository construction, got %v", err)
	}
	repo, err := base.WithExecutor(exec)
	if err != nil {
		t.Fatalf("expected executor binding, got %v", err)
	}

	if err := repo.InsertGroup(retrieval.Group{ID: "group-1", Label: "project alpha", Kind: "project", CentroidRef: "seg-1"}); err != nil {
		t.Fatalf("expected group insert, got %v", err)
	}
	if err := repo.InsertGroup(retrieval.Group{ID: "group-2", Label: "project beta", Kind: "project", CentroidRef: "seg-2"}); err != nil {
		t.Fatalf("expected group insert, got %v", err)
	}
	if err := repo.InsertGroupMembership(retrieval.GroupMembership{GroupID: "group-1", RecordID: "rec-1", Role: "anchor"}); err != nil {
		t.Fatalf("expected membership insert, got %v", err)
	}
	if err := repo.InsertGroupMembership(retrieval.GroupMembership{GroupID: "group-1", RecordID: "rec-2", Role: "support"}); err != nil {
		t.Fatalf("expected membership insert, got %v", err)
	}
	if err := repo.InsertGroupBridge(retrieval.GroupBridge{FromGroupID: "group-1", ToGroupID: "group-2", Reason: "semantic-neighbor", Weight: 0.75}); err != nil {
		t.Fatalf("expected bridge insert, got %v", err)
	}

	frontier, err := repo.BuildFrontier("group-1", 0.6, 0.1)
	if err != nil {
		t.Fatalf("expected frontier build, got %v", err)
	}
	if len(frontier) != 2 {
		t.Fatalf("expected 2 frontier entries, got %#v", frontier)
	}
	if frontier[0].CandidateID != "group-1" || frontier[0].TotalScore != 1.7 {
		t.Fatalf("unexpected seed frontier %#v", frontier[0])
	}
	if frontier[1].CandidateID != "group-2" || frontier[1].TotalScore != 1.45 {
		t.Fatalf("unexpected bridge frontier %#v", frontier[1])
	}

	refined, err := repo.RefineFrontierToMemberships("group-1", 0.6, 0.1)
	if err != nil {
		t.Fatalf("expected frontier refinement, got %v", err)
	}
	if len(refined) != 2 {
		t.Fatalf("expected 2 refined entries, got %#v", refined)
	}
	if refined[0].CandidateID != "rec-1" || refined[0].Stage != retrieval.StageFineRank || refined[0].TotalScore != 1.7 {
		t.Fatalf("unexpected anchor refinement %#v", refined[0])
	}
	if refined[1].CandidateID != "rec-2" || refined[1].TotalScore != 1.2 {
		t.Fatalf("unexpected support refinement %#v", refined[1])
	}
}
