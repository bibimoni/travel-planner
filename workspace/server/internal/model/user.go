package model

import "time"

const UsernameMaxLength = 30 // Report UC-02-0002 account-name rule.

// Avatar wire signatures identify formats before decoding untrusted image data.
const (
	AvatarJPEGSignature = "\xff\xd8\xff"
	AvatarPNGSignature  = "\x89PNG\r\n\x1a\n"
	AvatarWebPContainer = "RIFF"
	AvatarWebPFormat    = "WEBP"
)

type User struct {
	ID                   string
	Email                string
	Username             string
	DisplayName          string
	Phone                *string
	AvatarURL            *string
	PasswordHash         string
	GoogleSub            string
	AdminRole            AdminRole
	Locked               bool
	AcceptedTermsVersion string
	EmailVerifiedAt      *time.Time
	CredentialVersion    int
}
