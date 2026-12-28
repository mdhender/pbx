package settings

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

const bytesPerMB = 1024 * 1024

type UpdateSettings struct {
	SiteName                 string `json:"site_name"`
	InvitationLifetimeDays   int    `json:"invitation_lifetime_days"`
	ResetLifetimeMinutes     int    `json:"reset_lifetime_minutes"`
	MaxUploadMB              int64  `json:"max_upload_mb"`
	DefaultGameQuotaMB       int64  `json:"default_game_quota_mb"`
	DeletedFileRetentionDays int    `json:"deleted_file_retention_days"`
}

func (UpdateSettings) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.AccessAdmin())
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SiteName, rule.Required, rule.Max(80)),
		rule.Field(&f.InvitationLifetimeDays, rule.Required, rule.Min(1), rule.Max(30)),
		rule.Field(&f.ResetLifetimeMinutes, rule.Required, rule.Min(5), rule.Max(1440)),
		rule.Field(&f.MaxUploadMB, rule.Required, rule.Min(1), rule.Max(500)),
		rule.Field(&f.DefaultGameQuotaMB, rule.Required, rule.Min(1), rule.Max(1048576)),
		rule.Field(&f.DeletedFileRetentionDays, rule.Min(0), rule.Max(3650)),
	)
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	s, err := models.CurrentSiteSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Settings", inertia.Props{
		"settings": map[string]any{
			"site_name":                   s.SiteName,
			"invitation_lifetime_days":    s.InvitationLifetimeDays,
			"reset_lifetime_minutes":      s.ResetLifetimeMinutes,
			"max_upload_mb":               s.MaxUploadBytes / bytesPerMB,
			"default_game_quota_mb":       s.DefaultGameQuotaBytes / bytesPerMB,
			"deleted_file_retention_days": s.DeletedFileRetentionDays,
		},
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	s, err := models.CurrentSiteSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		s.SiteName = form.SiteName
		s.InvitationLifetimeDays = form.InvitationLifetimeDays
		s.ResetLifetimeMinutes = form.ResetLifetimeMinutes
		s.MaxUploadBytes = form.MaxUploadMB * bytesPerMB
		s.DefaultGameQuotaBytes = form.DefaultGameQuotaMB * bytesPerMB
		s.DeletedFileRetentionDays = form.DeletedFileRetentionDays

		if err := model.Save(ctx, &s); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, nil, "site.settings.update", "site_settings", &s.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Site settings have been saved.")

	return web.RedirectRoute("admin.settings.edit")
}
