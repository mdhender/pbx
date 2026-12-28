package reports

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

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
	if gf.GameInstanceID != instance.ID ||
		(gf.Category != models.FileCategorySharedReport && gf.Category != models.FileCategoryPrivateReport) ||
		gf.PublishedAt == nil ||
		gf.DeletedAt != nil ||
		gf.PurgedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	if gf.Category == models.FileCategoryPrivateReport {
		if gf.PositionID == nil {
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
	}

	return web.DiskDownload(storage.From(r), gf.StorageKey, gf.OriginalName)
}
