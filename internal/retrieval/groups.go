package retrieval

import "errors"

var (
	ErrMissingGroupLabel     = errors.New("group requires label")
	ErrMissingMemberRecordID = errors.New("group membership requires record id")
	ErrMissingBridgeTarget   = errors.New("group bridge requires target group id")
)

// Group models a derived retrieval group persisted above canonical records.
type Group struct {
	ID          string
	Label       string
	Kind        string
	CentroidRef string
}

// GroupMembership maps a canonical record into a derived retrieval group.
type GroupMembership struct {
	GroupID  string
	RecordID string
	Role     string
}

// GroupBridge links two retrieval groups for frontier expansion.
type GroupBridge struct {
	FromGroupID string
	ToGroupID   string
	Reason      string
	Weight      float64
}

func (g Group) Validate() error {
	if g.ID == "" {
		return ErrMissingGroupID
	}
	if g.Label == "" {
		return ErrMissingGroupLabel
	}
	return nil
}

func (m GroupMembership) Validate() error {
	if m.GroupID == "" {
		return ErrMissingGroupID
	}
	if m.RecordID == "" {
		return ErrMissingMemberRecordID
	}
	return nil
}

func (b GroupBridge) Validate() error {
	if b.FromGroupID == "" {
		return ErrMissingGroupID
	}
	if b.ToGroupID == "" {
		return ErrMissingBridgeTarget
	}
	return nil
}
