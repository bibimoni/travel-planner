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
	KindGone             Kind = "gone"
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

// NotFoundInTimePrefix is the shared member-facing prefix for not-found answers.
const NotFoundInTimePrefix = "Chưa tìm được phương án trong thời gian cho phép"

// Failure reasons stored in a system request's result and shown to its sender.
const (
	AssistantTimeoutReason     = "Trợ lý đã hết thời gian chờ."
	AssistantStoreFailedReason = "Không lưu được câu trả lời của trợ lý."
)

// Every error the client can see. Add one line per new error.
var (
	ErrMalformed       = &Error{KindMalformed, "MALFORMED_REQUEST", "Yêu cầu gửi đi chưa hợp lệ."}
	ErrInvalidInput    = &Error{KindInvalid, "INVALID_INPUT", "Một số thông tin chưa hợp lệ."}
	ErrUnauthenticated = &Error{KindUnauthenticated, "UNAUTHENTICATED", "Bạn cần đăng nhập để tiếp tục."}
	ErrForbidden       = &Error{KindForbidden, "FORBIDDEN", "Bạn không có quyền làm việc này."}
	ErrNotFound        = &Error{KindNotFound, "NOT_FOUND", "Không tìm thấy nội dung này."}
	ErrConflict        = &Error{KindConflict, "CONFLICT", "Dữ liệu vừa thay đổi. Hãy tải lại rồi thử tiếp."}
	ErrUnavailable     = &Error{KindUnavailable, "UNAVAILABLE", "Dịch vụ tạm thời gián đoạn. Bạn thử lại sau nhé."}
	ErrRateLimited     = &Error{KindRateLimited, "RATE_LIMITED", "Bạn thử lại sau vài phút"}
	ErrInternal        = &Error{KindInternal, "INTERNAL_ERROR", "Đã có lỗi xảy ra. Bạn thử lại sau nhé."}

	ErrTripNotFound = &Error{KindNotFound, "TRIP_NOT_FOUND", "Không tìm thấy chuyến đi này."}
	ErrTripEnded    = &Error{KindConflict, "TRIP_ENDED", "Chuyến đi đã kết thúc."}

	ErrTripFinalized      = &Error{KindConflict, "TRIP_ALREADY_FINALIZED", "Chuyến đi đã chốt phương án. Hãy xem lịch trình đang có hiệu lực."}
	ErrNoItinerary        = &Error{KindConflict, "NO_ITINERARY", "Chuyến đi chưa có lịch trình đang có hiệu lực."}
	ErrTripDatesLocked    = &Error{KindConflict, "TRIP_DATES_LOCKED", "Ngày của chuyến đi theo lịch trình đã chốt nên không sửa được."}
	ErrTripNotRunning     = &Error{KindConflict, "TRIP_NOT_RUNNING", "Chỉ gửi đề xuất điều chỉnh khi chuyến đi đang diễn ra."}
	ErrTripNotEnded       = &Error{KindConflict, "TRIP_NOT_ENDED", "Chuyến đi chưa kết thúc."}
	ErrTripArchived       = &Error{KindConflict, "TRIP_ARCHIVED", "Chuyến đi đã được lưu trữ, chỉ có thể xem."}
	ErrTripEditConflict   = &Error{KindConflict, "TRIP_EDIT_CONFLICT", "Thông tin vừa được người khác sửa. Hãy xem bản mới nhất."}
	ErrLeaderMustHandOver = &Error{KindConflict, "LEADER_MUST_HAND_OVER", "Hãy chuyển vai trò Trưởng nhóm trước khi rời."}
	ErrLastMember         = &Error{KindConflict, "LAST_MEMBER_MUST_ARCHIVE", "Bạn là thành viên duy nhất. Hãy kết thúc chuyến đi rồi lưu trữ thay vì rời."}
	ErrCannotRemovePeer   = &Error{KindForbidden, "CANNOT_REMOVE_PEER", "Phó nhóm không loại được Trưởng nhóm hoặc Phó nhóm khác."}
	ErrMemberNotFound     = &Error{KindNotFound, "MEMBER_NOT_FOUND", "Người này không còn trong nhóm."}
	ErrAlreadyMember      = &Error{KindConflict, "ALREADY_MEMBER", "Người này đã là thành viên của chuyến đi."}
	ErrInvitePending      = &Error{KindConflict, "INVITE_PENDING", "Đã có lời mời đang chờ."}
	ErrInviteNotFound     = &Error{KindNotFound, "INVITE_NOT_FOUND", "Không tìm thấy lời mời."}
	ErrInviteExpired      = &Error{KindGone, "INVITE_EXPIRED", "Lời mời đã hết hạn."}
	ErrInviteRevoked      = &Error{KindGone, "INVITE_REVOKED", "Lời mời đã bị thu hồi."}
	ErrLinkNotRevocable   = &Error{KindConflict, "LINK_NOT_REVOCABLE", "Liên kết mời không thu hồi được, chỉ đổi được thời hạn."}
	ErrInviteAnswered     = &Error{KindConflict, "INVITE_ANSWERED", "Bạn đã trả lời lời mời này."}
	ErrNoPendingRecipient = &Error{KindConflict, "NO_PENDING_RECIPIENT", "Không còn ai đang chờ trả lời lời mời này."}
	ErrGroupFull          = &Error{KindConflict, "GROUP_FULL", "Nhóm đã đủ số thành viên tối đa."}

	ErrNothingAhead       = &Error{KindConflict, "NOTHING_AHEAD", "Lịch trình không còn gì phía trước để lập lại."}
	ErrAdjustmentNotFound = &Error{KindNotFound, "ADJUSTMENT_NOT_FOUND", "Không tìm thấy đề xuất điều chỉnh."}
	ErrAdjustmentExpired  = &Error{KindConflict, "ADJUSTMENT_EXPIRED", "Đề xuất đã hết hiệu lực."}
	ErrAdjustmentApplied  = &Error{KindConflict, "ADJUSTMENT_APPLIED", "Đề xuất này đã được áp dụng."}
	ErrAdjustmentInvalid  = &Error{KindConflict, "ADJUSTMENT_INVALID", "Phương án điều chỉnh không còn hợp lệ."}
	ErrTooManyAdjustments = &Error{KindConflict, "TOO_MANY_PENDING_ADJUSTMENTS", "Bạn có quá nhiều đề xuất đang chờ. Hãy đợi Trưởng nhóm áp dụng một đề xuất."}
	ErrItineraryChanged   = &Error{KindConflict, "ITINERARY_CHANGED", "Lịch trình vừa thay đổi. Hãy xem lại các phương án điều chỉnh."}

	ErrNotificationNotFound = &Error{KindNotFound, "NOTIFICATION_NOT_FOUND", "Không tìm thấy thông báo."}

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

	ErrRequestNotFound       = &Error{KindNotFound, "REQUEST_NOT_FOUND", "Không tìm thấy yêu cầu hệ thống."}
	ErrRequestNotCancellable = &Error{KindConflict, "REQUEST_NOT_CANCELLABLE", "Yêu cầu này đã kết thúc."}
	ErrRequestNotRetryable   = &Error{KindConflict, "REQUEST_NOT_RETRYABLE", "Chỉ thử lại được yêu cầu đã lỗi hoặc đã hủy."}
	ErrQuestionClosed        = &Error{KindConflict, "QUESTION_CLOSED", "Câu hỏi này đã được trả lời hoặc bỏ qua."}
	ErrAssistantBusy         = &Error{KindUnavailable, "ASSISTANT_BUSY", "Trợ lý đang bận. Bạn thử lại sau nhé."}
	ErrAssistantUnavailable  = &Error{KindUnavailable, "ASSISTANT_UNAVAILABLE", "Chức năng gợi ý tạm thời gián đoạn. Bạn thử lại sau nhé."}
	ErrAgentRunTokenInvalid  = &Error{KindUnauthenticated, "RUN_TOKEN_INVALID", "Mã chạy này không hợp lệ."}
	ErrHarnessTokenInvalid   = &Error{KindUnauthenticated, "HARNESS_SERVICE_TOKEN_INVALID", "Mã dịch vụ Harness này không hợp lệ."}
	// ErrRunGone is what a running Harness gets once its run stopped processing: the child
	// that run belongs to has to be killed, so the answer is Gone rather than Unauthorized.
	ErrRunGone = &Error{KindGone, "RUN_GONE", "Lượt chạy này không còn xử lý nữa."}

	ErrPlanNotFound    = &Error{KindNotFound, "PLAN_NOT_FOUND", "Phương án không còn."}
	ErrPlanAlreadyKept = &Error{KindConflict, "PLAN_ALREADY_KEPT", "Phương án này đã có trong danh sách đã giữ."}
	ErrPlanScheduled   = &Error{KindConflict, "PLAN_SCHEDULED", "Không thể xóa phương án đã chốt làm lịch trình."}
	// ErrGroupChanged refuses a gợi ý built for somebody who left meanwhile.
	ErrGroupChanged = &Error{KindConflict, "GROUP_CHANGED", "Nhóm vừa thay đổi. Hãy xem lại tham số rồi gợi ý lại."}
	ErrPlanInvalid  = &Error{KindConflict, "PLAN_INVALID", "Phương án không còn hợp lệ. Hãy yêu cầu phương án mới."}
	ErrPlanPast     = &Error{KindConflict, "PLAN_PAST", "Ngày cuối của phương án đã qua. Hãy yêu cầu phương án mới."}
	// ErrNoFeasiblePlan is the solver's verdict that no plan fits; the reason is per case.
	ErrNoFeasiblePlan = &Error{KindConflict, "NO_FEASIBLE_PLAN", "Không lập được phương án khả thi."}
	// NotFoundInTimeFallback is the member-facing sentence when the solver gave no localized detail.
	NotFoundInTimeFallback = NotFoundInTimePrefix + ". Hãy thử lại hoặc nới lỏng điều kiện."
	// ErrNotFoundInTime means the solver did not find a plan in its budget; it does not prove none exists.
	ErrNotFoundInTime = &Error{KindConflict, "NOT_FOUND_IN_TIME", NotFoundInTimeFallback}

	ErrOutlineNotFound     = &Error{KindNotFound, "OUTLINE_NOT_FOUND", "Chuyến đi chưa có khung."}
	ErrOutlineChanged      = &Error{KindConflict, "OUTLINE_CHANGED", "Khung chuyến đi vừa được người khác sửa. Hãy xem bản mới nhất."}
	ErrOutlineNotConfirmed = &Error{KindConflict, "OUTLINE_NOT_CONFIRMED", "Hãy xác nhận khung chuyến đi trước khi lập lịch trình."}
	ErrOutlineInvalid      = &Error{KindConflict, "OUTLINE_INVALID", "Khung chuyến đi chưa hợp lệ."}
	ErrPlanIncomplete      = &Error{KindConflict, "PLAN_INCOMPLETE", "Phương án còn điểm đến chưa lập được. Hãy lập lại phần đó trước khi chốt."}
	ErrStayNotAhead        = &Error{KindConflict, "STAY_NOT_AHEAD", "Chỉ bỏ được điểm đến mà nhóm chưa lên đường tới."}

	ErrEmailNotRegistered = &Error{KindNotFound, "EMAIL_NOT_REGISTERED", "Email chưa được đăng ký."}
	ErrPasswordNotSet     = &Error{KindConflict, "PASSWORD_NOT_SET", "Tài khoản này đăng nhập bằng Google."}

	ErrFileTooLarge     = &Error{KindFileTooLarge, "FILE_TOO_LARGE", "Ảnh đại diện vượt quá dung lượng cho phép."}
	ErrCoverTooLarge    = &Error{KindFileTooLarge, "FILE_TOO_LARGE", "Ảnh bìa vượt quá dung lượng cho phép."}
	ErrCoverUnsupported = &Error{KindUnsupportedMedia, "UNSUPPORTED_MEDIA", "Ảnh bìa phải là JPG, PNG hoặc WebP hợp lệ."}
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
	KindGone:             ErrRunGone,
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

// NoFeasiblePlan is NO_FEASIBLE_PLAN with the reason this input found no plan, so the
// member learns what to relax; the code stays one, the message is the reason.
func NoFeasiblePlan(reason string) *Error {
	return &Error{KindConflict, "NO_FEASIBLE_PLAN", "Không lập được phương án: " + reason}
}

// GroupFull is GROUP_FULL naming the configured limit.
func GroupFull(limit int) *Error {
	return &Error{KindConflict, ErrGroupFull.Code, fmt.Sprintf("Nhóm đã đủ số thành viên tối đa (%d).", limit)}
}

// PlanInvalid is PLAN_INVALID naming the places that stopped operating.
func PlanInvalid(places []string) *Error {
	return &Error{KindConflict, ErrPlanInvalid.Code, "Phương án không còn hợp lệ: " + strings.Join(places, ", ") +
		" đã ngừng hoạt động. Hãy yêu cầu phương án mới."}
}

// AdjustmentInvalid is ADJUSTMENT_INVALID naming the conflict.
func AdjustmentInvalid(conflict string) *Error {
	return &Error{KindConflict, ErrAdjustmentInvalid.Code, "Phương án điều chỉnh không còn hợp lệ: " + conflict + "."}
}

// OutlineInvalid is OUTLINE_INVALID naming everything that does not fit.
func OutlineInvalid(problems []OutlineProblem) *Error {
	texts := make([]string, 0, len(problems))
	for _, problem := range problems {
		texts = append(texts, problem.Text)
	}
	return &Error{KindConflict, ErrOutlineInvalid.Code, "Khung chuyến đi chưa hợp lệ: " + strings.Join(texts, "; ") + "."}
}

// PlanRelaxation is one solver-computed change that may make a plan feasible.
type PlanRelaxation struct {
	Field string `json:"field"`
	To    *int64 `json:"to,omitempty"`
	Drop  string `json:"drop,omitempty"`
}

// InfeasiblePlan carries the agent's typed outcome while remaining NO_FEASIBLE_PLAN for the UI.
type InfeasiblePlan struct {
	Reason string
	Detail string
	Relax  []PlanRelaxation
}

func (e *InfeasiblePlan) Error() string { return NoFeasiblePlan(e.Detail).Error() }
func (e *InfeasiblePlan) Is(target error) bool {
	return target == ErrNoFeasiblePlan
}

// SolverNotFoundInTime is the solver saying it ran out of search before finding a plan;
// it is deliberately distinct from InfeasiblePlan (no plan may exist).
type SolverNotFoundInTime struct {
	Detail string
	Relax  []PlanRelaxation
}

func (e *SolverNotFoundInTime) Error() string { return NotFoundInTime(e.Detail).Message }
func (e *SolverNotFoundInTime) Is(target error) bool {
	return target == ErrNotFoundInTime
}

// NotFoundInTime is NOT_FOUND_IN_TIME with the solver's explanation in the message.
func NotFoundInTime(detail string) *Error {
	if detail == "" || detail == NotFoundInTimeFallback {
		return ErrNotFoundInTime
	}
	return &Error{KindConflict, ErrNotFoundInTime.Code, detail}
}

// Errors lists every client error a cause may be looked up in, for wrapping errors that
// carry a domain code without being one.
func Errors() []*Error {
	return []*Error{
		ErrMalformed, ErrInvalidInput, ErrUnauthenticated, ErrForbidden, ErrNotFound,
		ErrConflict, ErrUnavailable, ErrRateLimited, ErrFileTooLarge, ErrUnsupportedMedia,
		ErrTripNotFound, ErrTripEnded, ErrNotificationNotFound, ErrAlreadyFriends,
		ErrFriendRequestPending, ErrFriendRequestNotFound, ErrEmailTaken, ErrInvalidCredentials,
		ErrAccountLocked, ErrTermsOutdated, ErrCodeInvalid, ErrCodeExpired, ErrSessionRevoked,
		ErrRequestNotFound, ErrRequestNotCancellable, ErrRequestNotRetryable,
		ErrQuestionClosed, ErrAssistantBusy, ErrAssistantUnavailable, ErrAgentRunTokenInvalid, ErrPlanNotFound,
		ErrPlanAlreadyKept, ErrNoFeasiblePlan, ErrNotFoundInTime, ErrEmailNotRegistered, ErrPasswordNotSet,
		ErrPlanInvalid, ErrGroupChanged, ErrPlanPast, ErrNoItinerary, ErrTripFinalized, ErrTripDatesLocked,
		ErrTripNotRunning, ErrNothingAhead, ErrAdjustmentNotFound, ErrAdjustmentExpired, ErrAdjustmentApplied, ErrAdjustmentInvalid, ErrItineraryChanged,
		ErrTripNotEnded, ErrTripArchived, ErrTripEditConflict, ErrLeaderMustHandOver,
		ErrLastMember, ErrCannotRemovePeer, ErrMemberNotFound, ErrAlreadyMember, ErrInvitePending,
		ErrInviteNotFound, ErrInviteExpired, ErrInviteRevoked, ErrLinkNotRevocable, ErrInviteAnswered, ErrNoPendingRecipient, ErrGroupFull,
		ErrOutlineNotFound, ErrOutlineChanged, ErrOutlineNotConfirmed, ErrOutlineInvalid, ErrPlanIncomplete, ErrStayNotAhead,
	}
}
