package models

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/model"
)

const RoleAdministrator = "administrator"

type Invitation struct {
	model.Model

	ID         int64      `json:"id"`
	TokenHash  string     `json:"-"`
	Email      string     `json:"email"`
	SiteRole       *string    `json:"site_role"`
	GameID         *int64     `json:"game_id"`
	GameInstanceID *int64     `json:"game_instance_id"`
	Role           *string    `json:"role"`
	PositionID *int64     `json:"position_id"`
	InvitedBy  *int64     `json:"invited_by"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	AcceptedBy *int64     `json:"accepted_by"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (i Invitation) Status(now time.Time) string {
	switch {
	case i.RevokedAt != nil:
		return "Revoked"
	case i.AcceptedAt != nil:
		return "Accepted"
	case !i.ExpiresAt.After(now):
		return "Expired"
	default:
		return "Pending"
	}
}

func (i Invitation) Pending(now time.Time) bool {
	return i.Status(now) == "Pending"
}

func (i Invitation) Scope() string {
	if i.SiteRole != nil && *i.SiteRole == RoleAdministrator {
		return "Site administrator"
	}
	if i.GameID == nil && i.GameInstanceID == nil {
		return "Site"
	}
	if i.Role != nil && *i.Role == "gamemaster" {
		return "Gamemaster"
	}
	return "Player"
}

func GenerateInvitationToken() (raw, hash string) {
	raw = rand.Text()
	return raw, HashInvitationToken(raw)
}

func HashInvitationToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
