package archive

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
	if turn.State != models.TurnStatePublished {
		return web.Invalid("turn", "Only published turns can be archived.")
	}

	actor := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		turn.State = models.TurnStateArchived
		turn.ArchivedAt = &now
		if err := model.Save(ctx, &turn); err != nil {
			return err
		}
		return models.RecordAudit(ctx, &actor.ID, &game.ID, "turn.archive", "turn", &turn.ID, nil)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "The turn has been archived.")

	return web.RedirectRoute("gm.turns.show", &game, &turn)
}
