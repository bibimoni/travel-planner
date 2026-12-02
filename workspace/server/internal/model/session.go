package model

import "time"

// RefreshTokenBytes is the entropy required by the refresh-token wire protocol.
const RefreshTokenBytes = 32

type LoginSession struct {
	ID         string
	UserID     string
	DeviceInfo string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
}
