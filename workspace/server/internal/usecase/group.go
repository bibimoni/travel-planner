package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// GroupUsecase is UC-03, the nhóm of one chuyến đi.
type GroupUsecase interface {
	EditTrip(ctx context.Context, in *EditTripInput) (*TripDetailOutput, error)
	ListMembers(ctx context.Context, in *TripActionInput) (*ListMembersOutput, error)
	LeaveTrip(ctx context.Context, in *TripActionInput) error
	RemoveMember(ctx context.Context, in *MemberActionInput) error
	ChangeRole(ctx context.Context, in *ChangeRoleInput) (*ListMembersOutput, error)
	HandOverLeader(ctx context.Context, in *MemberActionInput) (*ListMembersOutput, error)
	HandOverDeputy(ctx context.Context, in *MemberActionInput) (*ListMembersOutput, error)
	ArchiveTrip(ctx context.Context, in *TripActionInput) (*TripDetailOutput, error)
}

type (
	// EditTripInput leaves a nil field unchanged; Revision, when sent, is the version being edited.
	// Days are YYYY-MM-DD; both sent empty removes them.
	EditTripInput struct {
		UserID        string
		TripID        string
		Name          *string
		Description   *string
		Revision      string
		CoverURL      *string
		DestinationID *string
		StartDate     *string
		EndDate       *string
	}

	MemberActionInput struct {
		UserID   string
		TripID   string
		TargetID string
	}

	ChangeRoleInput struct {
		MemberActionInput
		Role string
	}

	ListMembersOutput struct{ Members []model.Member }
)

// departureHandler is what else must happen once someone is out of the nhóm.
type departureHandler interface {
	MemberDeparted(ctx context.Context, trip model.Trip, userID string)
}

type groupUsecase struct {
	trips         service.TripService
	members       service.MemberService
	chat          service.ChatService
	notifications service.NotificationService
	covers        service.CoverService
	places        service.PlaceService
	departures    departureHandler
}

func NewGroupUsecase(trips service.TripService, members service.MemberService, chat service.ChatService,
	notifications service.NotificationService, covers service.CoverService, places service.PlaceService, departures departureHandler) GroupUsecase {
	return &groupUsecase{trips: trips, members: members, chat: chat, notifications: notifications, covers: covers,
		places: places, departures: departures}
}

// EditTrip is UC-03-0001.
func (u *groupUsecase) EditTrip(ctx context.Context, in *EditTripInput) (*TripDetailOutput, error) {
	trip, role, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	switch {
	case !role.AtLeast(model.MemberDeputy):
		return nil, model.ErrForbidden
	case trip.ArchivedAt != nil:
		return nil, model.ErrTripArchived
	case in.Revision != "" && in.Revision != trip.Revision():
		return nil, model.ErrTripEditConflict
	}
	name, description := trip.Name, trip.Description
	if in.Name != nil {
		name = *in.Name
	}
	if in.Description != nil {
		description = *in.Description
	}
	draft, err := model.NewTripDraft(name, description)
	if err != nil {
		return nil, err
	}
	draft.CoverURL = trip.CoverURL
	if in.CoverURL != nil && *in.CoverURL != trip.CoverURL {
		if !u.covers.Valid(*in.CoverURL) {
			return nil, model.InvalidFields{"cover_url": model.RuleNotAllowed}
		}
		draft.CoverURL = *in.CoverURL
	}
	draft.DestinationID = trip.DestinationID
	if in.DestinationID != nil {
		next := strings.TrimSpace(*in.DestinationID)
		if next != "" {
			if _, err := uuid.Parse(next); err != nil {
				return nil, model.InvalidFields{"destination_id": model.RuleInvalid}
			}
			if _, err := u.places.Destination(ctx, next); err != nil {
				if errors.Is(err, model.ErrNotFound) {
					return nil, model.InvalidFields{"destination_id": model.RuleInvalid}
				}
				return nil, err
			}
		}
		if next != trip.DestinationID && trip.ScheduleID != "" {
			return nil, model.ErrTripDatesLocked
		}
		draft.DestinationID = next
	}
	draft, err = draft.WithDates(sentDay(in.StartDate, trip.StartDate), sentDay(in.EndDate, trip.EndDate))
	if err != nil {
		return nil, err
	}
	// A chốt lịch trình changes only through a đề xuất điều chỉnh (UC-08-0004), so its days stay.
	if trip.ScheduleID != "" && (day(draft.StartDate) != day(trip.StartDate) || day(draft.EndDate) != day(trip.EndDate)) {
		return nil, model.ErrTripDatesLocked
	}
	if err := u.trips.Update(ctx, trip, draft); err != nil {
		return nil, err
	}
	if draft.Name != trip.Name {
		logSideEffect(ctx, u.chat.RoomRenamed(ctx, trip.ConversationID, draft.Name), "rename chat room")
	}
	trip.Name, trip.Description, trip.CoverURL, trip.DestinationID = draft.Name, draft.Description, draft.CoverURL, draft.DestinationID
	trip.StartDate, trip.EndDate = draft.StartDate, draft.EndDate
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	return &TripDetailOutput{Trip: trip, Members: members, Role: role}, nil
}

// sentDay is the day as the edit leaves it: the one sent, else the stored one, "" for none.
func sentDay(sent *string, stored time.Time) string {
	if sent != nil {
		return *sent
	}
	return day(stored)
}

