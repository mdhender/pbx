package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	GameStatusActive   = "active"
	GameStatusArchived = "archived"
)

type Game struct {
	model.Model

	ID               int64      `json:"id"`
	Slug             string     `json:"slug"`
	Name             string     `json:"name"`
	Status           string     `json:"status" db:",default"`
	AcceptLateOrders bool       `json:"accept_late_orders" db:",default"`
	QuotaBytes       *int64     `json:"quota_bytes"`
	ArchivedAt       *time.Time `json:"archived_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	Memberships []Membership `json:"memberships,omitzero" model:"has_many"`
}

func (g Game) Active() bool {
	return g.Status == GameStatusActive
}
