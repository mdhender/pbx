package dashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Show(r *web.Request) *web.Response {
	instance, err := models.InstanceFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageInstance(&instance)); err != nil {
		return web.Fail(err)
	}

	turns, err := model.Query[models.Turn]().
		WhereEq("game_instance_id", instance.ID).
		OrderByDesc("sequence").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var currentTurn *models.Turn
	for _, state := range []string{
		models.TurnStateOpen,
		models.TurnStateLocked,
		models.TurnStateDraft,
		models.TurnStatePublished,
		models.TurnStateArchived,
	} {
		for i := range turns {
			if turns[i].State == state {
				t := turns[i]
				currentTurn = &t
				break
			}
		}
		if currentTurn != nil {
			break
		}
	}

	activePositions, err := model.Query[models.Position]().
		WhereEq("game_instance_id", instance.ID).
		WhereEq("status", models.PositionStatusActive).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	assignedPositions, err := model.Query[models.PositionAssignment]().
		WhereEq("game_instance_id", instance.ID).
		WhereNull("ended_at").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("gm/Dashboard", inertia.Props{
		"game":         instance,
		"current_turn": currentTurn,
		"stats": map[string]int{
			"total_turns":        len(turns),
			"active_positions":   activePositions,
			"assigned_positions": assignedPositions,
		},
	})
}
