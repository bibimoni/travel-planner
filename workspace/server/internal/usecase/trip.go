package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type TripUsecase interface {
	CreateTrip(ctx context.Context, in *CreateTripInput) (*TripOutput, error)
	GetTrip(ctx context.Context, in *GetTripInput) (*TripDetailOutput, error)
	AddMember(ctx context.Context, in *AddMemberInput) (*AddMemberOutput, error)
	QuickCreateTrip(ctx context.Context, in *QuickCreateTripInput) (*QuickCreateTripOutput, error)
	ListTrips(ctx context.Context, in *ListTripsInput) (*ListTripsOutput, error)
	EndTrip(ctx context.Context, in *TripActionInput) (*TripDetailOutput, error)
}

type (
	CreateTripInput struct {
		CreatorID   string
		Name        string
		Description string
		CoverURL    string
		StartDate   string
		EndDate     string
		// InviteeIDs are the people picked in the form (UC-05-0002 3.1, 3.2).
		InviteeIDs []string
	}

	QuickCreateTripInput struct {
		CreatorID    string
		Prompt       string
		CreateAnyway bool
	}

	// QuickCreateTripOutput holds the new trip, or the one whose name the prompt matched.
	QuickCreateTripOutput struct {
		Trip     model.Trip
		Existing bool
	}

	ListTripsInput struct {
		UserID  string
		State   string
		Keyword string
	}

	ListTripsOutput struct{ Trips []model.TripSummary }

	// TripActionInput names the caller and the chuyến đi a command acts on.
	TripActionInput struct {
		UserID string
		TripID string
	}

	GetTripInput struct {
		UserID string
		TripID string
	}

	// AddMemberInput registers the person by user id or e-mail; the temporary
	// stand-in for slice 2's lời mời.
	AddMemberInput struct {
		TripID      string
		UserID      string
		OtherUserID string
		Email       string
	}

	TripOutput struct {
		Trip    model.Trip
		Members []model.Member
		// Invitations is nil when the form picked nobody.
		Invitations *model.InviteResult
	}

	TripDetailOutput struct {
		Trip    model.Trip
		Members []model.Member
		Role    model.MemberRole
	}

	AddMemberOutput struct {
		Member model.Member
	}
)

type tripUsecase struct {
	trips         service.TripService
	members       service.MemberService
	users         service.UserService
	chat          service.ChatService
	invites       service.InviteService
	notifications service.NotificationService
	covers        service.CoverService
}

func NewTripUsecase(trips service.TripService, members service.MemberService, users service.UserService, chat service.ChatService,
	invites service.InviteService, notifications service.NotificationService, covers service.CoverService) TripUsecase {
	return &tripUsecase{trips: trips, members: members, users: users, chat: chat, invites: invites, notifications: notifications, covers: covers}
}

// CreateTrip (UC-05-0002) validates first, then creates the group's Matrix room, then stores the
// trip with its creator as Trưởng nhóm: a nhóm never exists without its chuyến đi.
func (u *tripUsecase) CreateTrip(ctx context.Context, in *CreateTripInput) (*TripOutput, error) {
	draft, err := model.NewTripDraft(in.Name, in.Description)
	if err != nil {
		return nil, err
	}
	draft, err = draft.WithDates(in.StartDate, in.EndDate)
	if err != nil {
		return nil, err
	}
	if !u.covers.Valid(in.CoverURL) {
		return nil, model.InvalidFields{"cover_url": model.RuleNotAllowed}
	}
	draft.CoverURL = in.CoverURL
	var invitees []model.Person
	if len(in.InviteeIDs) > 0 {
		// Checked before anything is written, so a bad pick leaves no half-made trip.
		invitees, err = u.invites.Invitees(ctx, in.CreatorID, in.InviteeIDs)
		if err != nil {
			return nil, inviteeFieldsAs(err, "invitee_ids")
		}
	}
	trip, err := u.create(ctx, draft, in.CreatorID)
	if err != nil {
		return nil, err
	}
	out := &TripOutput{Trip: trip}
	if len(invitees) > 0 {
		result, err := u.invites.Invite(ctx, trip.GroupID, in.CreatorID, invitees)
		if err != nil {
			// The trip exists; the creator can invite again from its screen.
			logSideEffect(ctx, err, "invite from the create form")
		} else {
			notifyInvited(ctx, u.notifications, trip.Name, result)
			out.Invitations = &result
		}
	}
	return out, nil
}

func (u *tripUsecase) create(ctx context.Context, draft model.TripDraft, creatorID string) (model.Trip, error) {
	roomID, err := u.chat.CreateRoom(ctx, draft.Name)
	if err != nil {
		return model.Trip{}, fmt.Errorf("%w: create chat room: %w", model.ErrUnavailable, err)
	}
	trip, err := u.trips.Create(ctx, draft, creatorID, roomID)
	if err != nil {
		return model.Trip{}, fmt.Errorf("store trip: %w", err)
	}
	return trip, nil
}

