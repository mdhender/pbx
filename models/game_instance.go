package models

import (
	"time"

	"go.laravel.com/model"
)

type GameInstance struct {
	model.Model

	ID               int64      `json:"id"`
	GameID           int64      `json:"game_id"`
	Slug             string     `json:"slug"`
	Name             string     `json:"name"`
	Status           string     `json:"status" db:",default"`
	AcceptLateOrders bool       `json:"accept_late_orders" db:",default"`
	QuotaBytes       *int64     `json:"quota_bytes"`
	ArchivedAt       *time.Time `json:"archived_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Game        *Game        `json:"game,omitzero" model:"belongs_to"`
	Memberships []Membership `json:"memberships,omitzero" model:"has_many"`
}

func (GameInstance) TableName() string { return "game_instances" }

func (gi GameInstance) Active() bool {
	return gi.Status == GameStatusActive
}

func (gi GameInstance) FullSlug() string {
	if gi.Game != nil && gi.Game.Slug != "" {
		return gi.Game.Slug + "-" + gi.Slug
	}
	return gi.Slug
}

func InstanceFromRoute(r model.Request) (GameInstance, error) {
	return model.Query[GameInstance]().With("game").FromRoute(r)
}
