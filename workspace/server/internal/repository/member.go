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
	// List returns the active members, Trưởng nhóm first, then by display name.
	List(ctx context.Context, groupID string) ([]model.Member, error)
	// Role returns the role of the caller's active stint, model.ErrNotFound when there is none.
	Role(ctx context.Context, groupID, userID string) (model.MemberRole, error)
	// Change applies what decide returns while the nhóm is locked, so its rules cannot be raced.
	Change(ctx context.Context, groupID string, decide func(model.Trip, []model.Member) (MemberChange, error)) error
	// History lists everyone who ever had a stint in the group, as they are called today.
	History(ctx context.Context, groupID string) ([]model.Person, error)
}

// MemberChange is new roles for active members and the stints that end.
type MemberChange struct {
	Roles map[string]model.MemberRole
	Leave []string
}

type memberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) MemberRepository {
	return &memberRepository{db: db}
}

// Add inserts a stint; model.ErrConflict when the person is already an active member.
// Not on MemberRepository: only accepting a lời mời may call it, inside its transaction.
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
		Order("group_members.role").Order("travelers.display_name").Find(&rows).Error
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

func (r *memberRepository) Change(ctx context.Context, groupID string, decide func(model.Trip, []model.Member) (MemberChange, error)) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		trip, err := lockGroup(tx, groupID)
		if err != nil {
			return err
		}
		members, err := (&memberRepository{db: tx}).List(ctx, groupID)
		if err != nil {
			return err
		}
		change, err := decide(trip.toModel(), members)
		if err != nil {
			return err
		}
		active := func() *gorm.DB {
			return tx.Table("group_members").Where("group_id = ? AND left_at IS NULL", groupID)
		}
		for userID, role := range change.Roles {
			if err := active().Where("user_id = ?", userID).Update("role", role).Error; err != nil {
				return fmt.Errorf("change role: %w", err)
			}
		}
		if len(change.Leave) > 0 {
			// The database clock and the joined_at clock may differ; a stint never ends before it starts.
			err := active().Where("user_id IN ?", change.Leave).
				Update("left_at", gorm.Expr("greatest(joined_at, ?)", time.Now())).Error
			if err != nil {
				return fmt.Errorf("end stint: %w", err)
			}
		}
		return nil
	})
}

func (r *memberRepository) History(ctx context.Context, groupID string) ([]model.Person, error) {
	var rows []personRow
	err := r.db.WithContext(ctx).Raw(`SELECT DISTINCT t.user_id, t.display_name, t.avatar_url
		FROM group_members m JOIN travelers t ON t.user_id = m.user_id
		WHERE m.group_id = ? ORDER BY t.display_name, t.user_id`, groupID).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list group history: %w", err)
	}
	return toPeople(rows), nil
}
