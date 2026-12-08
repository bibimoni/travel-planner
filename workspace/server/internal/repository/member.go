package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type groupMemberRow struct {
	GroupID     string           `gorm:"column:group_id;type:uuid;primaryKey"`
	UserID      string           `gorm:"column:user_id;type:uuid;primaryKey"`
	JoinedAt    time.Time        `gorm:"column:joined_at;primaryKey"`
	Role        model.MemberRole `gorm:"column:role"`
	LeftAt      *time.Time       `gorm:"column:left_at"`
	DisplayName string           `gorm:"->;column:display_name"`
	AvatarURL   *string          `gorm:"->;column:avatar_url"`
}

func (groupMemberRow) TableName() string { return "group_members" }

func (r groupMemberRow) toModel() model.Member {
	member := model.Member{
		UserID: r.UserID, DisplayName: r.DisplayName, Role: r.Role, JoinedAt: r.JoinedAt,
	}
	if r.AvatarURL != nil {
		member.AvatarURL = *r.AvatarURL
	}
	return member
}

// AddMemberParams is one stint: joining a group as a Khách du lịch.
type AddMemberParams struct {
	GroupID string
	UserID  string
}

type MemberRepository interface {
	// Add inserts a stint; model.ErrConflict when the person is already an active member.
	Add(ctx context.Context, p AddMemberParams) (model.Member, error)
	// List returns the active members, Trưởng nhóm first, then by display name.
	List(ctx context.Context, groupID string) ([]model.Member, error)
	// Role returns the role of the caller's active stint, model.ErrNotFound when there is none.
	Role(ctx context.Context, groupID, userID string) (model.MemberRole, error)
}

type memberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) MemberRepository {
	return &memberRepository{db: db}
}

func (r *memberRepository) Add(ctx context.Context, p AddMemberParams) (model.Member, error) {
	member := groupMemberRow{GroupID: p.GroupID, UserID: p.UserID, JoinedAt: time.Now(), Role: model.MemberTraveler}
	if err := r.db.WithContext(ctx).Create(&member).Error; err != nil {
		// The partial unique index group_members_one_active_stint keeps one active stint per person.
		return model.Member{}, fmt.Errorf("insert group member: %w", mapErr(err))
	}
	var row groupMemberRow
	err := r.db.WithContext(ctx).Table("group_members").
		Select("group_members.*, travelers.display_name, travelers.avatar_url").
		Joins("JOIN travelers ON travelers.user_id = group_members.user_id").
		Where("group_members.group_id = ? AND group_members.user_id = ? AND group_members.left_at IS NULL",
			p.GroupID, p.UserID).First(&row).Error
	if err != nil {
		return model.Member{}, fmt.Errorf("read group member: %w", err)
	}
	return row.toModel(), nil
}

func (r *memberRepository) List(ctx context.Context, groupID string) ([]model.Member, error) {
	var rows []groupMemberRow
	err := r.db.WithContext(ctx).Table("group_members").
		Select("group_members.*, travelers.display_name, travelers.avatar_url").
		Joins("JOIN travelers ON travelers.user_id = group_members.user_id").
		Where("group_members.group_id = ? AND group_members.left_at IS NULL", groupID).
		Order("group_members.role DESC").Order("travelers.display_name").Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list group members: %w", err)
	}
	members := make([]model.Member, 0, len(rows))
	for _, row := range rows {
		members = append(members, row.toModel())
	}
	return members, nil
}

func (r *memberRepository) Role(ctx context.Context, groupID, userID string) (model.MemberRole, error) {
	var role model.MemberRole
	err := r.db.WithContext(ctx).Table("group_members").Select("role").
		Where("group_id = ? AND user_id = ? AND left_at IS NULL", groupID, userID).
		Limit(1).Scan(&role).Error
	if err != nil {
		return "", fmt.Errorf("read member role: %w", err)
	}
	if role == "" {
		return "", model.ErrNotFound
	}
	return role, nil
}

// addLeaderStint makes the creator the nhóm's Trưởng nhóm in the same transaction as the trip.
func addLeaderStint(tx *gorm.DB, groupID, userID string) error {
	leader := groupMemberRow{GroupID: groupID, UserID: userID, JoinedAt: time.Now(), Role: model.MemberLeader}
	if err := tx.Create(&leader).Error; err != nil {
		return fmt.Errorf("insert leader: %w", err)
	}
	return nil
}
