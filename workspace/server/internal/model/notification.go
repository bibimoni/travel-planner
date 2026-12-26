package model

import "time"

type NotificationChannel string

type NotificationEventType string

const (
	NotifyChannelInApp NotificationChannel = "in_app"
	NotifyChannelEmail NotificationChannel = "email"

	NotificationEventFriendRequestReceived NotificationEventType = "friend_request.received"
	NotificationEventFriendRequestAccepted NotificationEventType = "friend_request.accepted"
	NotificationEventPlanDeleted           NotificationEventType = "plan.deleted"
	NotificationEventPlanFinalized         NotificationEventType = "plan.finalized"
	NotificationEventPlanRecalculated      NotificationEventType = "plan.recalculated"
	NotificationEventBudgetTooLow          NotificationEventType = "requirement.budget_too_low"
	NotificationEventPlanResuggestFailed   NotificationEventType = "plan.resuggest_failed"
	NotificationEventTripInviteReceived    NotificationEventType = "trip_invite.received"
	NotificationEventTripInviteRevoked     NotificationEventType = "trip_invite.revoked"
	NotificationEventRoleChanged           NotificationEventType = "group.role_changed"
	NotificationEventMemberRemoved         NotificationEventType = "group.member_removed"
	NotificationEventTripEnded             NotificationEventType = "trip.ended"
	NotificationEventTripWarning           NotificationEventType = "trip.warning"
)

// NotificationPayload is producer-supplied public content; private member fields are not accepted here.
type NotificationPayload struct {
	Title string
	Body  string
	Link  string
}

type Notification struct {
	ID        string
	UserID    string
	Type      string
	Title     string
	Body      string
	Link      string
	ReadAt    *time.Time
	CreatedAt time.Time
}
