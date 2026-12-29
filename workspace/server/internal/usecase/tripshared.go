package usecase

import (
	"context"
	"errors"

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

func tripLink(tripID string) string { return "/trips/" + tripID }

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
