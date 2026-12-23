package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type TripUsecase interface {
	CreateTrip(ctx context.Context, in *CreateTripInput) (*TripOutput, error)
	GetTrip(ctx context.Context, in *GetTripInput) (*TripDetailOutput, error)
	QuickCreateTrip(ctx context.Context, in *QuickCreateTripInput) (*QuickCreateTripOutput, error)
	ListTrips(ctx context.Context, in *ListTripsInput) (*ListTripsOutput, error)
	ListDestinations(ctx context.Context, in *ListDestinationsInput) (*ListDestinationsOutput, error)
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
		// DestinationID optionally names the điểm đến the trip stays in.
		DestinationID string
		// InviteeIDs are the people picked in the form (UC-05-0002 3.1, 3.2).
		InviteeIDs []string
	}

	QuickCreateTripInput struct {
		CreatorID    string
		Prompt       string
		CreateAnyway bool
	}

	ListDestinationsInput struct{}

	ListDestinationsOutput struct {
		Choices []service.DestinationChoice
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
)

type tripUsecase struct {
	trips         service.TripService
	members       service.MemberService
	chat          service.MatrixService
	invites       service.InviteService
	notifications service.NotificationService
	covers        service.CoverService
	places        service.PlaceService
	settleTimeout time.Duration
}

func NewTripUsecase(trips service.TripService, members service.MemberService, chat service.MatrixService,
	invites service.InviteService, notifications service.NotificationService, covers service.CoverService,
	places service.PlaceService, settleTimeout time.Duration) TripUsecase {
	return &tripUsecase{trips: trips, members: members, chat: chat, invites: invites, notifications: notifications,
		covers: covers, places: places, settleTimeout: settleTimeout}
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
	if in.DestinationID != "" {
		if _, err := uuid.Parse(in.DestinationID); err != nil {
			return nil, model.InvalidFields{"destination_id": model.RuleInvalid}
		}
		if _, err := u.places.Destination(ctx, in.DestinationID); err != nil {
			if errors.Is(err, model.ErrNotFound) {
				return nil, model.InvalidFields{"destination_id": model.RuleInvalid}
			}
			return nil, err
		}
		draft.DestinationID = in.DestinationID
	}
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
	// The room exists now, so the trip is stored even if the caller has left.
	storing, cancel := settling(ctx, u.settleTimeout)
	defer cancel()
	trip, err := u.trips.Create(storing, draft, creatorID, roomID)
	if err != nil {
		u.dropUnusedRoom(ctx, roomID)
		return model.Trip{}, fmt.Errorf("store trip: %w", err)
	}
	members, err := u.members.List(storing, trip.GroupID)
	logSideEffect(ctx, err, "read the creator's name for the chat room")
	joinChat(ctx, u.chat, trip, members, creatorID)
	return trip, nil
}

// dropUnusedRoom deletes a room unless a stored trip may own it: a commit can succeed and still report an error.
func (u *tripUsecase) dropUnusedRoom(ctx context.Context, roomID string) {
	check, cancel := settling(ctx, u.settleTimeout)
	defer cancel()
	stored, err := u.trips.HasConversation(check, roomID)
	if err != nil {
		logSideEffect(ctx, fmt.Errorf("room %s: %w", roomID, err), "keep chat room, its trip may be stored")
		return
	}
	if !stored {
		logSideEffect(ctx, u.chat.DeleteRoom(ctx, roomID), "delete chat room of a trip not stored")
	}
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

// ListDestinations lists the điểm đến and their hotels so a member can choose one.
func (u *tripUsecase) ListDestinations(ctx context.Context, in *ListDestinationsInput) (*ListDestinationsOutput, error) {
	choices, err := u.places.Destinations(ctx)
	if err != nil {
		return nil, err
	}
	return &ListDestinationsOutput{Choices: choices}, nil
}

// EndTrip is UC-08-0006: it closes a chuyến đi in any state, expires its pending đề xuất điều chỉnh and tells the nhóm.
func (u *tripUsecase) EndTrip(ctx context.Context, in *TripActionInput) (*TripDetailOutput, error) {
	trip, role, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	if role != model.MemberLeader {
		return nil, model.ErrForbidden
	}
	// Read first: once the trip has ended, nothing may answer that it has not.
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	if err := u.trips.End(ctx, trip.ID); err != nil {
		return nil, err
	}
	// The message goes first, while the room still takes messages.
	logSideEffect(ctx, u.chat.SendNotice(ctx, chatRoom(trip), trip.ID+":ended",
		"Chuyến đi đã kết thúc. Hội thoại và lịch trình chuyển sang chỉ xem."), "tell chat room about ended trip")
	logSideEffect(ctx, u.chat.RoomClosed(ctx, trip.ConversationID), "close chat room")
	notify(ctx, u.notifications, memberIDs(members), model.NotificationEventTripEnded,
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
