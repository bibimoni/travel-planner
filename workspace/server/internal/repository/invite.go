package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

type personRow struct {
	UserID      string  `gorm:"column:user_id"`
	DisplayName string  `gorm:"column:display_name"`
	AvatarURL   *string `gorm:"column:avatar_url"`
}

func (r personRow) toModel() model.Person {
	p := model.Person{UserID: r.UserID, DisplayName: r.DisplayName}
	if r.AvatarURL != nil {
		p.AvatarURL = *r.AvatarURL
	}
	return p
}

func toPeople(rows []personRow) []model.Person {
	people := make([]model.Person, 0, len(rows))
	for _, row := range rows {
		people = append(people, row.toModel())
	}
	return people
}

type invitationRow struct {
	InviteID  string           `gorm:"column:invite_id;type:uuid;primaryKey;default:gen_random_uuid()"`
	GroupID   string           `gorm:"column:group_id"`
	SenderID  string           `gorm:"column:sender_id"`
	Type      model.InviteType `gorm:"column:type"`
	Token     string           `gorm:"column:token"`
	Status    string           `gorm:"column:status;default:active"`
	CreatedAt time.Time        `gorm:"column:created_at;default:now()"`
	ExpiresAt time.Time        `gorm:"column:expires_at"`
}

func (invitationRow) TableName() string { return "invitations" }

const inviteRevoked = "revoked"

type CreateInviteParams struct {
	GroupID    string
	SenderID   string
	Token      string
	ExpiresAt  time.Time
	MaxMembers int
}

type InviteRepository interface {
	// Travelers returns the people among ids who have a traveler account.
	Travelers(ctx context.Context, ids []string) ([]model.Person, error)
	// PendingInvitees lists who has a live direct lời mời to the group.
	PendingInvitees(ctx context.Context, groupID string) (map[string]bool, error)
	// CreateDirect writes a lời mời for each person who is neither a member nor already pending.
	CreateDirect(ctx context.Context, p CreateInviteParams, invitees []model.Person, newToken func() string) (model.InviteResult, error)
	// CreateLink revokes the group's live link and stores a new one.
	CreateLink(ctx context.Context, p CreateInviteParams) (string, error)
	// MoveLink changes when the group's live link stops working and returns its id.
	MoveLink(ctx context.Context, groupID string, expiresAt time.Time) (string, error)
	Get(ctx context.Context, inviteID string) (model.Invitation, error)
	ByToken(ctx context.Context, token string) (model.Invitation, error)
	// ListOpen returns the live lời mời of a group: the link, and direct ones someone has not answered.
	ListOpen(ctx context.Context, groupID string) ([]model.Invitation, error)
	// ListForRecipient returns the live direct lời mời the person has not answered.
	ListForRecipient(ctx context.Context, userID string) ([]model.Invitation, error)
	// Revoke returns the recipients who were still pending.
	Revoke(ctx context.Context, inviteID string) ([]string, error)
	// Accept re-checks the lời mời, capacity and membership in one transaction and starts a stint.
	Accept(ctx context.Context, inviteID, userID string, maxMembers int) error
	Decline(ctx context.Context, inviteID, userID string) error
	// DeclineLink records that this person turned the link down; it stays open for the others.
	DeclineLink(ctx context.Context, inviteID, userID string) error
}

type inviteRepository struct{ db *gorm.DB }

func NewInviteRepository(db *gorm.DB) InviteRepository { return &inviteRepository{db: db} }

func (r *inviteRepository) Travelers(ctx context.Context, ids []string) ([]model.Person, error) {
	var rows []personRow
	err := r.db.WithContext(ctx).Table("travelers").Select("user_id, display_name, avatar_url").
		Where("user_id IN ?", ids).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("find travelers: %w", err)
	}
	return toPeople(rows), nil
}

func (r *inviteRepository) PendingInvitees(ctx context.Context, groupID string) (map[string]bool, error) {
	return pendingInvitees(r.db.WithContext(ctx), groupID)
}

func pendingInvitees(db *gorm.DB, groupID string) (map[string]bool, error) {
	var ids []string
	err := db.Raw(`SELECT r.user_id FROM invitation_recipients r JOIN invitations i ON i.invite_id = r.invite_id
		WHERE i.group_id = ? AND i.type = 'direct' AND i.status = 'active' AND i.expires_at > ?
		AND r.response_status = 'pending'`, groupID, time.Now()).Scan(&ids).Error
	if err != nil {
		return nil, fmt.Errorf("list pending invitees: %w", err)
	}
	pending := make(map[string]bool, len(ids))
	for _, id := range ids {
		pending[id] = true
	}
	return pending, nil
}

