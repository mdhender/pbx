package games

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	memberships, err := model.Query[models.Membership]().
		WhereEq("user_id", user.ID).
		WhereEq("role", models.MembershipRoleGamemaster).
		WhereEq("status", models.MembershipStatusActive).
		With("game").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	games := make([]models.Game, 0, len(memberships))
	for _, m := range memberships {
		if m.Game == nil || !m.Game.Active() {
			continue
		}
		if auth.TokenCan(r, "game:*") || auth.TokenCan(r, fmt.Sprintf("game:%d", m.Game.ID)) {
			games = append(games, *m.Game)
		}
	}

	return web.JSON(map[string]any{"data": games})
}
