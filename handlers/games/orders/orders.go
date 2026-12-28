package orders

import (
	"context"
	"errors"
	"io"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type UploadOrders struct {
	PositionID int64         `json:"position_id"`
	Files      []*web.Upload `json:"files"`
}

func Store(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SubmitOrders(&instance)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[UploadOrders]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Files) == 0 {
		return web.Invalid("files", "Choose at least one order file to upload.")
	}
	if len(form.Files) > 20 {
		return web.Invalid("files", "Too many files uploaded at once (maximum 20).")
	}

	user := models.CurrentUser(r)
	membership, err := model.Query[models.Membership]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("user_id", user.ID).
		WhereEq("role", models.MembershipRolePlayer).
		WhereEq("status", models.MembershipStatusActive).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	holdsPosition, err := model.Query[models.PositionAssignment]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("position_id", form.PositionID).
		WhereEq("membership_id", membership.ID).
		WhereNull("ended_at").
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !holdsPosition {
		return web.Invalid("position_id", "You do not currently control that position.")
	}

	var notFound *db.NotFoundError
	turn, err := model.Query[models.Turn]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("state", models.TurnStateOpen).
		First(r)
	if errors.As(err, &notFound) {
		return web.Invalid("files", "No turn is currently open for orders.")
	}
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	if !turn.AcceptingOrders(now, instance.AcceptLateOrders) {
		return web.Invalid("files", "The submission deadline has passed and this instance does not accept late orders.")
	}

	settings, _ := models.CurrentSiteSettings(r)
	type pendingUpload struct {
		name        string
		contentType string
		data        []byte
	}
	uploads := make([]pendingUpload, 0, len(form.Files))
	seenNames := make(map[string]bool, len(form.Files))
	var totalBytes int64

	for _, u := range form.Files {
		name, err := models.SanitizeFilename(u.Name)
		if err != nil {
			return web.Invalid("files", "One of the uploaded filenames is not valid.")
		}
		if seenNames[name] {
			return web.Invalid("files", "Cannot upload two files with the same name at once.")
		}
		seenNames[name] = true

		if u.Size > settings.MaxUploadBytes {
			return web.Invalid("files", models.ErrFileTooLarge.Error())
		}
		totalBytes += u.Size

		f, err := u.Open()
		if err != nil {
			return web.Fail(err)
		}
		data, readErr := io.ReadAll(f)
		_ = f.Close()
		if readErr != nil {
			return web.Fail(readErr)
		}

		uploads = append(uploads, pendingUpload{
			name:        name,
			contentType: u.ContentType(),
			data:        data,
		})
	}

	if err := models.CheckInstanceQuota(r, &instance, totalBytes); err != nil {
		return web.Invalid("files", err.Error())
	}

	replacedAny := false
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, up := range uploads {
			key, digest, err := models.StoreBlob(ctx, instance.ID, up.data)
			if err != nil {
				return err
			}

			version := 1
			var replacesID *int64
			existing, err := model.Query[models.GameFile]().
				WhereEq("game_instance_id", instance.ID).
				WhereEq("turn_id", turn.ID).
				WhereEq("position_id", form.PositionID).
				WhereEq("category", models.FileCategoryOrder).
				WhereEq("original_name", up.name).
				WhereNull("deleted_at").
				First(ctx)
			if err != nil && !errors.As(err, &notFound) {
				return err
			}
			if err == nil {
				replacedAny = true
				version = existing.Version + 1
				id := existing.ID
				replacesID = &id
				existing.DeletedAt = &now
				if err := model.Save(ctx, &existing); err != nil {
					return err
				}
			}

			gf := models.GameFile{
				GameInstanceID: instance.ID,
				TurnID:         &turn.ID,
				PositionID:     &form.PositionID,
				Category:       models.FileCategoryOrder,
				UploadedBy:     user.ID,
				StorageKey:     key,
				OriginalName:   up.name,
				ContentType:    up.contentType,
				SizeBytes:      int64(len(up.data)),
				SHA256:         digest,
				Version:        version,
				ReplacesFileID: replacesID,
			}
			if err := model.Create(ctx, &gf); err != nil {
				return err
			}
			if err := models.RecordAudit(ctx, &user.ID, &instance.GameID, "order.upload", "game_file", &gf.ID, nil); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	if replacedAny {
		inertia.Flash(r, "status", "Your orders have been updated. Earlier versions with the same filename were replaced.")
	} else {
		inertia.Flash(r, "status", "Your orders have been received.")
	}

	return web.RedirectRoute("games.show", &instance)
}

func Show(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PlayInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	gf, err := model.FromRoute[models.GameFile](r, "file")
	if err != nil {
		return web.Fail(err)
	}
	if gf.GameInstanceID != instance.ID || gf.Category != models.FileCategoryOrder || gf.PositionID == nil || gf.PurgedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)
	membership, err := model.Query[models.Membership]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("user_id", user.ID).
		WhereEq("role", models.MembershipRolePlayer).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	everHeld, err := model.Query[models.PositionAssignment]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("position_id", *gf.PositionID).
		WhereEq("membership_id", membership.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !everHeld {
		return web.Abort(http.StatusForbidden)
	}

	return web.DiskDownload(storage.From(r), gf.StorageKey, gf.OriginalName)
}

func Destroy(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SubmitOrders(&instance)); err != nil {
		return web.Fail(err)
	}

	gf, err := model.FromRoute[models.GameFile](r, "file")
	if err != nil {
		return web.Fail(err)
	}
	if gf.GameInstanceID != instance.ID || gf.Category != models.FileCategoryOrder || gf.PositionID == nil || gf.TurnID == nil || gf.DeletedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	user := models.CurrentUser(r)
	membership, err := model.Query[models.Membership]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("user_id", user.ID).
		WhereEq("role", models.MembershipRolePlayer).
		WhereEq("status", models.MembershipStatusActive).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	holdsPosition, err := model.Query[models.PositionAssignment]().
		WhereEq("position_id", *gf.PositionID).
		WhereEq("membership_id", membership.ID).
		WhereNull("ended_at").
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !holdsPosition {
		return web.Abort(http.StatusForbidden)
	}

	turn, err := model.Find[models.Turn](r, *gf.TurnID)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	if !turn.AcceptingOrders(now, instance.AcceptLateOrders) {
		return web.Invalid("order", "Orders cannot be deleted after the turn is locked or closed.")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		gf.DeletedAt = &now
		if err := model.Save(ctx, &gf); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &user.ID, &instance.GameID, "order.delete", "game_file", &gf.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The order file has been removed from your current submission.")

	return web.RedirectRoute("games.show", &instance)
}
