package usecase

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

// InviteUsecase is UC-04, lời mời.
type InviteUsecase interface {
	Candidates(ctx context.Context, in *CandidatesInput) (*CandidatesOutput, error)
	Invite(ctx context.Context, in *InviteInput) (*InviteOutput, error)
	CreateLink(ctx context.Context, in *TripActionInput) (*InvitationOutput, error)
	ChangeLinkExpiry(ctx context.Context, in *LinkExpiryInput) (*InvitationOutput, error)
	ListTripInvitations(ctx context.Context, in *TripActionInput) (*InvitationsOutput, error)
	ListMyInvitations(ctx context.Context, in *InvitationInput) (*InvitationsOutput, error)
	Preview(ctx context.Context, in *InvitationInput) (*PreviewOutput, error)
	Accept(ctx context.Context, in *InvitationInput) (*AcceptOutput, error)
	AcceptByToken(ctx context.Context, in *InvitationInput) (*AcceptOutput, error)
	Decline(ctx context.Context, in *InvitationInput) error
	DeclineByToken(ctx context.Context, in *InvitationInput) error
	Revoke(ctx context.Context, in *InvitationInput) error
}

const (
	SourcePreviousTrip = "previous_trip"
	SourceFriends      = "friends"
	SourceSearch       = "search"

	CandidateAvailable = "available"
)

type (
	CandidatesInput struct {
		UserID string
		TripID string
		Source string
		// PreviousTripID is used by previous_trip, Query by search.
		PreviousTripID string
		Query          string
	}

	// Candidate is a person who could be invited; Status is available, member or pending.
	Candidate struct {
		model.Person
		Status string
	}

	CandidatesOutput struct {
		Candidates []Candidate
		// SuggestLink is set when a search found nobody (UC-04-0001 2.3).
		SuggestLink bool
	}

	InviteInput struct {
		UserID  string
		TripID  string
		UserIDs []string
		// ExpiresAt is nil for the default deadline (UC-04-0001 4.1).
		ExpiresAt *time.Time
	}

	LinkExpiryInput struct {
		UserID    string
		TripID    string
		ExpiresAt time.Time
	}

	InviteOutput struct{ Result model.InviteResult }

	// InvitationInput names the caller and a lời mời by id or token.
	InvitationInput struct {
		UserID   string
		InviteID string
		Token    string
	}

	InvitationOutput struct{ Invitation model.Invitation }

	InvitationsOutput struct{ Invitations []model.Invitation }

	PreviewOutput struct {
		Invitation    model.Invitation
		AlreadyMember bool
	}

	AcceptOutput struct {
		Trip    model.Trip
		Members []model.Member
		Role    model.MemberRole
	}
)

type InviteUsecaseConfig struct {
	SearchQueryMaxLength int
	SettleTimeout        time.Duration
}

type inviteUsecase struct {
	trips         service.TripService
	invites       service.InviteService
	members       service.MemberService
	friends       service.FriendService
	users         service.UserService
	chat          service.ChatService
	notifications service.NotificationService
	config        InviteUsecaseConfig
}

func NewInviteUsecase(trips service.TripService, invites service.InviteService, members service.MemberService,
	friends service.FriendService, users service.UserService, chat service.ChatService,
	notifications service.NotificationService, config InviteUsecaseConfig) InviteUsecase {
	return &inviteUsecase{trips: trips, invites: invites, members: members, friends: friends, users: users,
		chat: chat, notifications: notifications, config: config}
}

// manageTrip loads a trip for a Phó nhóm or the Trưởng nhóm.
func (u *inviteUsecase) manageTrip(ctx context.Context, tripID, userID string) (model.Trip, error) {
	trip, role, err := memberTrip(ctx, u.trips, u.members, tripID, userID)
	if err != nil {
		return model.Trip{}, err
	}
	if !role.AtLeast(model.MemberDeputy) {
		return model.Trip{}, model.ErrForbidden
	}
	return trip, nil
}

