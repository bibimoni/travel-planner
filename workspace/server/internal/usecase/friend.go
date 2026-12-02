package usecase

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/bibimoni/travel-planner/workspace/server/internal/logger"
	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type FriendUsecase interface {
	SearchUsers(ctx context.Context, in *FriendSearchInput) (*FriendSearchOutput, error)
	SendFriendRequest(ctx context.Context, in *FriendPairInput) (*FriendRequestOutput, error)
	AcceptFriendRequest(ctx context.Context, in *FriendPairInput) (*FriendOutput, error)
	DeclineFriendRequest(ctx context.Context, in *FriendPairInput) (*FriendMutationOutput, error)
	RevokeFriendRequest(ctx context.Context, in *FriendPairInput) (*FriendMutationOutput, error)
	Unfriend(ctx context.Context, in *FriendPairInput) (*FriendMutationOutput, error)
	ListFriends(ctx context.Context, in *FriendListInput) (*FriendListOutput, error)
	ListFriendRequests(ctx context.Context, in *FriendListInput) (*FriendRequestsOutput, error)
}

type FriendSearchInput struct {
	UserID string
	Query  string
}

type FriendPairInput struct {
	UserID      string
	OtherUserID string
}

type FriendListInput struct{ UserID string }

type FriendSearchOutput struct{ Results []model.FriendSearchResult }
type FriendRequestOutput struct{ Request model.FriendRequest }
type FriendOutput struct{ Friend model.Friend }
type FriendMutationOutput struct{}
type FriendListOutput struct{ Friends []model.Friend }
type FriendRequestsOutput struct {
	Sent     []model.FriendRequest
	Received []model.FriendRequest
}

type FriendConfig struct {
	SearchQueryMaxLength int
}

type friendUsecase struct {
	friends       service.FriendService
	users         service.UserService
	notifications service.NotificationService
	config        FriendConfig
}

func NewFriendUsecase(friends service.FriendService, users service.UserService, notifications service.NotificationService, config FriendConfig) FriendUsecase {
	return &friendUsecase{friends: friends, users: users, notifications: notifications, config: config}
}

func (u *friendUsecase) SearchUsers(ctx context.Context, in *FriendSearchInput) (*FriendSearchOutput, error) {
	query := strings.TrimSpace(in.Query)
	if query == "" {
		return nil, model.InvalidFields{"q": model.RuleRequired}
	}
	if len(query) > u.config.SearchQueryMaxLength {
		return nil, model.InvalidFields{"q": model.RuleTooLong}
	}
	users, err := u.users.Search(ctx, in.UserID, query)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}
	relationships, err := u.friends.Relationships(ctx, in.UserID, ids)
	if err != nil {
		return nil, err
	}
	results := make([]model.FriendSearchResult, 0, len(users))
	for _, user := range users {
		relation := relationships[user.ID]
		if relation == "" {
			relation = model.FriendRelationNone
		}
		results = append(results, model.FriendSearchResult{User: user, Relation: relation})
	}
	return &FriendSearchOutput{Results: results}, nil
}

func (u *friendUsecase) SendFriendRequest(ctx context.Context, in *FriendPairInput) (*FriendRequestOutput, error) {
	if err := validateFriendPair(in); err != nil {
		return nil, err
	}
	requester, err := u.users.ByID(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	recipient, err := u.users.ByID(ctx, in.OtherUserID)
	if err != nil {
		return nil, err
	}
	// Account-only recipients have no traveler profile, so they cannot receive friend requests.
	if recipient.DisplayName == "" {
		return nil, model.ErrNotFound
	}
	request, err := u.friends.SendRequest(ctx, in.UserID, in.OtherUserID)
	if err != nil {
		return nil, err
	}
	if err := u.notifications.Notify(ctx, []string{recipient.ID}, model.NotificationEventFriendRequestReceived, model.NotificationPayload{
		Title: "Lời mời kết bạn mới",
		Body:  requester.DisplayName + " đã gửi cho bạn một lời mời kết bạn.",
		Link:  "/friends/requests",
	}, []model.NotificationChannel{model.NotifyChannelInApp}); err != nil {
		logger.Get(ctx).Error().Err(err).Msg("notify friend request recipient")
	}
	return &FriendRequestOutput{Request: model.FriendRequest{User: recipient, RequestedAt: request.RequestedAt}}, nil
}

func (u *friendUsecase) AcceptFriendRequest(ctx context.Context, in *FriendPairInput) (*FriendOutput, error) {
	if err := validateFriendPair(in); err != nil {
		return nil, err
	}
	recipient, err := u.users.ByID(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	friendship, err := u.friends.AcceptRequest(ctx, in.UserID, in.OtherUserID)
	if err != nil {
		return nil, err
	}
	sender, err := u.users.ByID(ctx, in.OtherUserID)
	if err != nil {
		return nil, err
	}
	if err := u.notifications.Notify(ctx, []string{sender.ID}, model.NotificationEventFriendRequestAccepted, model.NotificationPayload{
		Title: "Lời mời kết bạn đã được chấp nhận",
		Body:  recipient.DisplayName + " đã chấp nhận lời mời kết bạn của bạn.",
		Link:  "/friends",
	}, []model.NotificationChannel{model.NotifyChannelInApp}); err != nil {
		logger.Get(ctx).Error().Err(err).Msg("notify accepted friend request sender")
	}
	friend := model.Friend{User: sender}
	if friendship.AcceptedAt != nil {
		friend.Since = *friendship.AcceptedAt
	}
	return &FriendOutput{Friend: friend}, nil
}

func (u *friendUsecase) DeclineFriendRequest(ctx context.Context, in *FriendPairInput) (*FriendMutationOutput, error) {
	if err := validateFriendPair(in); err != nil {
		return nil, err
	}
	if err := u.friends.DeclineRequest(ctx, in.UserID, in.OtherUserID); err != nil {
		return nil, err
	}
	return &FriendMutationOutput{}, nil
}

func (u *friendUsecase) RevokeFriendRequest(ctx context.Context, in *FriendPairInput) (*FriendMutationOutput, error) {
	if err := validateFriendPair(in); err != nil {
		return nil, err
	}
	if err := u.friends.RevokeRequest(ctx, in.UserID, in.OtherUserID); err != nil {
		return nil, err
	}
	return &FriendMutationOutput{}, nil
}

func (u *friendUsecase) Unfriend(ctx context.Context, in *FriendPairInput) (*FriendMutationOutput, error) {
	if err := validateFriendPair(in); err != nil {
		return nil, err
	}
	if err := u.friends.Unfriend(ctx, in.UserID, in.OtherUserID); err != nil {
		return nil, err
	}
	return &FriendMutationOutput{}, nil
}

func (u *friendUsecase) ListFriends(ctx context.Context, in *FriendListInput) (*FriendListOutput, error) {
	friends, err := u.friends.Friends(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &FriendListOutput{Friends: friends}, nil
}

func (u *friendUsecase) ListFriendRequests(ctx context.Context, in *FriendListInput) (*FriendRequestsOutput, error) {
	sent, received, err := u.friends.Requests(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &FriendRequestsOutput{Sent: sent, Received: received}, nil
}

func validateFriendPair(in *FriendPairInput) error {
	if _, err := uuid.Parse(in.OtherUserID); err != nil {
		return model.InvalidFields{"user_id": model.RuleFormat}
	}
	if in.UserID == in.OtherUserID {
		return model.InvalidFields{"user_id": model.RuleNotAllowed}
	}
	return nil
}
