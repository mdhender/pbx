package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	PositionStatusActive  = "active"
	PositionStatusRetired = "retired"
)

type Position struct {
	model.Model

	ID          int64      `json:"id"`
	GameID      int64      `json:"game_id"`
	Identifier  string     `json:"identifier"`
	DisplayName *string    `json:"display_name"`
	Status      string     `json:"status" db:",default"`
	RetiredAt   *time.Time `json:"retired_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Game        *Game                `json:"game,omitzero" model:"belongs_to"`
	Assignments []PositionAssignment `json:"assignments,omitzero" model:"has_many"`
}

func (p Position) Active() bool {
	return p.Status == PositionStatusActive
}

func (p Position) Label() string {
	if p.DisplayName != nil && *p.DisplayName != "" {
		return p.Identifier + " — " + *p.DisplayName
	}
	return p.Identifier
}
