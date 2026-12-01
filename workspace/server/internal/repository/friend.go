package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type friendshipRow struct {
	RequesterID string                 `gorm:"column:requester_id;type:uuid"`
	AddresseeID string                 `gorm:"column:addressee_id;type:uuid"`
	Status      model.FriendshipStatus `gorm:"column:status"`
	RequestedAt time.Time              `gorm:"column:requested_at;default:now()"`
	AcceptedAt  *time.Time             `gorm:"column:accepted_at"`
}

func (friendshipRow) TableName() string { return "friendships" }

func (r friendshipRow) toModel() model.Friendship {
	return model.Friendship{RequesterID: r.RequesterID, AddresseeID: r.AddresseeID, Status: r.Status,
		RequestedAt: r.RequestedAt, AcceptedAt: r.AcceptedAt}
}

type friendProfileRow struct {
	UserID      string     `gorm:"column:user_id"`
	Username    string     `gorm:"column:username"`
	DisplayName string     `gorm:"column:display_name"`
	AvatarURL   *string    `gorm:"column:avatar_url"`
	Received    bool       `gorm:"column:received"`
	RequestedAt time.Time  `gorm:"column:requested_at"`
	AcceptedAt  *time.Time `gorm:"column:accepted_at"`
}

func (r friendProfileRow) user() model.User {
	return model.User{ID: r.UserID, Username: r.Username, DisplayName: r.DisplayName, AvatarURL: r.AvatarURL}
}

type FriendRepository interface {
	Pair(ctx context.Context, firstUserID, secondUserID string) (model.Friendship, error)
	CreatePending(ctx context.Context, requesterID, addresseeID string) (model.Friendship, error)
	Accept(ctx context.Context, recipientID, senderID string) (model.Friendship, error)
	DeletePending(ctx context.Context, recipientID, senderID string) error
	RevokePending(ctx context.Context, senderID, recipientID string) error
	DeleteAccepted(ctx context.Context, firstUserID, secondUserID string) error
	Relationships(ctx context.Context, callerID string, otherUserIDs []string) (map[string]model.FriendRelation, error)
	ListFriends(ctx context.Context, userID string) ([]model.Friend, error)
	ListRequests(ctx context.Context, userID string) (sent, received []model.FriendRequest, err error)
}

type friendRepository struct{ db *gorm.DB }

func NewFriendRepository(db *gorm.DB) FriendRepository { return &friendRepository{db: db} }

func (r *friendRepository) Pair(ctx context.Context, firstUserID, secondUserID string) (model.Friendship, error) {
	var row friendshipRow
	err := r.db.WithContext(ctx).Where(
		"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
		firstUserID, secondUserID, secondUserID, firstUserID,
	).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Friendship{}, model.ErrNotFound
	}
	if err != nil {
		return model.Friendship{}, fmt.Errorf("find friendship pair: %w", err)
	}
	return row.toModel(), nil
}

func (r *friendRepository) CreatePending(ctx context.Context, requesterID, addresseeID string) (model.Friendship, error) {
	row := friendshipRow{RequesterID: requesterID, AddresseeID: addresseeID, Status: model.FriendshipPending}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return model.Friendship{}, fmt.Errorf("create friend request: %w", mapErr(err))
	}
	return row.toModel(), nil
}