func day(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.Format(time.DateOnly)
}

// ListMembers is UC-03-0002: only name, avatar and role are shared.
func (u *groupUsecase) ListMembers(ctx context.Context, in *TripActionInput) (*ListMembersOutput, error) {
	trip, _, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	return u.list(ctx, trip)
}

func (u *groupUsecase) list(ctx context.Context, trip model.Trip) (*ListMembersOutput, error) {
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	return &ListMembersOutput{Members: members}, nil
}

// LeaveTrip is UC-03-0003.
func (u *groupUsecase) LeaveTrip(ctx context.Context, in *TripActionInput) error {
	trip, _, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return err
	}
	if err := u.members.Leave(ctx, trip.GroupID, in.UserID); err != nil {
		return err
	}
	logSideEffect(ctx, u.chat.MemberRemoved(ctx, trip.ConversationID, in.UserID), "leave chat room")
	u.departures.MemberDeparted(ctx, trip, in.UserID)
	return nil
}

func (u *groupUsecase) target(ctx context.Context, in *MemberActionInput) (model.Trip, error) {
	trip, _, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return model.Trip{}, err
	}
	parsed, err := uuid.Parse(in.TargetID)
	if err != nil {
		return model.Trip{}, model.InvalidFields{"user_id": model.RuleFormat}
	}
	in.TargetID = parsed.String()
	return trip, nil
}

// RemoveMember is UC-03-0004.
// shortcut: the ledger slice will add the người giữ quỹ handover here.
func (u *groupUsecase) RemoveMember(ctx context.Context, in *MemberActionInput) error {
	trip, err := u.target(ctx, in)
	if err != nil {
		return err
	}
	if err := u.members.Remove(ctx, trip.GroupID, in.UserID, in.TargetID); err != nil {
		return err
	}
	logSideEffect(ctx, u.chat.MemberRemoved(ctx, trip.ConversationID, in.TargetID), "remove from chat room")
	notify(ctx, u.notifications, []string{in.TargetID}, model.NotificationEventMemberRemoved,
		"Bạn đã bị loại khỏi chuyến đi", "Bạn không còn là thành viên của chuyến đi “"+trip.Name+"”.", "/trips")
	u.departures.MemberDeparted(ctx, trip, in.TargetID)
	return nil
}

// ChangeRole is UC-03-0005's promote and demote.
func (u *groupUsecase) ChangeRole(ctx context.Context, in *ChangeRoleInput) (*ListMembersOutput, error) {
	trip, err := u.target(ctx, &in.MemberActionInput)
	if err != nil {
		return nil, err
	}
	role := model.MemberRole(in.Role)
	changed, err := u.members.SetRole(ctx, trip.GroupID, in.UserID, in.TargetID, role)
	if err != nil {
		return nil, err
	}
	if changed {
		u.notifyRole(ctx, trip, in.TargetID, role)
	}
	return u.list(ctx, trip)
}

// HandOverLeader is UC-03-0005 1.1.
func (u *groupUsecase) HandOverLeader(ctx context.Context, in *MemberActionInput) (*ListMembersOutput, error) {
	return u.handOver(ctx, in, model.MemberLeader)
}

// HandOverDeputy is UC-03-0005 1.2.
func (u *groupUsecase) HandOverDeputy(ctx context.Context, in *MemberActionInput) (*ListMembersOutput, error) {
	return u.handOver(ctx, in, model.MemberDeputy)
}

func (u *groupUsecase) handOver(ctx context.Context, in *MemberActionInput, role model.MemberRole) (*ListMembersOutput, error) {
	trip, err := u.target(ctx, in)
	if err != nil {
		return nil, err
	}
	if err := u.members.HandOver(ctx, trip.GroupID, in.UserID, in.TargetID, role); err != nil {
		return nil, err
	}
	u.notifyRole(ctx, trip, in.TargetID, role)
	return u.list(ctx, trip)
}

var roleNames = map[model.MemberRole]string{
	model.MemberTraveler: "thành viên", model.MemberDeputy: "Phó nhóm", model.MemberLeader: "Trưởng nhóm",
}

func (u *groupUsecase) notifyRole(ctx context.Context, trip model.Trip, userID string, role model.MemberRole) {
	notify(ctx, u.notifications, []string{userID}, model.NotificationEventRoleChanged, "Vai trò của bạn đã thay đổi",
		"Bạn hiện là "+roleNames[role]+" của chuyến đi “"+trip.Name+"”.", tripLink(trip.ID))
}

// ArchiveTrip is UC-03-0006.
func (u *groupUsecase) ArchiveTrip(ctx context.Context, in *TripActionInput) (*TripDetailOutput, error) {
	trip, role, err := memberTrip(ctx, u.trips, u.members, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	if role != model.MemberLeader {
		return nil, model.ErrForbidden
	}
	if err := u.trips.Archive(ctx, trip.ID); err != nil {
		return nil, err
	}
	logSideEffect(ctx, u.chat.RoomClosed(ctx, trip.ConversationID), "close chat room")
	trip, err = u.trips.Get(ctx, trip.ID)
	if err != nil {
		return nil, err
	}
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	return &TripDetailOutput{Trip: trip, Members: members, Role: role}, nil
}
