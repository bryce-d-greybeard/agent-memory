package store

import "agent-memory/internal/retrieval"

func (r Repository) BuildFrontier(groupID string, vectorScore, recencyScore float64) ([]retrieval.FrontierEntry, error) {
	group, err := r.LoadGroup(groupID)
	if err != nil {
		return nil, err
	}
	bridges, err := r.LoadGroupBridges(groupID)
	if err != nil {
		return nil, err
	}
	entries := []retrieval.FrontierEntry{{
		CandidateID:     group.ID,
		Stage:           retrieval.StageGroupExpand,
		VectorScore:     vectorScore,
		StructuralScore: 1.0,
		RecencyScore:    recencyScore,
	}}
	entries[0].TotalScore = retrieval.ComputeTotalScore(entries[0])
	for _, bridge := range bridges {
		entry := retrieval.FrontierEntry{
			CandidateID:     bridge.ToGroupID,
			Stage:           retrieval.StageGroupExpand,
			VectorScore:     vectorScore,
			StructuralScore: bridge.Weight,
			RecencyScore:    recencyScore,
		}
		entry.TotalScore = retrieval.ComputeTotalScore(entry)
		entries = append(entries, entry)
	}
	return entries, nil
}

func (r Repository) RefineFrontierToMemberships(groupID string, vectorScore, recencyScore float64) ([]retrieval.FrontierEntry, error) {
	memberships, err := r.LoadGroupMemberships(groupID)
	if err != nil {
		return nil, err
	}
	entries := make([]retrieval.FrontierEntry, 0, len(memberships))
	for _, membership := range memberships {
		structural := 0.5
		if membership.Role == "anchor" {
			structural = 1.0
		}
		entry := retrieval.FrontierEntry{
			CandidateID:     membership.RecordID,
			Stage:           retrieval.StageFineRank,
			VectorScore:     vectorScore,
			StructuralScore: structural,
			RecencyScore:    recencyScore,
		}
		entry.TotalScore = retrieval.ComputeTotalScore(entry)
		entries = append(entries, entry)
	}
	return entries, nil
}