func activeMembers(db *gorm.DB, groupID string) (map[string]bool, error) {
	var ids []string
	err := db.Raw("SELECT user_id FROM group_members WHERE group_id = ? AND left_at IS NULL", groupID).Scan(&ids).Error
	if err != nil {
		return nil, fmt.Errorf("list member ids: %w", err)
	}
	members := make(map[string]bool, len(ids))
	for _, id := range ids {
		members[id] = true
	}
	return members, nil
}

// openGroup locks the nhóm and refuses one whose chuyến đi is over.
func openGroup(tx *gorm.DB, groupID string) error {
	trip, err := lockGroup(tx, groupID)
	if err != nil {
		return err
	}
	if trip.ArchivedAt != nil {
		return model.ErrTripArchived
	}
	if trip.Status == model.TripEnded {
		return model.ErrTripEnded
	}
	return nil
}

func insertInvite(tx *gorm.DB, p CreateInviteParams, kind model.InviteType) (string, error) {
	row := invitationRow{GroupID: p.GroupID, SenderID: p.SenderID, Type: kind, Token: p.Token, ExpiresAt: p.ExpiresAt}
	if err := tx.Create(&row).Error; err != nil {
		return "", fmt.Errorf("insert invitation: %w", mapErr(err))
	}
	return row.InviteID, nil
}

func (r *inviteRepository) CreateDirect(ctx context.Context, p CreateInviteParams, invitees []model.Person,
	newToken func() string) (model.InviteResult, error) {
	var result model.InviteResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result = model.InviteResult{}
		if err := openGroup(tx, p.GroupID); err != nil {
			return err
		}
		members, err := activeMembers(tx, p.GroupID)
		if err != nil {
			return err
		}
		if len(members) >= p.MaxMembers {
			return model.GroupFull(p.MaxMembers)
		}
		pending, err := pendingInvitees(tx, p.GroupID)
		if err != nil {
			return err
		}
		onlyMembers := true
		for _, person := range invitees {
			switch {
			case members[person.UserID]:
				result.Skipped = append(result.Skipped, model.SkippedInvitee{Person: person, Reason: model.SkipMember})
			case pending[person.UserID]:
				onlyMembers = false
				result.Skipped = append(result.Skipped, model.SkippedInvitee{Person: person, Reason: model.SkipPending})
			default:
				result.Invited = append(result.Invited, person.UserID)
			}
		}
		if len(result.Invited) == 0 {
			if onlyMembers {
				return model.ErrAlreadyMember
			}
			return model.ErrInvitePending
		}
		for _, userID := range result.Invited {
			own := p
			own.Token = newToken()
			inviteID, err := insertInvite(tx, own, model.InviteDirect)
			if err != nil {
				return err
			}
			err = tx.Exec(`INSERT INTO invitation_recipients (invite_id, user_id, channel) VALUES (?, ?, 'in_app')`,
				inviteID, userID).Error
			if err != nil {
				return fmt.Errorf("insert recipient: %w", err)
			}
			result.InviteIDs = append(result.InviteIDs, inviteID)
		}
		return nil
	})
	if err != nil {
		return model.InviteResult{}, err
	}
	return result, nil
}

func (r *inviteRepository) CreateLink(ctx context.Context, p CreateInviteParams) (string, error) {
	var id string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := openGroup(tx, p.GroupID); err != nil {
			return err
		}
		err := tx.Table("invitations").Where("group_id = ? AND type = 'link' AND status = 'active'", p.GroupID).
			Update("status", inviteRevoked).Error
		if err != nil {
			return fmt.Errorf("revoke old link: %w", err)
		}
		id, err = insertInvite(tx, p, model.InviteLink)
		return err
	})
	return id, err
}

func (r *inviteRepository) MoveLink(ctx context.Context, groupID string, expiresAt time.Time) (string, error) {
	var id string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := openGroup(tx, groupID); err != nil {
			return err
		}
		var rows []invitationRow
		err := tx.Where("group_id = ? AND type = 'link' AND status = 'active'", groupID).Limit(1).Find(&rows).Error
		if err != nil {
			return fmt.Errorf("find link: %w", err)
		}
		if len(rows) == 0 {
			return model.ErrInviteNotFound
		}
		if err := liveInvite(rows[0]); err != nil {
			return err
		}
		id = rows[0].InviteID
		if err := tx.Table("invitations").Where("invite_id = ?", id).Update("expires_at", expiresAt).Error; err != nil {
			return fmt.Errorf("move link expiry: %w", err)
		}
		return nil
	})
	return id, err
}