// Candidates fills the picker of UC-04-0001 step 2.
func (u *inviteUsecase) Candidates(ctx context.Context, in *CandidatesInput) (*CandidatesOutput, error) {
	trip, err := u.manageTrip(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	var people []model.Person
	switch in.Source {
	case SourcePreviousTrip:
		people, err = u.previousTripPeople(ctx, in)
	case SourceFriends:
		var friends []model.Friend
		friends, err = u.friends.Friends(ctx, in.UserID)
		for _, friend := range friends {
			people = append(people, personOf(friend.User))
		}
	case SourceSearch:
		query := strings.TrimSpace(in.Query)
		if query == "" {
			return nil, model.InvalidFields{"q": model.RuleRequired}
		}
		if utf8.RuneCountInString(query) > u.config.SearchQueryMaxLength {
			return nil, model.InvalidFields{"q": model.RuleTooLong}
		}
		var users []model.User
		users, err = u.users.Search(ctx, in.UserID, query)
		for _, user := range users {
			people = append(people, personOf(user))
		}
	default:
		return nil, model.InvalidFields{"source": model.RuleNotAllowed}
	}
	if err != nil {
		return nil, err
	}
	members, err := u.members.List(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	pending, err := u.invites.Pending(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	member := make(map[string]bool, len(members))
	for _, m := range members {
		member[m.UserID] = true
	}
	out := &CandidatesOutput{Candidates: make([]Candidate, 0, len(people)), SuggestLink: in.Source == SourceSearch && len(people) == 0}
	for _, person := range people {
		status := CandidateAvailable
		if member[person.UserID] {
			status = string(model.SkipMember)
		} else if pending[person.UserID] {
			status = string(model.SkipPending)
		}
		out.Candidates = append(out.Candidates, Candidate{Person: person, Status: status})
	}
	return out, nil
}

func personOf(user model.User) model.Person {
	person := model.Person{UserID: user.ID, DisplayName: user.DisplayName}
	if user.AvatarURL != nil {
		person.AvatarURL = *user.AvatarURL
	}
	return person
}

// previousTripPeople returns who was ever in a trip the caller took part in; roles are not copied.
func (u *inviteUsecase) previousTripPeople(ctx context.Context, in *CandidatesInput) ([]model.Person, error) {
	if in.PreviousTripID == "" {
		return nil, model.InvalidFields{"trip_id": model.RuleRequired}
	}
	previous, err := u.trips.Get(ctx, in.PreviousTripID)
	if err != nil {
		return nil, err
	}
	history, err := u.members.History(ctx, previous.GroupID)
	if err != nil {
		return nil, err
	}
	others := make([]model.Person, 0, len(history))
	for _, person := range history {
		if person.UserID != in.UserID {
			others = append(others, person)
		}
	}
	if len(others) == len(history) {
		return nil, model.ErrTripNotFound
	}
	return others, nil
}

// Invite is UC-04-0001.
func (u *inviteUsecase) Invite(ctx context.Context, in *InviteInput) (*InviteOutput, error) {
	trip, err := u.manageTrip(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	invitees, err := u.invites.Invitees(ctx, in.UserID, in.UserIDs)
	if err != nil {
		return nil, err
	}
	result, err := u.invites.Invite(ctx, trip.GroupID, in.UserID, invitees, in.ExpiresAt)
	if err != nil {
		return nil, err
	}
	notifyInvited(ctx, u.notifications, trip.Name, result)
	return &InviteOutput{Result: result}, nil
}

// CreateLink is UC-04-0002; the previous link stops working.
func (u *inviteUsecase) CreateLink(ctx context.Context, in *TripActionInput) (*InvitationOutput, error) {
	trip, err := u.manageTrip(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	link, err := u.invites.CreateLink(ctx, trip.GroupID, in.UserID)
	if err != nil {
		return nil, err
	}
	return &InvitationOutput{Invitation: link}, nil
}

// ChangeLinkExpiry is UC-04-0002 1.2.
func (u *inviteUsecase) ChangeLinkExpiry(ctx context.Context, in *LinkExpiryInput) (*InvitationOutput, error) {
	trip, err := u.manageTrip(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	link, err := u.invites.MoveLink(ctx, trip.GroupID, in.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return &InvitationOutput{Invitation: link}, nil
}

// ListTripInvitations is UC-04-0004 step 1.
func (u *inviteUsecase) ListTripInvitations(ctx context.Context, in *TripActionInput) (*InvitationsOutput, error) {
	trip, err := u.manageTrip(ctx, in.TripID, in.UserID)
	if err != nil {
		return nil, err
	}
	invitations, err := u.invites.ListOpen(ctx, trip.GroupID)
	if err != nil {
		return nil, err
	}
	return &InvitationsOutput{Invitations: invitations}, nil
}

// Revoke is UC-04-0004. Its route names no trip, so the rank is checked here.
func (u *inviteUsecase) Revoke(ctx context.Context, in *InvitationInput) error {
	invitation, err := u.invites.Get(ctx, in.InviteID)
	if err != nil {
		return err
	}
	_, err = u.manageTrip(ctx, invitation.TripID, in.UserID)
	if errors.Is(err, model.ErrTripNotFound) {
		return model.ErrInviteNotFound
	}
	if err != nil {
		return err
	}
	pending, err := u.invites.Revoke(ctx, invitation.ID)
	if err != nil {
		return err
	}
	notify(ctx, u.notifications, pending, model.NotificationEventTripInviteRevoked,
		"Lời mời không còn hiệu lực", "Lời mời tham gia chuyến đi “"+invitation.TripName+"” đã bị thu hồi.", invitationsLink)
	return nil
}

func (u *inviteUsecase) ListMyInvitations(ctx context.Context, in *InvitationInput) (*InvitationsOutput, error) {
	invitations, err := u.invites.ListForRecipient(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &InvitationsOutput{Invitations: invitations}, nil
}

// Preview is UC-04-0003 step 1: which chuyến đi and who invited, before answering.
func (u *inviteUsecase) Preview(ctx context.Context, in *InvitationInput) (*PreviewOutput, error) {
	invitation, err := u.invites.ByToken(ctx, in.Token)
	if err != nil {
		return nil, err
	}
	if invitation.Type == model.InviteDirect && !isRecipient(invitation, in.UserID) {
		return nil, model.ErrInviteNotFound
	}
	_, err = u.members.TripRole(ctx, invitation.TripID, in.UserID)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return nil, err
	}
	member := err == nil
	// A member is sent to the trip even through a dead link (UC-04-0003 3.1).
	if !member {
		if invitation.Revoked {
			return nil, model.ErrInviteRevoked
		}
		if invitation.Expired(time.Now()) {
			return nil, model.ErrInviteExpired
		}
	}
	return &PreviewOutput{Invitation: invitation, AlreadyMember: member}, nil
}

func isRecipient(invitation model.Invitation, userID string) bool {
	for _, recipient := range invitation.Recipients {
		if recipient.UserID == userID {
			return true
		}
	}
	return false
}

// Accept is UC-04-0003 for a direct lời mời.
func (u *inviteUsecase) Accept(ctx context.Context, in *InvitationInput) (*AcceptOutput, error) {
	invitation, err := u.invites.Get(ctx, in.InviteID)
	if err != nil {
		return nil, err
	}
	// A link is joined with its token only; knowing its id is not enough.
	if invitation.Type != model.InviteDirect {
		return nil, model.ErrInviteNotFound
	}
	return u.accept(ctx, invitation, in.UserID)
}

// AcceptByToken is UC-04-0003 through a link or QR code.
func (u *inviteUsecase) AcceptByToken(ctx context.Context, in *InvitationInput) (*AcceptOutput, error) {
	invitation, err := u.invites.ByToken(ctx, in.Token)
	if err != nil {
		return nil, err
	}
	return u.accept(ctx, invitation, in.UserID)
}

func (u *inviteUsecase) accept(ctx context.Context, invitation model.Invitation, userID string) (*AcceptOutput, error) {
	// Loaded first, so that nothing after the commit can stop the person from joining the room.
	trip, err := u.trips.Get(ctx, invitation.TripID)
	if err != nil {
		return nil, err
	}
	if err := u.invites.Accept(ctx, invitation.ID, userID); err != nil {
		return nil, err
	}
	members, err := u.members.List(ctx, trip.GroupID)
	joinChat(ctx, u.chat, trip, members, userID)
	check, cancel := settling(ctx, u.config.SettleTimeout)
	defer cancel()
	_, checkErr := leaveIfRemoved(check, u.members, u.chat, trip, userID)
	logSideEffect(ctx, checkErr, checkAgain)
	if err != nil {
		return nil, err
	}
	return &AcceptOutput{Trip: trip, Members: members, Role: model.MemberTraveler}, nil
}

// Decline changes only the caller's own answer.
func (u *inviteUsecase) Decline(ctx context.Context, in *InvitationInput) error {
	return u.invites.Decline(ctx, in.InviteID, in.UserID)
}

// DeclineByToken is UC-04-0003 2.1 through a link or QR code.
func (u *inviteUsecase) DeclineByToken(ctx context.Context, in *InvitationInput) error {
	invitation, err := u.invites.ByToken(ctx, in.Token)
	if err != nil {
		return err
	}
	if invitation.Type == model.InviteDirect {
		return u.invites.Decline(ctx, invitation.ID, in.UserID)
	}
	return u.invites.DeclineLink(ctx, invitation.ID, in.UserID)
}
