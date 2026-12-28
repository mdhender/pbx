package roles

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	admins, err := model.Query[models.User]().
		WhereEq("is_admin", true).
		OrderBy("email").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	gamemasters, err := model.Query[models.Membership]().
		WhereEq("role", models.MembershipRoleGamemaster).
		WhereEq("status", models.MembershipStatusActive).
		With("game", "user").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	activeGames, err := model.Query[models.Game]().
		WhereEq("status", models.GameStatusActive).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Roles", inertia.Props{
		"administrators": admins,
		"gamemasters":    gamemasters,
		"active_games":   activeGames,
	})
}
