package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type GMGameGroup struct {
	Game      models.Game           `json:"game"`
	Instances []models.GameInstance `json:"instances"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	gmMemberships, err := model.Query[models.Membership]().
		WhereEq("user_id", user.ID).
		WhereEq("role", models.MembershipRoleGamemaster).
		WhereEq("status", models.MembershipStatusActive).
		With("game").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	gmGroups := make([]GMGameGroup, 0, len(gmMemberships))
	for _, m := range gmMemberships {
		if m.Game == nil {
			continue
		}
		instances, err := model.Query[models.GameInstance]().
			WhereEq("game_id", m.Game.ID).
			OrderBy("status").
			OrderBy("name").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		gmGroups = append(gmGroups, GMGameGroup{
			Game:      *m.Game,
			Instances: instances,
		})
	}

	playerMemberships, err := model.Query[models.Membership]().
		WhereEq("user_id", user.ID).
		WhereEq("role", models.MembershipRolePlayer).
		With("game", "game_instance").
		OrderBy("status").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"gm_games":           gmGroups,
		"player_memberships": playerMemberships,
	})
}
