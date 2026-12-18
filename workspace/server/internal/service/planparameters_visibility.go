package service

import "slices"

// VisibleTo is what a person may read: their own values, and only what others shared.
// The planner keeps using the full parameters.
func (p PlanParameters) VisibleTo(userID string) PlanParameters {
	members := make([]PlanParameterMember, len(p.Members))
	shared := map[string]bool{userID: true}
	for i, member := range p.Members {
		members[i] = member
		if member.UserID == userID {
			continue
		}
		shared[member.UserID] = slices.Contains(member.SharedFields, "condition")
		fields := map[string]PlanParameterValue{}
		for name, value := range member.Fields {
			if slices.Contains(member.SharedFields, name) {
				fields[name] = value
			}
		}
		notes := []PlanParameterNote{}
		for _, note := range member.Notes {
			// The processing notice holds no personal text.
			if note.Field == "preference_processing" || slices.Contains(member.SharedFields, note.Field) {
				notes = append(notes, note)
			}
		}
		members[i].Fields, members[i].Notes = fields, notes
	}
	conditions := []PlanCondition{}
	for _, condition := range p.Conditions {
		if shared[condition.MemberID] {
			conditions = append(conditions, condition)
		}
	}
	p.Members, p.Conditions = members, conditions
	return p
}
