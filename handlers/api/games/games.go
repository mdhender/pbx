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

	gameIDs := make([]int64, 0, len(memberships))
	for _, m := range memberships {
		if m.Game == nil || !m.Game.Active() {
			continue
		}
		gameIDs = append(gameIDs, m.Game.ID)
	}

	instances := make([]models.GameInstance, 0)
	if len(gameIDs) > 0 {
		all, err := model.Query[models.GameInstance]().
			WhereIn("game_id", gameIDs).
			WhereEq("status", models.GameStatusActive).
			With("game").
			OrderBy("game_id").
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, inst := range all {
			if auth.TokenCan(r, "game:*") ||
				auth.TokenCan(r, fmt.Sprintf("game:%d", inst.GameID)) ||
				auth.TokenCan(r, fmt.Sprintf("instance:%d", inst.ID)) {
				instances = append(instances, inst)
			}
		}
	}

	return web.JSON(map[string]any{"data": instances})
}