func (r *friendRepository) Accept(ctx context.Context, recipientID, senderID string) (model.Friendship, error) {
	var row friendshipRow
	result := r.db.WithContext(ctx).Raw(`UPDATE friendships SET status = 'accepted', accepted_at = now()
		WHERE requester_id = ? AND addressee_id = ? AND status = 'pending' RETURNING *`, senderID, recipientID).Scan(&row)
	if result.Error != nil {
		return model.Friendship{}, fmt.Errorf("accept friend request: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return model.Friendship{}, model.ErrNotFound
	}
	return row.toModel(), nil
}

func (r *friendRepository) DeletePending(ctx context.Context, recipientID, senderID string) error {
	result := r.db.WithContext(ctx).Exec(`DELETE FROM friendships
		WHERE requester_id = ? AND addressee_id = ? AND status = 'pending'`, senderID, recipientID)
	if result.Error != nil {
		return fmt.Errorf("decline friend request: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *friendRepository) RevokePending(ctx context.Context, senderID, recipientID string) error {
	result := r.db.WithContext(ctx).Exec(`DELETE FROM friendships
		WHERE requester_id = ? AND addressee_id = ? AND status = 'pending'`, senderID, recipientID)
	if result.Error != nil {
		return fmt.Errorf("revoke friend request: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *friendRepository) DeleteAccepted(ctx context.Context, firstUserID, secondUserID string) error {
	result := r.db.WithContext(ctx).Exec(`DELETE FROM friendships WHERE status = 'accepted' AND
		((requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?))`,
		firstUserID, secondUserID, secondUserID, firstUserID)
	if result.Error != nil {
		return fmt.Errorf("unfriend: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *friendRepository) Relationships(ctx context.Context, callerID string, otherUserIDs []string) (map[string]model.FriendRelation, error) {
	relations := make(map[string]model.FriendRelation, len(otherUserIDs))
	if len(otherUserIDs) == 0 {
		return relations, nil
	}
	var rows []friendshipRow
	if err := r.db.WithContext(ctx).Where(
		"(requester_id = ? AND addressee_id IN ?) OR (addressee_id = ? AND requester_id IN ?)",
		callerID, otherUserIDs, callerID, otherUserIDs,
	).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("find friend relationships: %w", err)
	}
	for _, row := range rows {
		otherID := row.AddresseeID
		relation := model.FriendRelationSent
		if row.AddresseeID == callerID {
			otherID = row.RequesterID
			relation = model.FriendRelationReceived
		}
		if row.Status == model.FriendshipAccepted {
			relation = model.FriendRelationFriend
		}
		relations[otherID] = relation
	}
	return relations, nil
}

func (r *friendRepository) ListFriends(ctx context.Context, userID string) ([]model.Friend, error) {
	var rows []friendProfileRow
	err := r.db.WithContext(ctx).Raw(`SELECT u.user_id, u.username, t.display_name, t.avatar_url, f.accepted_at
		FROM friendships f
		JOIN users u ON u.user_id = CASE WHEN f.requester_id = ? THEN f.addressee_id ELSE f.requester_id END
		JOIN travelers t ON t.user_id = u.user_id
		WHERE f.status = 'accepted' AND (f.requester_id = ? OR f.addressee_id = ?)
		ORDER BY f.accepted_at DESC, u.user_id`, userID, userID, userID).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list friends: %w", err)
	}
	friends := make([]model.Friend, 0, len(rows))
	for _, row := range rows {
		friend := model.Friend{User: row.user()}
		if row.AcceptedAt != nil {
			friend.Since = *row.AcceptedAt
		}
		friends = append(friends, friend)
	}
	return friends, nil
}

func (r *friendRepository) ListRequests(ctx context.Context, userID string) (sent, received []model.FriendRequest, err error) {
	var rows []friendProfileRow
	err = r.db.WithContext(ctx).Raw(`SELECT u.user_id, u.username, t.display_name, t.avatar_url,
		f.requested_at, f.addressee_id = ? AS received
		FROM friendships f
		JOIN users u ON u.user_id = CASE WHEN f.addressee_id = ? THEN f.requester_id ELSE f.addressee_id END
		JOIN travelers t ON t.user_id = u.user_id
		WHERE f.status = 'pending' AND (f.requester_id = ? OR f.addressee_id = ?)
		ORDER BY f.requested_at DESC, u.user_id`, userID, userID, userID, userID).Scan(&rows).Error
	if err != nil {
		return nil, nil, fmt.Errorf("list friend requests: %w", err)
	}
	sent = make([]model.FriendRequest, 0)
	received = make([]model.FriendRequest, 0)
	for _, row := range rows {
		request := model.FriendRequest{User: row.user(), RequestedAt: row.RequestedAt}
		if row.Received {
			received = append(received, request)
		} else {
			sent = append(sent, request)
		}
	}
	return sent, received, nil
}
