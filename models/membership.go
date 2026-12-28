package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	MembershipRoleGamemaster = "gamemaster"
	MembershipRolePlayer     = "player"

	MembershipStatusActive  = "active"
	MembershipStatusRetired = "retired"
)

type Membership struct {
	model.Model

	ID             int64      `json:"id"`
	GameID         int64      `json:"game_id"`
	GameInstanceID *int64     `json:"game_instance_id"`
	UserID         int64      `json:"user_id"`
	Role           string     `json:"role"`
	Status         string     `json:"status" db:",default"`
	RetiredAt      *time.Time `json:"retired_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Game         *Game         `json:"game,omitzero" model:"belongs_to"`
	GameInstance *GameInstance `json:"game_instance,omitzero" model:"belongs_to"`
	User         *User         `json:"user,omitzero" model:"belongs_to"`
}

func (m Membership) Active() bool {
	return m.Status == MembershipStatusActive
}