// QuickCreateTrip (UC-05-0001) names a trip after what was typed. The client then sends the same
// text as the first system request, which runs as UC-05-0007.
func (u *tripUsecase) QuickCreateTrip(ctx context.Context, in *QuickCreateTripInput) (*QuickCreateTripOutput, error) {
	prompt := strings.TrimSpace(in.Prompt)
	if prompt == "" {
		return nil, model.InvalidFields{"prompt": model.RuleRequired}
	}
	if !in.CreateAnyway {
		mine, err := u.trips.List(ctx, in.CreatorID, "", "")
		if err != nil {
			return nil, err
		}
		for _, trip := range mine {
			if trip.ArchivedAt == nil && strings.EqualFold(trip.Name, prompt) {
				return &QuickCreateTripOutput{Trip: trip.Trip, Existing: true}, nil
			}
		}
	}
	name, _, _ := strings.Cut(prompt, "\n")
	if runes := []rune(name); len(runes) > model.MaxTripNameLen {
		name = string(runes[:model.MaxTripNameLen])
	}
	draft, err := model.NewTripDraft(name, "")
	if err != nil {
		return nil, err
	}
	trip, err := u.create(ctx, draft, in.CreatorID)
	if err != nil {
		return nil, err
	}
	return &QuickCreateTripOutput{Trip: trip}, nil
}

// ListTrips (UC-05-0003) lists only the trips the caller belongs to now.
func (u *tripUsecase) ListTrips(ctx context.Context, in *ListTripsInput) (*ListTripsOutput, error) {
	state, err := model.ParseTripState(in.State)
	if err != nil {
		return nil, err
	}
	trips, err := u.trips.List(ctx, in.UserID, state, strings.TrimSpace(in.Keyword))
	if err != nil {
		return nil, err
	}
	return &ListTripsOutput{Trips: trips}, nil
}

// EndTrip closes a chuyến đi in any state (kết thúc chuyến đi); every member is told.
func (u *tripUsecase) EndTrip(ctx context.Context, in *TripActionInput) (*TripDetailOutput, error) {
	trip, role, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	if role != model.MemberLeader {
		return nil, model.ErrForbidden
	}
	if err := u.trips.End(ctx, trip.ID); err != nil {
		return nil, err
	}
	logSideEffect(ctx, u.chat.RoomClosed(ctx, trip.ConversationID), "close chat room")
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	recipients := make([]string, 0, len(members))
	for _, member := range members {
		recipients = append(recipients, member.UserID)
	}
	notify(ctx, u.notifications, recipients, model.NotificationEventTripEnded,
		"Chuyến đi đã kết thúc", "Chuyến đi “"+trip.Name+"” đã kết thúc.", tripLink(trip.ID))
	trip.Status = model.TripEnded
	return &TripDetailOutput{Trip: trip, Members: members, Role: role}, nil
}

// GetTrip lets a member see the trip with its nhóm; a non-member gets TRIP_NOT_FOUND,
// so a private chuyến đi never reveals that it exists.
func (u *tripUsecase) GetTrip(ctx context.Context, in *GetTripInput) (*TripDetailOutput, error) {
	trip, err := u.trips.Get(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	role, err := u.members.TripRole(ctx, trip.ID, in.UserID)
	if errors.Is(err, model.ErrNotFound) {
		return nil, model.ErrTripNotFound
	}
	if err != nil {
		return nil, err
	}
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	return &TripDetailOutput{Trip: trip, Members: members, Role: role}, nil
}

// AddMember temporarily lets the Trưởng nhóm add a person by user id or e-mail.
// shortcut: no lời mời, no notification, no role choice; slice 2 replaces this endpoint.
func (u *tripUsecase) AddMember(ctx context.Context, in *AddMemberInput) (*AddMemberOutput, error) {
	trip, err := u.trips.Get(ctx, in.TripID)
	if err != nil {
		return nil, err
	}
	role, err := u.members.TripRole(ctx, trip.ID, in.UserID)
	if errors.Is(err, model.ErrNotFound) {
		return nil, model.ErrTripNotFound
	}
	if err != nil {
		return nil, err
	}
	if role != model.MemberLeader {
		return nil, model.ErrForbidden
	}
	if trip.Status == model.TripEnded {
		return nil, model.ErrTripEnded
	}
	userID, err := u.resolvePerson(ctx, in)
	if err != nil {
		return nil, err
	}
	member, err := u.members.Add(ctx, trip.GroupID, userID)
	if errors.Is(err, model.ErrConflict) {
		return nil, model.ErrCannotAddMember
	}
	if err != nil {
		return nil, err
	}
	logSideEffect(ctx, u.chat.MemberJoined(ctx, trip.ConversationID, userID), "join chat room")
	return &AddMemberOutput{Member: member}, nil
}

func (u *tripUsecase) resolvePerson(ctx context.Context, in *AddMemberInput) (string, error) {
	if in.Email != "" {
		user, err := u.users.ByEmail(ctx, in.Email)
		if errors.Is(err, model.ErrNotFound) {
			return "", model.InvalidFields{"email": model.RuleInvalid}
		}
		if err != nil {
			return "", err
		}
		return user.ID, nil
	}
	if in.OtherUserID == "" {
		return "", model.InvalidFields{"user_id": model.RuleRequired}
	}
	if _, err := uuid.Parse(in.OtherUserID); err != nil {
		return "", model.InvalidFields{"user_id": model.RuleFormat}
	}
	if _, err := u.users.ByID(ctx, in.OtherUserID); err != nil {
		return "", fmt.Errorf("find member %s: %w", in.OtherUserID, err)
	}
	return in.OtherUserID, nil
}