type inviteViewRow struct {
	Invite      invitationRow `gorm:"embedded"`
	TripID      string
	TripName    string
	DisplayName string
	AvatarURL   *string
}

func (r *inviteRepository) find(ctx context.Context, where string, args ...any) ([]model.Invitation, error) {
	db := r.db.WithContext(ctx)
	var rows []inviteViewRow
	err := db.Table("invitations AS i").
		Select("i.*, trips.trip_id, trips.name AS trip_name, t.display_name, t.avatar_url").
		Joins("JOIN trips ON trips.group_id = i.group_id").
		Joins("JOIN travelers t ON t.user_id = i.sender_id").
		Where(where, args...).Order("i.created_at DESC").Order("i.invite_id").Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list invitations: %w", err)
	}
	invitations := make([]model.Invitation, 0, len(rows))
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		invite := row.Invite
		sender := personRow{UserID: invite.SenderID, DisplayName: row.DisplayName, AvatarURL: row.AvatarURL}
		invitations = append(invitations, model.Invitation{
			ID: invite.InviteID, GroupID: invite.GroupID, TripID: row.TripID, TripName: row.TripName,
			Type: invite.Type, Token: invite.Token, Revoked: invite.Status == inviteRevoked,
			CreatedAt: invite.CreatedAt, ExpiresAt: invite.ExpiresAt, Sender: sender.toModel(),
		})
		ids = append(ids, invite.InviteID)
	}
	if len(ids) == 0 {
		return invitations, nil
	}
	var recipients []struct {
		Person         personRow `gorm:"embedded"`
		InviteID       string
		ResponseStatus model.InviteResponse
	}
	err = db.Raw(`SELECT r.invite_id, r.response_status, t.user_id, t.display_name, t.avatar_url
		FROM invitation_recipients r JOIN travelers t ON t.user_id = r.user_id
		WHERE r.invite_id IN ? ORDER BY t.display_name, t.user_id`, ids).Scan(&recipients).Error
	if err != nil {
		return nil, fmt.Errorf("list recipients: %w", err)
	}
	for i := range invitations {
		for _, row := range recipients {
			if row.InviteID == invitations[i].ID {
				invitations[i].Recipients = append(invitations[i].Recipients,
					model.InviteRecipient{Person: row.Person.toModel(), Response: row.ResponseStatus})
			}
		}
	}
	return invitations, nil
}

func (r *inviteRepository) one(ctx context.Context, where string, arg any) (model.Invitation, error) {
	found, err := r.find(ctx, where, arg)
	if err != nil {
		return model.Invitation{}, err
	}
	if len(found) == 0 {
		return model.Invitation{}, model.ErrInviteNotFound
	}
	return found[0], nil
}

func (r *inviteRepository) Get(ctx context.Context, inviteID string) (model.Invitation, error) {
	return r.one(ctx, "i.invite_id = ?", inviteID)
}

func (r *inviteRepository) ByToken(ctx context.Context, token string) (model.Invitation, error) {
	return r.one(ctx, "i.token = ?", token)
}

const pendingRecipient = `EXISTS (SELECT 1 FROM invitation_recipients r
	WHERE r.invite_id = i.invite_id AND r.response_status = 'pending')`

func (r *inviteRepository) ListOpen(ctx context.Context, groupID string) ([]model.Invitation, error) {
	return r.find(ctx, "i.group_id = ? AND i.status = 'active' AND i.expires_at > ? AND (i.type = 'link' OR "+pendingRecipient+")",
		groupID, time.Now())
}

func (r *inviteRepository) ListForRecipient(ctx context.Context, userID string) ([]model.Invitation, error) {
	return r.find(ctx, `i.status = 'active' AND i.expires_at > ? AND trips.status <> 'ended'
		AND EXISTS (SELECT 1 FROM invitation_recipients r WHERE r.invite_id = i.invite_id AND r.user_id = ? AND r.response_status = 'pending')
		AND NOT EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = i.group_id AND m.user_id = ? AND m.left_at IS NULL)`,
		time.Now(), userID, userID)
}

// lockInvite locks the lời mời's nhóm, then reads it again so a concurrent revoke is seen.
func lockInvite(tx *gorm.DB, inviteID string) (invitationRow, error) {
	var row invitationRow
	read := func() error {
		err := tx.First(&row, "invite_id = ?", inviteID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ErrInviteNotFound
		}
		return err
	}
	if err := read(); err != nil {
		return row, err
	}
	if _, err := lockGroup(tx, row.GroupID); err != nil {
		return row, err
	}
	return row, read()
}

