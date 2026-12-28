package storage

import (
	"context"
	"fmt"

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

type GameStorageRow struct {
	ID            int64  `json:"id"`
	GameName      string `json:"game_name"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	UsedBytes     int64  `json:"used_bytes"`
	QuotaBytes    int64  `json:"quota_bytes"`
	CustomQuotaMB *int64 `json:"custom_quota_mb"`
}

type UpdateQuota struct {
	QuotaMB *int64 `json:"quota_mb"`
}

func (UpdateQuota) Authorize(r *web.Request) error {
	return auth.Authorize(r, policies.AccessAdmin())
}

func (f *UpdateQuota) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.QuotaMB, rule.Min(1), rule.Max(1048576)),
	)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	instances, err := model.Query[models.GameInstance]().With("game").OrderBy("game_id").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, _ := models.CurrentSiteSettings(r)

	rows := make([]GameStorageRow, 0, len(instances))
	var totalUsed int64
	for _, inst := range instances {
		used, err := models.InstanceStorageUsedBytes(r, inst.ID)
		if err != nil {
			return web.Fail(err)
		}
		quota, err := models.EffectiveInstanceQuotaBytes(r, &inst)
		if err != nil {
			return web.Fail(err)
		}
		var customMB *int64
		if inst.QuotaBytes != nil {
			mb := *inst.QuotaBytes / bytesPerMB
			customMB = &mb
		}
		gameName := ""
		if inst.Game != nil {
			gameName = inst.Game.Name
		}
		totalUsed += used
		rows = append(rows, GameStorageRow{
			ID:            inst.ID,
			GameName:      gameName,
			Name:          inst.Name,
			Slug:          inst.FullSlug(),
			UsedBytes:     used,
			QuotaBytes:    quota,
			CustomQuotaMB: customMB,
		})
	}

	eligible, err := models.PurgeExpiredDeletedFiles(r, nil, true)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Storage", inertia.Props{
		"games":                rows,
		"total_used_bytes":     totalUsed,
		"default_quota_mb":     settings.DefaultGameQuotaBytes / bytesPerMB,
		"retention_days":       settings.DeletedFileRetentionDays,
		"purge_eligible_files": eligible.PurgedFiles,
		"purge_eligible_bytes": eligible.ReclaimedBytes,
	})
}

func UpdateGameQuota(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateQuota]()
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		if form.QuotaMB == nil {
			instance.QuotaBytes = nil
		} else {
			b := *form.QuotaMB * bytesPerMB
			instance.QuotaBytes = &b
		}
		if err := model.Save(ctx, &instance); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "storage.quota.update", "game_instance", &instance.ID, map[string]any{
			"quota_bytes": instance.QuotaBytes,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Instance storage quota has been updated.")
	return web.RedirectRoute("admin.storage.show")
}

func Purge(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	res, err := models.PurgeExpiredDeletedFiles(r, &actor.ID, false)
	if err != nil {
		return web.Fail(err)
	}

	if res.PurgedFiles == 0 {
		inertia.Flash(r, "status", "No soft-deleted files were past the retention period.")
	} else {
		inertia.Flash(r, "status", fmt.Sprintf("Purged %d expired soft-deleted file(s) from disk.", res.PurgedFiles))
	}

	return web.RedirectRoute("admin.storage.show")
}
