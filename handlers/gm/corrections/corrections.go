package corrections

import (
	"context"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type CorrectReportForm struct {
	Reason string      `json:"reason"`
	File   *web.Upload `json:"file"`
}

func Store(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}
	if !instance.Active() {
		return web.Invalid("file", "This game instance is archived and cannot be changed.")
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	orig, err := model.FromRoute[models.GameFile](r, "file")
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameInstanceID != instance.ID || orig.GameInstanceID != instance.ID || orig.TurnID == nil || *orig.TurnID != turn.ID {
		return web.Abort(http.StatusNotFound)
	}
	if turn.State != models.TurnStatePublished || orig.PublishedAt == nil || orig.DeletedAt != nil {
		return web.Invalid("file", "Corrections can only be published for a published report on a published turn.")
	}

	form, err := r.Bind[CorrectReportForm]()
	if err != nil {
		return web.Fail(err)
	}
	reason := strings.TrimSpace(form.Reason)
	if reason == "" {
		return web.Invalid("reason", "A reason for the correction is required.")
	}
	if len(reason) > 500 {
		return web.Invalid("reason", "The correction reason must be at most 500 characters.")
	}
	if form.File == nil {
		return web.Invalid("file", "Choose a replacement report file.")
	}

	settings, _ := models.CurrentSiteSettings(r)
	if form.File.Size > settings.MaxUploadBytes {
		return web.Invalid("file", models.ErrFileTooLarge.Error())
	}
	if err := models.CheckInstanceQuota(r, &instance, form.File.Size); err != nil {
		return web.Invalid("file", err.Error())
	}

	name, err := models.SanitizeFilename(form.File.Name)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	f, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	data, readErr := io.ReadAll(f)
	_ = f.Close()
	if readErr != nil {
		return web.Fail(readErr)
	}

	actor := models.CurrentUser(r)
	now := date.Now(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		key, digest, err := models.StoreBlob(ctx, instance.ID, data)
		if err != nil {
			return err
		}

		orig.DeletedAt = &now
		if err := model.Save(ctx, &orig); err != nil {
			return err
		}

		origID := orig.ID
		replacement := models.GameFile{
			GameInstanceID: instance.ID,
			TurnID:         &turn.ID,
			PositionID:     orig.PositionID,
			Category:       orig.Category,
			UploadedBy:     actor.ID,
			StorageKey:     key,
			OriginalName:   name,
			ContentType:    form.File.ContentType(),
			SizeBytes:      int64(len(data)),
			SHA256:         digest,
			Version:        orig.Version + 1,
			ReplacesFileID: &origID,
			PublishedAt:    &now,
		}
		if err := model.Create(ctx, &replacement); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &instance.GameID, "report.correct", "game_file", &replacement.ID, map[string]any{
			"replaces_file_id": orig.ID,
			"reason":           reason,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The corrected report has been published as a new version.")
	return web.RedirectRoute("gm.turns.show", &instance, &turn)
}
