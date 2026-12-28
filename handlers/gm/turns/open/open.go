package open

import (
	"context"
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

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}
	if !game.Active() {
		return web.Invalid("turn", "This game is archived and cannot be changed.")
	}

	turn, err := model.FromRoute[models.Turn](r)
	if err != nil {
		return web.Fail(err)
	}
	if turn.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}
	if turn.State != models.TurnStateDraft {
		return web.Invalid("turn", "Only draft turns can be opened.")
	}

	alreadyOpen, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereEq("state", models.TurnStateOpen).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if alreadyOpen {
		return web.Invalid("turn", "Another turn is already open for this game.")
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		turn.State = models.TurnStateOpen
		turn.OpenedAt = &now
		if err := model.Save(ctx, &turn); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &game.ID, "turn.open", "turn", &turn.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The turn is now open and accepting orders.")

	return web.RedirectRoute("gm.turns.show", &game, &turn)
}
