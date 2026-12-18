package model

import "time"

// Member is one active stint in a NHÓM: a person, their role and when they joined.
type Member struct {
	UserID      string
	DisplayName string
	AvatarURL   string
	Role        MemberRole
	JoinedAt    time.Time
}
