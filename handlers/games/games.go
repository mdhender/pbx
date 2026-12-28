package games

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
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
	if err := auth.Authorize(r, policies.PlayInstance(&instance)); err != nil {
		return web.Fail(err)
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

	assignments, err := model.Query[models.PositionAssignment]().
		WhereEq("membership_id", membership.ID).
		WhereNull("ended_at").
		With("position").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	positions := make([]models.Position, 0, len(assignments))
	posIDs := make([]int64, 0, len(assignments))
	for _, a := range assignments {
		if a.Position != nil && a.Position.Active() {
			positions = append(positions, *a.Position)
			posIDs = append(posIDs, a.Position.ID)
		}
	}

	// Players never see draft turns.
	turns, err := model.Query[models.Turn]().
		WhereEq("game_instance_id", instance.ID).
		WhereNe("state", models.TurnStateDraft).
		OrderByDesc("sequence").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var currentTurn *models.Turn
	for _, state := range []string{
		models.TurnStateOpen,
		models.TurnStateLocked,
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

	var latestPublishedTurn *models.Turn
	for i := range turns {
		if turns[i].State == models.TurnStatePublished || turns[i].State == models.TurnStateArchived {
			t := turns[i]
			latestPublishedTurn = &t
			break
		}
	}

	orders := []models.GameFile{}
	if currentTurn != nil && (currentTurn.State == models.TurnStateOpen || currentTurn.State == models.TurnStateLocked) && len(posIDs) > 0 {
		orders, err = model.Query[models.GameFile]().
			WhereEq("game_instance_id", instance.ID).
			WhereEq("turn_id", currentTurn.ID).
			WhereEq("category", models.FileCategoryOrder).
			WhereIn("position_id", posIDs).
			WhereNull("deleted_at").
			With("position").
			OrderBy("position_id").
			OrderBy("original_name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	reports := []models.GameFile{}
	if latestPublishedTurn != nil {
		allReports, err := model.Query[models.GameFile]().
			WhereEq("game_instance_id", instance.ID).
			WhereEq("turn_id", latestPublishedTurn.ID).
			WhereIn("category", []string{models.FileCategorySharedReport, models.FileCategoryPrivateReport}).
			WhereNotNull("published_at").
			WhereNull("deleted_at").
			WhereNull("hidden_at").
			With("position").
			OrderBy("category").
			OrderBy("original_name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		posSet := make(map[int64]bool, len(posIDs))
		for _, id := range posIDs {
			posSet[id] = true
		}
		for _, f := range allReports {
			if f.Category == models.FileCategorySharedReport || (f.PositionID != nil && posSet[*f.PositionID]) {
				reports = append(reports, f)
			}
		}
	}

	acceptingOrders := currentTurn != nil &&
		instance.Active() &&
		membership.Active() &&
		currentTurn.AcceptingOrders(date.Now(r), instance.AcceptLateOrders)

	return inertia.Render("games/Show", inertia.Props{
		"game":                  instance,
		"membership":            membership,
		"positions":             positions,
		"current_turn":          currentTurn,
		"latest_published_turn": latestPublishedTurn,
		"orders":                orders,
		"reports":               reports,
		"accepting_orders":      acceptingOrders,
	})
}
