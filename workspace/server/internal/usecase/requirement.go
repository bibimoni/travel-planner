package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// RequirementUsecase implements UC-05-0008 and UC-05-0009 through the same declaration.
type RequirementUsecase interface {
	SaveDeclaration(ctx context.Context, in *SaveDeclarationInput) (*DeclarationOutput, error)
}

type DeclarationDateInput struct {
	StartDate string
	EndDate   string
}

type SaveDeclarationInput struct {
	UserID            string
	TripID            string
	Dates             *[]DeclarationDateInput
	BudgetMaxSet      bool
	BudgetMax         *int64
	Constraints       *string
	Condition         *string
	RequiredPlaceIDs  *[]string
	PreferredPlaceIDs *[]string
	SharedFields      *[]string
	Status            *string
}

type DeclarationOutput struct{ Requirement model.PersonalRequirement }

type requirementUsecase struct {
	trips        service.TripService
	requirements service.RequirementService
	preferences  service.PreferenceService
	places       service.PlaceService
}

func NewRequirementUsecase(trips service.TripService, requirements service.RequirementService,
	preferences service.PreferenceService, places service.PlaceService) RequirementUsecase {
	return &requirementUsecase{trips: trips, requirements: requirements, preferences: preferences, places: places}
}

func (u *requirementUsecase) SaveDeclaration(ctx context.Context, in *SaveDeclarationInput) (*DeclarationOutput, error) {
	trip, err := u.trips.Get(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	if trip.Status == model.TripEnded || trip.ArchivedAt != nil {
		return nil, model.ErrTripEnded
	}
	current, err := u.requirements.Get(ctx, in.UserID, in.TripID)
	found := err == nil
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return nil, err
	}
	requirement := current
	if !found {
		profile, err := u.preferences.Get(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		requirement = model.PersonalRequirement{
			UserID: in.UserID, TripID: in.TripID, Dates: []model.DateRange{},
			RequiredPlaceIDs: []string{}, PreferredPlaceIDs: []string{}, SharedFields: []string{},
			PlaceTypes: profile.PlaceTypes, Activities: profile.Activities, Avoid: profile.Avoid,
			TravelPace: profile.TravelPace, Status: model.RequirementDraft,
		}
	}
	if in.Dates != nil {
		dates, err := declarationDates(*in.Dates)
		if err != nil {
			return nil, err
		}
		requirement.Dates = dates
	}
	if in.BudgetMaxSet {
		requirement.BudgetMax = in.BudgetMax
	}
	if in.Constraints != nil {
		requirement.Constraints = *in.Constraints
	}
	if in.Condition != nil {
		requirement.Condition = *in.Condition
	}
	if in.RequiredPlaceIDs != nil {
		requirement.RequiredPlaceIDs = *in.RequiredPlaceIDs
	}
	if in.PreferredPlaceIDs != nil {
		requirement.PreferredPlaceIDs = *in.PreferredPlaceIDs
	}
	if in.SharedFields != nil {
		requirement.SharedFields = *in.SharedFields
	}
	if in.Status != nil {
		requirement.Status = model.RequirementStatus(*in.Status)
	}
	if requirement.Status == model.RequirementConfirmed {
		if !found || current.Status != model.RequirementConfirmed {
			now := time.Now()
			requirement.ConfirmedAt = &now
		}
	} else {
		requirement.ConfirmedAt = nil
	}
	if err := u.validatePlaces(ctx, &requirement); err != nil {
		return nil, err
	}
	saved, err := u.requirements.Save(ctx, requirement)
	if err != nil {
		return nil, err
	}
	return &DeclarationOutput{Requirement: saved}, nil
}

func declarationDates(input []DeclarationDateInput) ([]model.DateRange, error) {
	dates := make([]model.DateRange, 0, len(input))
	for _, span := range input {
		start, startErr := time.Parse(time.DateOnly, span.StartDate)
		end, endErr := time.Parse(time.DateOnly, span.EndDate)
		if startErr != nil || endErr != nil || end.Before(start) {
			return nil, model.InvalidFields{"dates": model.RuleInvalid}
		}
		dates = append(dates, model.DateRange{StartDate: start, EndDate: end})
	}
	return dates, nil
}

func (u *requirementUsecase) validatePlaces(ctx context.Context, requirement *model.PersonalRequirement) error {
	fields := model.InvalidFields{}
	for _, id := range requirement.RequiredPlaceIDs {
		if _, err := uuid.Parse(id); err != nil {
			fields["required_place_ids"] = model.RuleInvalid
		}
	}
	for _, id := range requirement.PreferredPlaceIDs {
		if _, err := uuid.Parse(id); err != nil {
			fields["preferred_place_ids"] = model.RuleInvalid
		}
	}
	if len(fields) > 0 {
		return fields
	}
	if len(requirement.RequiredPlaceIDs)+len(requirement.PreferredPlaceIDs) == 0 {
		return nil
	}
	choices, err := u.places.Choices(ctx)
	if err != nil {
		return err
	}
	available := map[string]bool{}
	for _, choice := range choices {
		available[choice.ID] = true
	}
	canonical := func(ids []string, field string) []string {
		result := make([]string, 0, len(ids))
		for _, id := range ids {
			parsed, _ := uuid.Parse(id)
			id = parsed.String()
			if !available[id] {
				fields[field] = model.RuleInvalid
			}
			result = append(result, id)
		}
		return result
	}
	requirement.RequiredPlaceIDs = canonical(requirement.RequiredPlaceIDs, "required_place_ids")
	requirement.PreferredPlaceIDs = canonical(requirement.PreferredPlaceIDs, "preferred_place_ids")
	required := map[string]bool{}
	for _, id := range requirement.RequiredPlaceIDs {
		required[id] = true
	}
	for _, id := range requirement.PreferredPlaceIDs {
		if required[id] {
			fields["preferred_place_ids"] = model.RuleInvalid
			break
		}
	}
	if len(fields) > 0 {
		return fields
	}
	return nil
}
