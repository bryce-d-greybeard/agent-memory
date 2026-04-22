package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/retrieval"
)

func TestGroupPersistenceContractRequiresGroupLabel(t *testing.T) {
	err := (retrieval.Group{ID: "g1"}).Validate()
	if !errors.Is(err, retrieval.ErrMissingGroupLabel) {
		t.Fatalf("expected missing group label error, got %v", err)
	}
}

func TestGroupPersistenceContractRequiresMemberRecordID(t *testing.T) {
	err := (retrieval.GroupMembership{GroupID: "g1"}).Validate()
	if !errors.Is(err, retrieval.ErrMissingMemberRecordID) {
		t.Fatalf("expected missing member record id error, got %v", err)
	}
}

func TestGroupPersistenceContractRequiresBridgeTarget(t *testing.T) {
	err := (retrieval.GroupBridge{FromGroupID: "g1"}).Validate()
	if !errors.Is(err, retrieval.ErrMissingBridgeTarget) {
		t.Fatalf("expected missing bridge target error, got %v", err)
	}
}