func liveInvite(row invitationRow) error {
	if row.Status == inviteRevoked {
		return model.ErrInviteRevoked
	}
	if !row.ExpiresAt.After(time.Now()) {
		return model.ErrInviteExpired
	}
	return nil
}

func (r *inviteRepository) Revoke(ctx context.Context, inviteID string) ([]string, error) {
	var pending []string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := lockInvite(tx, inviteID)
		if err != nil {
			return err
		}
		if err := liveInvite(row); err != nil {
			return err
		}
		err = tx.Raw("SELECT user_id FROM invitation_recipients WHERE invite_id = ? AND response_status = 'pending'", inviteID).
			Scan(&pending).Error
		if err != nil {
			return fmt.Errorf("list pending recipients: %w", err)
		}
		// A link has no recipients to wait for; it can always be taken back while it works.
		if row.Type == model.InviteDirect && len(pending) == 0 {
			return model.ErrNoPendingRecipient
		}
		return tx.Table("invitations").Where("invite_id = ?", inviteID).Update("status", inviteRevoked).Error
	})
	return pending, err
}

func recipientResponse(tx *gorm.DB, inviteID, userID string) (model.InviteResponse, error) {
	var response model.InviteResponse
	err := tx.Raw("SELECT response_status FROM invitation_recipients WHERE invite_id = ? AND user_id = ?", inviteID, userID).
		Scan(&response).Error
	if err != nil {
		return "", fmt.Errorf("read recipient: %w", err)
	}
	return response, nil
}

func (r *inviteRepository) Accept(ctx context.Context, inviteID, userID string, maxMembers int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := lockInvite(tx, inviteID)
		if err != nil {
			return err
		}
		response, err := recipientResponse(tx, inviteID, userID)
		if err != nil {
			return err
		}
		// Someone else's direct lời mời does not exist as far as this person can tell.
		if row.Type == model.InviteDirect && response == "" {
			return model.ErrInviteNotFound
		}
		if err := liveInvite(row); err != nil {
			return err
		}
		if err := openGroup(tx, row.GroupID); err != nil {
			return err
		}
		members, err := activeMembers(tx, row.GroupID)
		if err != nil {
			return err
		}
		if members[userID] {
			return model.ErrAlreadyMember
		}
		if row.Type == model.InviteDirect && response != model.InvitePending {
			return model.ErrInviteAnswered
		}
		if len(members) >= maxMembers {
			return model.GroupFull(maxMembers)
		}
		if err := (&memberRepository{db: tx}).Add(ctx, AddMemberParams{GroupID: row.GroupID, UserID: userID}); err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO invitation_recipients (invite_id, user_id, response_status, responded_at)
			VALUES (?, ?, 'accepted', now())
			ON CONFLICT (invite_id, user_id) DO UPDATE SET response_status = 'accepted', responded_at = now()`,
			inviteID, userID).Error
	})
}

func (r *inviteRepository) Decline(ctx context.Context, inviteID, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := lockInvite(tx, inviteID)
		if err != nil {
			return err
		}
		response, err := recipientResponse(tx, inviteID, userID)
		if err != nil {
			return err
		}
		if row.Type != model.InviteDirect || response == "" {
			return model.ErrInviteNotFound
		}
		if err := liveInvite(row); err != nil {
			return err
		}
		if response != model.InvitePending {
			return model.ErrInviteAnswered
		}
		return tx.Exec(`UPDATE invitation_recipients SET response_status = 'declined', responded_at = now()
			WHERE invite_id = ? AND user_id = ?`, inviteID, userID).Error
	})
}

func (r *inviteRepository) DeclineLink(ctx context.Context, inviteID, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := lockInvite(tx, inviteID)
		if err != nil {
			return err
		}
		if err := liveInvite(row); err != nil {
			return err
		}
		members, err := activeMembers(tx, row.GroupID)
		if err != nil {
			return err
		}
		if members[userID] {
			return model.ErrAlreadyMember
		}
		return tx.Exec(`INSERT INTO invitation_recipients (invite_id, user_id, response_status, responded_at)
			VALUES (?, ?, 'declined', now())
			ON CONFLICT (invite_id, user_id) DO UPDATE SET response_status = 'declined', responded_at = now()`,
			inviteID, userID).Error
	})
}
