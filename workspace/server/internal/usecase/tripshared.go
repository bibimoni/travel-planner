package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// memberTrip loads a trip for one of its members; anyone else learns nothing about it.
func memberTrip(ctx context.Context, trips service.TripService, members service.MemberService, tripID, userID string) (model.Trip, model.MemberRole, error) {
	trip, err := trips.Get(ctx, tripID)
	if err != nil {
		return model.Trip{}, "", err
	}
	role, err := members.TripRole(ctx, trip.ID, userID)
	if errors.Is(err, model.ErrNotFound) {
		return model.Trip{}, "", model.ErrTripNotFound
	}
	if err != nil {
		return model.Trip{}, "", err
	}
	return trip, role, nil
}

// logSideEffect records a failure that must not undo an already committed change.
func logSideEffect(ctx context.Context, err error, what string) {
	if err != nil {
		logger.Get(ctx).Error().Err(err).Msg(what)
	}
}

// chatRoom is the hội thoại as its chuyến đi wants it.
func chatRoom(trip model.Trip) service.MatrixRoom {
	return service.MatrixRoom{
		ConversationID: trip.ConversationID, Name: trip.Name,
		ReadOnly: trip.ArchivedAt != nil || trip.Status == model.TripEnded,
	}
}

// joinChat puts a new member in the room after the commit. Without the member list they still join, under
// the name Matrix already has.
func joinChat(ctx context.Context, chat service.ChatService, trip model.Trip, members []model.Member, userID string) {
	joining := service.ChatMember{UserID: userID}
	for _, member := range members {
		if member.UserID == userID {
			joining.DisplayName = member.DisplayName
		}
	}
	logSideEffect(ctx, chat.MemberJoined(ctx, trip.ConversationID, joining), "join chat room")
}

// settling gives work that must finish after the caller has left its own time limit.
func settling(ctx context.Context, limit time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), limit)
}

// leaveIfRemoved takes out of the room a person whose stint ended while they were still being put in: the
// removal found nobody there to take out.
func leaveIfRemoved(ctx context.Context, members service.MemberService, chat service.ChatService, trip model.Trip, userID string) (removed bool, err error) {
	_, err = members.TripRole(ctx, trip.ID, userID)
	if !errors.Is(err, model.ErrNotFound) {
		return false, err
	}
	return true, chat.MemberRemoved(ctx, trip.ConversationID, userID)
}

const checkAgain = "take out of chat room if no longer a member"

// pushName shows the person's current display name in the chat.
func pushName(ctx context.Context, chat service.ChatService, user model.User) {
	logSideEffect(ctx, chat.SetProfileName(ctx, service.ChatMember{UserID: user.ID, DisplayName: user.DisplayName}), "push name to chat")
}

func tripLink(tripID string) string { return "/trips/" + tripID }

// memberIDs are the recipients of a thông báo for the whole nhóm.
func memberIDs(members []model.Member) []string {
	ids := make([]string, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.UserID)
	}
	return ids
}

const invitationsLink = "/invitations"

func notify(ctx context.Context, notifications service.NotificationService, recipients []string,
	event model.NotificationEventType, title, body, link string, extra ...model.NotificationChannel) {
	channels := append([]model.NotificationChannel{model.NotifyChannelInApp}, extra...)
	err := notifications.Notify(ctx, recipients, event, model.NotificationPayload{Title: title, Body: body, Link: link}, channels)
	logSideEffect(ctx, err, "notify "+string(event))
}

func notifyInvited(ctx context.Context, notifications service.NotificationService, tripName string, result model.InviteResult) {
	notify(ctx, notifications, result.Invited, model.NotificationEventTripInviteReceived,
		"Lời mời tham gia chuyến đi", "Bạn được mời tham gia chuyến đi “"+tripName+"”.", invitationsLink, model.NotifyChannelEmail)
}

// inviteeFieldsAs renames the invitee field to the one the request used.
func inviteeFieldsAs(err error, field string) error {
	var fields model.InvalidFields
	if errors.As(err, &fields) && fields["user_ids"] != "" {
		return model.InvalidFields{field: fields["user_ids"]}
	}
	return err
}
