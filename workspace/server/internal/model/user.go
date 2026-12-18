package model

import "time"

const DisplayNameMaxLength = 80 // Report UC-02-0002 display-name rule.

// Avatar wire signatures identify formats before decoding untrusted image data.
const (
	AvatarJPEGSignature = "\xff\xd8\xff"
	AvatarPNGSignature  = "\x89PNG\r\n\x1a\n"
	AvatarWebPContainer = "RIFF"
	AvatarWebPFormat    = "WEBP"
)

// Terms is one version of the Terms of Use and Privacy Policy a traveler agrees to.
type Terms struct {
	Version string
	Content string
}

type User struct {
	ID                    string
	Email                 string
	DisplayName           string
	Phone                 *string
	AvatarURL             *string
	PasswordHash          string
	GoogleSub             string
	AdminRole             AdminRole
	Locked                bool
	AcceptedTermsVersion  string
	EmailVerifiedAt       *time.Time
	CredentialVersion     int
	ConfirmPlanParameters bool
}
