package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// RequirementUsecase implements UC-05-0008 and UC-05-0009 through the same declaration.
type RequirementUsecase interface {
	SaveDeclaration(ctx context.Context, in *SaveDeclarationInput) (*DeclarationOutput, error)
	GetDeclaration(ctx context.Context, in *GetTripInput) (*DeclarationOutput, error)
	DeclarationStatuses(ctx context.Context, in *GetTripInput) (*DeclarationStatusOutput, error)
}

type MemberDeclarationStatus struct {
	Member model.Member
	// Status is empty when the member has not declared anything.
	Status model.RequirementStatus
	// Requirement holds only what the caller may read.
	Requirement *model.PersonalRequirement
}

type DeclarationStatusOutput struct {
	UserID  string
	Members []MemberDeclarationStatus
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
	members      service.MemberService
	matrix       service.MatrixService
}

func NewRequirementUsecase(trips service.TripService, requirements service.RequirementService,
	preferences service.PreferenceService, places service.PlaceService, members service.MemberService,
	matrix service.MatrixService) RequirementUsecase {
	return &requirementUsecase{trips: trips, requirements: requirements, preferences: preferences, places: places,
		members: members, matrix: matrix}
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
		if requirement, err = u.blank(ctx, in.UserID, in.TripID); err != nil {
			return nil, err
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
	if saved.Status == model.RequirementConfirmed {
		// The write is committed, so a chat failure is only logged.
		updated := found && current.Status == model.RequirementConfirmed
		logSideEffect(ctx, u.announce(ctx, trip, saved, updated), "announce declaration")
	}
	return &DeclarationOutput{Requirement: saved}, nil
}

func (u *requirementUsecase) blank(ctx context.Context, userID, tripID string) (model.PersonalRequirement, error) {
	profile, err := u.preferences.Get(ctx, userID)
	if err != nil {
		return model.PersonalRequirement{}, err
	}
	return model.PersonalRequirement{
		UserID: userID, TripID: tripID, Dates: []model.DateRange{},
		RequiredPlaceIDs: []string{}, PreferredPlaceIDs: []string{}, SharedFields: []string{},
		PlaceTypes: profile.PlaceTypes, Activities: profile.Activities, Avoid: profile.Avoid,
		TravelPace: profile.TravelPace, Status: model.RequirementDraft,
	}, nil
}

// GetDeclaration returns the caller's own declaration, or an unsaved draft.
func (u *requirementUsecase) GetDeclaration(ctx context.Context, in *GetTripInput) (*DeclarationOutput, error) {
	requirement, err := u.requirements.Get(ctx, in.UserID, in.TripID)
	if errors.Is(err, model.ErrNotFound) {
		requirement, err = u.blank(ctx, in.UserID, in.TripID)
	}
	if err != nil {
		return nil, err
	}
	return &DeclarationOutput{Requirement: requirement}, nil
}

// DeclarationStatuses is UC-05-0010, the extension of UC-03-0002 2.1.
func (u *requirementUsecase) DeclarationStatuses(ctx context.Context, in *GetTripInput) (*DeclarationStatusOutput, error) {
	trip, err := u.trips.Get(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	out := &DeclarationStatusOutput{UserID: in.UserID}
	for _, member := range members {
		requirement, err := u.requirements.Get(ctx, member.UserID, trip.ID)
		if err != nil && !errors.Is(err, model.ErrNotFound) {
			return nil, err
		}
		entry := MemberDeclarationStatus{Member: member, Status: requirement.Status}
		switch {
		case requirement.Status == "":
		case member.UserID == in.UserID:
			entry.Requirement = &requirement
		case requirement.Status == model.RequirementConfirmed:
			shared := sharedOnly(requirement)
			entry.Requirement = &shared
		}
		out.Members = append(out.Members, entry)
	}
	return out, nil
}

// announce tells the nhóm who declared or updated (UC-05-0009 step 6), never what they wrote.
func (u *requirementUsecase) announce(ctx context.Context, trip model.Trip, saved model.PersonalRequirement, updated bool) error {
	statuses, err := u.DeclarationStatuses(ctx, &GetTripInput{UserID: saved.UserID, TripID: trip.ID})
	if err != nil {
		return err
	}
	name, confirmed := "Một thành viên", 0
	for _, m := range statuses.Members {
		if m.Member.UserID == saved.UserID {
			name = m.Member.DisplayName
		}
		if m.Status == model.RequirementConfirmed {
			confirmed++
		}
	}
	room := service.MatrixRoom{ConversationID: trip.ConversationID, Name: trip.Name}
	eventID := fmt.Sprintf("%s:%s:declared:%d", trip.ID, saved.UserID, time.Now().UnixNano())
	body := fmt.Sprintf("%s đã xác nhận khai báo (%d/%d).", name, confirmed, len(statuses.Members))
	if updated {
		body = name + " đã cập nhật khai báo."
	}
	return u.matrix.SendNotice(ctx, room, eventID, body)
}

// sharedOnly keeps the fields their owner chose to show the group.
func sharedOnly(r model.PersonalRequirement) model.PersonalRequirement {
	out := model.PersonalRequirement{
		UserID: r.UserID, TripID: r.TripID, Status: r.Status, ConfirmedAt: r.ConfirmedAt,
		SharedFields: r.SharedFields, Dates: []model.DateRange{},
		RequiredPlaceIDs: []string{}, PreferredPlaceIDs: []string{},
		PlaceTypes: []string{}, Activities: []string{}, Avoid: []string{},
	}
	for _, field := range r.SharedFields {
		switch field {
		case "dates":
			out.Dates = r.Dates
		case "budget_max":
			out.BudgetMax = r.BudgetMax
		case "constraints":
			out.Constraints = r.Constraints
		case "condition":
			out.Condition = r.Condition
		case "required_place_ids":
			out.RequiredPlaceIDs = r.RequiredPlaceIDs
		case "preferred_place_ids":
			out.PreferredPlaceIDs = r.PreferredPlaceIDs
		case "place_types":
			out.PlaceTypes = r.PlaceTypes
		case "activities":
			out.Activities = r.Activities
		case "avoid":
			out.Avoid = r.Avoid
		case "travel_pace":
			out.TravelPace = r.TravelPace
		}
	}
	return out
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
