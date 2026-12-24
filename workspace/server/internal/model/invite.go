package model

import "time"

// InviteType mirrors the invite_type enum; a QR code carries the link's token, so it has no row of its own.
type InviteType string

const (
	InviteDirect InviteType = "direct"
	InviteLink   InviteType = "link"
)

type InviteResponse string

const (
	InvitePending  InviteResponse = "pending"
	InviteAccepted InviteResponse = "accepted"
	InviteDeclined InviteResponse = "declined"
)

// Person is the public face of an account.
type Person struct {
	UserID      string
	DisplayName string
	AvatarURL   string
}

type InviteRecipient struct {
	Person
	Response InviteResponse
}

// Invitation is a LỜI MỜI with the chuyến đi it leads to.
type Invitation struct {
	ID         string
	GroupID    string
	TripID     string
	TripName   string
	Type       InviteType
	Token      string
	Revoked    bool
	CreatedAt  time.Time
	ExpiresAt  time.Time
	Sender     Person
	Recipients []InviteRecipient
}

func (i Invitation) Expired(now time.Time) bool { return !i.ExpiresAt.After(now) }

type SkipReason string

const (
	SkipMember  SkipReason = "member"
	SkipPending SkipReason = "pending"
)

type SkippedInvitee struct {
	Person
	Reason SkipReason
}

// InviteResult says who got the lời mời and who was skipped (UC-04-0001 4.1, 4.2).
type InviteResult struct {
	// InviteIDs follows Invited: each person has a lời mời of their own, so one can be revoked alone.
	InviteIDs []string
	Invited   []string
	Skipped   []SkippedInvitee
}
