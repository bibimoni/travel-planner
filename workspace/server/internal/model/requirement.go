package model

import (
	"slices"
	"time"
)

// RequirementStatus mirrors requirement_status in migrations/.
type RequirementStatus string

const (
	RequirementDraft     RequirementStatus = "draft"
	RequirementConfirmed RequirementStatus = "confirmed"
)

// DateRange is one inclusive availability span in a personal declaration.
type DateRange struct {
	StartDate time.Time
	EndDate   time.Time
}

// PersonalRequirement is one member's declaration for one chuyến đi.
type PersonalRequirement struct {
	UserID            string
	TripID            string
	Dates             []DateRange
	BudgetMax         *int64
	Constraints       string
	Condition         string
	RequiredPlaceIDs  []string
	PreferredPlaceIDs []string
	SharedFields      []string
	PlaceTypes        []string
	Activities        []string
	Avoid             []string
	TravelPace        string
	Status            RequirementStatus
	ConfirmedAt       *time.Time
}

var sharedRequirementFields = []string{
	"dates", "budget_max", "constraints", "condition", "required_place_ids",
	"preferred_place_ids", "place_types", "activities", "avoid", "travel_pace",
}

// Validate checks a merged declaration before any row is replaced.
func (r PersonalRequirement) Validate() error {
	fields := InvalidFields{}
	if r.BudgetMax != nil && *r.BudgetMax < 0 {
		fields["budget_max"] = RuleInvalid
	}
	for _, span := range r.Dates {
		if span.StartDate.IsZero() || span.EndDate.IsZero() || span.EndDate.Before(span.StartDate) {
			fields["dates"] = RuleInvalid
			break
		}
	}
	if r.Status != RequirementDraft && r.Status != RequirementConfirmed {
		fields["status"] = RuleNotAllowed
	}
	for _, field := range r.SharedFields {
		if !slices.Contains(sharedRequirementFields, field) {
			fields["shared_fields"] = RuleNotAllowed
			break
		}
	}
	if len(fields) > 0 {
		return fields
	}
	return nil
}
