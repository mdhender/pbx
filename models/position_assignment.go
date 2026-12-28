package models

import (
	"time"

	"go.laravel.com/model"
)

type PositionAssignment struct {
	model.Model

	ID             int64      `json:"id"`
	GameInstanceID int64      `json:"game_instance_id"`
	PositionID     int64      `json:"position_id"`
	MembershipID   int64      `json:"membership_id"`
	AssignedBy     *int64     `json:"assigned_by"`
	AssignedAt     time.Time  `json:"assigned_at"`
	EndedAt        *time.Time `json:"ended_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Position   *Position   `json:"position,omitzero" model:"belongs_to"`
	Membership *Membership `json:"membership,omitzero" model:"belongs_to"`
}

func (pa PositionAssignment) Current() bool {
	return pa.EndedAt == nil
}
