package model

import "time"

type NotificationChannel string

const (
	NotifyChannelInApp NotificationChannel = "in_app"
	NotifyChannelEmail NotificationChannel = "email"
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
