package model

import "time"

type LoginSession struct {
	ID         string
	UserID     string
	DeviceInfo string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
}
