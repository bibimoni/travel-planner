package model

import (
	"fmt"
	"sort"
	"strings"
)

// Kind groups errors; response maps each kind to an HTTP status.
type Kind string

const (
	KindMalformed        Kind = "malformed"
	KindInvalid          Kind = "invalid"
	KindUnauthenticated  Kind = "unauthenticated"
	KindForbidden        Kind = "forbidden"
	KindNotFound         Kind = "not_found"
	KindConflict         Kind = "conflict"
	KindUnavailable      Kind = "unavailable"
	KindRateLimited      Kind = "rate_limited"
	KindFileTooLarge     Kind = "file_too_large"
	KindUnsupportedMedia Kind = "unsupported_media"
	KindInternal         Kind = "internal"
)

// Error is an error the client may see: its code and message are sent as-is.
type Error struct {
	Kind    Kind
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// Is lets errors.Is(err, ErrNotFound) also match specific errors of that kind, like ErrTripNotFound.
func (e *Error) Is(target error) bool { return target == general[e.Kind] }

// Every error the client can see. Add one line per new error.
var (
	ErrMalformed       = &Error{KindMalformed, "MALFORMED_REQUEST", "The request body could not be read."}
	ErrInvalidInput    = &Error{KindInvalid, "INVALID_INPUT", "Some fields are not valid."}
	ErrUnauthenticated = &Error{KindUnauthenticated, "UNAUTHENTICATED", "Please log in."}
	ErrForbidden       = &Error{KindForbidden, "FORBIDDEN", "You do not have permission for this action."}
	ErrNotFound        = &Error{KindNotFound, "NOT_FOUND", "Not found."}
	ErrConflict        = &Error{KindConflict, "CONFLICT", "This conflicts with the current state."}
	ErrUnavailable     = &Error{KindUnavailable, "UNAVAILABLE", "The service is temporarily unavailable."}
	ErrRateLimited     = &Error{KindRateLimited, "RATE_LIMITED", "Bạn thử lại sau vài phút"}
	ErrInternal        = &Error{KindInternal, "INTERNAL_ERROR", "Something went wrong."}

	ErrTripNotFound = &Error{KindNotFound, "TRIP_NOT_FOUND", "Trip not found."}

	ErrNotificationNotFound = &Error{KindNotFound, "NOTIFICATION_NOT_FOUND", "Notification not found."}

	ErrAlreadyFriends        = &Error{KindConflict, "ALREADY_FRIENDS", "Hai bạn đã là bạn bè."}
	ErrFriendRequestPending  = &Error{KindConflict, "FRIEND_REQUEST_PENDING", "Đã có lời mời kết bạn đang chờ giữa hai tài khoản."}
	ErrFriendRequestNotFound = &Error{KindNotFound, "FRIEND_REQUEST_NOT_FOUND", "Lời mời kết bạn không còn hiệu lực."}

	ErrEmailTaken         = &Error{KindConflict, "EMAIL_TAKEN", "Email đã được sử dụng"}
	ErrInvalidCredentials = &Error{KindUnauthenticated, "INVALID_CREDENTIALS", "Thông tin đăng nhập không đúng"}
	ErrAccountLocked      = &Error{KindForbidden, "ACCOUNT_LOCKED", "Tài khoản đang bị khóa. Vui lòng liên hệ hỗ trợ."}
	ErrTermsOutdated      = &Error{KindConflict, "TERMS_OUTDATED", "Điều khoản đã cập nhật. Vui lòng đồng ý phiên bản mới."}
	ErrCodeInvalid        = &Error{KindInvalid, "CODE_INVALID", "Mã xác minh không đúng"}
	ErrCodeExpired        = &Error{KindInvalid, "CODE_EXPIRED", "Mã xác minh đã hết hạn hoặc không còn hiệu lực"}
	ErrSessionRevoked     = &Error{KindUnauthenticated, "SESSION_REVOKED", "Phiên đăng nhập đã kết thúc"}

	ErrEmailNotRegistered = &Error{KindNotFound, "EMAIL_NOT_REGISTERED", "Email chưa được đăng ký."}
	ErrPasswordNotSet     = &Error{KindConflict, "PASSWORD_NOT_SET", "Tài khoản này đăng nhập bằng Google."}

	ErrFileTooLarge     = &Error{KindFileTooLarge, "FILE_TOO_LARGE", "Ảnh đại diện vượt quá dung lượng cho phép."}
	ErrUnsupportedMedia = &Error{KindUnsupportedMedia, "UNSUPPORTED_MEDIA", "Ảnh đại diện phải là JPG, PNG hoặc WebP hợp lệ."}
)

var general = map[Kind]error{
	KindMalformed:        ErrMalformed,
	KindInvalid:          ErrInvalidInput,
	KindUnauthenticated:  ErrUnauthenticated,
	KindForbidden:        ErrForbidden,
	KindNotFound:         ErrNotFound,
	KindConflict:         ErrConflict,
	KindUnavailable:      ErrUnavailable,
	KindRateLimited:      ErrRateLimited,
	KindFileTooLarge:     ErrFileTooLarge,
	KindUnsupportedMedia: ErrUnsupportedMedia,
	KindInternal:         ErrInternal,
}

// Rule is the code sent for one field in the "errors" map of a 422 response.
type Rule string

const (
	RuleRequired   Rule = "REQUIRED"
	RuleTooLong    Rule = "TOO_LONG"
	RuleTooShort   Rule = "TOO_SHORT"
	RuleFormat     Rule = "INVALID_FORMAT"
	RuleType       Rule = "INVALID_TYPE"
	RuleNotAllowed Rule = "NOT_ALLOWED"
	RuleInvalid    Rule = "INVALID"
)

// InvalidFields maps a field's JSON name to the rule it broke; it is an ErrInvalidInput.
type InvalidFields map[string]Rule

func (f InvalidFields) Error() string {
	parts := make([]string, 0, len(f))
	for field, rule := range f {
		parts = append(parts, fmt.Sprintf("%s=%s", field, rule))
	}
	sort.Strings(parts)
	return "invalid input: " + strings.Join(parts, ", ")
}

func (InvalidFields) Is(target error) bool { return target == ErrInvalidInput }
