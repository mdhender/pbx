package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

type SiteSettings struct {
	model.Model

	ID                       int64     `json:"id"`
	SiteName                 string    `json:"site_name"`
	InvitationLifetimeDays   int       `json:"invitation_lifetime_days"`
	ResetLifetimeMinutes     int       `json:"reset_lifetime_minutes"`
	MaxUploadBytes           int64     `json:"max_upload_bytes"`
	DefaultGameQuotaBytes    int64     `json:"default_game_quota_bytes"`
	DeletedFileRetentionDays int       `json:"deleted_file_retention_days"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

func (SiteSettings) TableName() string { return "site_settings" }

func CurrentSiteSettings(ctx context.Context) (SiteSettings, error) {
	settings, err := model.Find[SiteSettings](ctx, 1)
	if err != nil {
		return SiteSettings{
			ID:                       1,
			SiteName:                 "PBeM Exchange",
			InvitationLifetimeDays:   7,
			ResetLifetimeMinutes:     60,
			MaxUploadBytes:           10485760,
			DefaultGameQuotaBytes:    5368709120,
			DeletedFileRetentionDays: 30,
		}, err
	}

	return settings, nil
}
