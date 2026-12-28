package content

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
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type UploadContentForm struct {
	Files []*web.Upload `json:"files"`
}

func Index(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	resources, err := model.Query[models.GameFile]().
		WhereEq("game_id", game.ID).
		WhereEq("category", models.FileCategoryResource).
		WhereNull("deleted_at").
		OrderBy("original_name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	working, err := model.Query[models.GameFile]().
		WhereEq("game_id", game.ID).
		WhereEq("category", models.FileCategoryGMWorking).
		WhereNull("deleted_at").
		OrderBy("original_name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("gm/Content", inertia.Props{
		"game":      game,
		"resources": resources,
		"working":   working,
	})
}

func StoreResource(r *web.Request) *web.Response {
	return storeCategory(r, models.FileCategoryResource, "resource.upload", "Game resources have been uploaded.")
}

func StoreWorking(r *web.Request) *web.Response {
	return storeCategory(r, models.FileCategoryGMWorking, "working.upload", "GM working files have been uploaded.")
}

func DestroyResource(r *web.Request) *web.Response {
	return destroyCategory(r, models.FileCategoryResource, "resource.delete", "The game resource has been removed.")
}

func DestroyWorking(r *web.Request) *web.Response {
	return destroyCategory(r, models.FileCategoryGMWorking, "working.delete", "The GM working file has been removed.")
}

func storeCategory(r *web.Request, category, action, successMsg string) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}
	if !game.Active() {
		return web.Invalid("files", "This game is archived and cannot be changed.")
	}

	form, err := r.Bind[UploadContentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Files) == 0 {
		return web.Invalid("files", "Choose at least one file to upload.")
	}

	settings, _ := models.CurrentSiteSettings(r)
	type pending struct {
		name        string
		contentType string
		data        []byte
	}
	items := make([]pending, 0, len(form.Files))
	var totalBytes int64
	for _, u := range form.Files {
		name, err := models.SanitizeFilename(u.Name)
		if err != nil {
			return web.Invalid("files", err.Error())
		}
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
		items = append(items, pending{name: name, contentType: u.ContentType(), data: data})
	}

	if err := models.CheckGameQuota(r, &game, totalBytes); err != nil {
		return web.Invalid("files", err.Error())
	}

	actor := models.CurrentUser(r)
	now := date.Now(r)
	var notFound *db.NotFoundError

	err = db.Transaction(r, func(ctx context.Context) error {
		for _, item := range items {
			key, digest, err := models.StoreBlob(ctx, game.ID, item.data)
			if err != nil {
				return err
			}

			existing, err := model.Query[models.GameFile]().
				WhereEq("game_id", game.ID).
				WhereEq("category", category).
				WhereEq("original_name", item.name).
				WhereNull("deleted_at").
				First(ctx)
			if err != nil && !errors.As(err, &notFound) {
				return err
			}
			version := 1
			var replacesID *int64
			if err == nil {
				version = existing.Version + 1
				eid := existing.ID
				replacesID = &eid
				existing.DeletedAt = &now
				if err := model.Save(ctx, &existing); err != nil {
					return err
				}
			}

			gf := models.GameFile{
				GameID:         game.ID,
				Category:       category,
				UploadedBy:     actor.ID,
				StorageKey:     key,
				OriginalName:   item.name,
				ContentType:    item.contentType,
				SizeBytes:      int64(len(item.data)),
				SHA256:         digest,
				Version:        version,
				ReplacesFileID: replacesID,
			}
			if err := model.Create(ctx, &gf); err != nil {
				return err
			}
			if err := models.RecordAudit(ctx, &actor.ID, &game.ID, action, "game_file", &gf.ID, nil); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", successMsg)
	return web.RedirectRoute("gm.content.index", &game)
}

func destroyCategory(r *web.Request, category, action, successMsg string) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}
	if !game.Active() {
		return web.Invalid("file", "This game is archived and cannot be changed.")
	}

	gf, err := model.FromRoute[models.GameFile](r, "file")
	if err != nil {
		return web.Fail(err)
	}
	if gf.GameID != game.ID || gf.Category != category || gf.DeletedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	now := date.Now(r)
	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		gf.DeletedAt = &now
		if err := model.Save(ctx, &gf); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &game.ID, action, "game_file", &gf.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", successMsg)
	return web.RedirectRoute("gm.content.index", &game)
}
