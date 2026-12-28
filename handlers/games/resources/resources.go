package resources

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Index(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.PlayInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	files, err := model.Query[models.GameFile]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("category", models.FileCategoryResource).
		WhereNull("deleted_at").
		OrderBy("original_name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("games/Resources", inertia.Props{
		"game":      instance,
		"resources": files,
	})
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
	if gf.GameInstanceID != instance.ID || gf.Category != models.FileCategoryResource || gf.DeletedAt != nil || gf.PurgedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskDownload(storage.From(r), gf.StorageKey, gf.OriginalName)
}
