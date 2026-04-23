package integration

import (
	"context"
	"os"
	"testing"

	"agent-memory/internal/retrieval"
	"agent-memory/internal/store"
)

func TestPostgresExecutorRoundTripsGroupsMembershipsAndBridges(t *testing.T) {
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

	group := retrieval.Group{ID: "group-1", Label: "project alpha", Kind: "project", CentroidRef: "seg-1"}
	group2 := retrieval.Group{ID: "group-2", Label: "project beta", Kind: "project", CentroidRef: "seg-2"}
	if err := repo.InsertGroup(group); err != nil {
		t.Fatalf("expected group insert, got %v", err)
	}
	if err := repo.InsertGroup(group2); err != nil {
		t.Fatalf("expected second group insert, got %v", err)
	}
	membership := retrieval.GroupMembership{GroupID: "group-1", RecordID: "rec-1", Role: "anchor"}
	if err := repo.InsertGroupMembership(membership); err != nil {
		t.Fatalf("expected group membership insert, got %v", err)
	}
	bridge := retrieval.GroupBridge{FromGroupID: "group-1", ToGroupID: "group-2", Reason: "semantic-neighbor", Weight: 0.75}
	if err := repo.InsertGroupBridge(bridge); err != nil {
		t.Fatalf("expected group bridge insert, got %v", err)
	}

	loadedGroup, err := repo.LoadGroup("group-1")
	if err != nil {
		t.Fatalf("expected group load, got %v", err)
	}
	if loadedGroup.Label != "project alpha" || loadedGroup.CentroidRef != "seg-1" {
		t.Fatalf("unexpected group %#v", loadedGroup)
	}

	memberships, err := repo.LoadGroupMemberships("group-1")
	if err != nil {
		t.Fatalf("expected membership load, got %v", err)
	}
	if len(memberships) != 1 || memberships[0].Role != "anchor" {
		t.Fatalf("unexpected memberships %#v", memberships)
	}

	bridges, err := repo.LoadGroupBridges("group-1")
	if err != nil {
		t.Fatalf("expected bridge load, got %v", err)
	}
	if len(bridges) != 1 || bridges[0].ToGroupID != "group-2" || bridges[0].Weight != 0.75 {
		t.Fatalf("unexpected bridges %#v", bridges)
	}
}
