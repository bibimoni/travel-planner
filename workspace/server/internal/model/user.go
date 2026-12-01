package model

import "time"

type User struct {
	ID                   string
	Email                string
	Username             string
	DisplayName          string
	PasswordHash         string
	GoogleSub            string
	AdminRole            AdminRole
	Locked               bool
	AcceptedTermsVersion string
	EmailVerifiedAt      *time.Time
}
